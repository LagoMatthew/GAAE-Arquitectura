package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "io"
 "log"
 "net/http"
 "net/http/httputil"
 "net/url"
 "os"
 "regexp"
 "sync"
 "sync/atomic"
 "time"
 _ "github.com/lib/pq"
 amqp "github.com/rabbitmq/amqp091-go"
 "github.com/redis/go-redis/v9"
)
var valid=regexp.MustCompile("^[a-zA-Z0-9_-]{1,100}$")
func on(k string)bool{return os.Getenv(k)=="1"}
func send(w http.ResponseWriter,n int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(n);json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,n int,s string){send(w,n,map[string]string{"error":s})}
func decode(w http.ResponseWriter,r *http.Request,x any)bool{if json.NewDecoder(http.MaxBytesReader(w,r.Body,65536)).Decode(x)!=nil{fail(w,400,"invalid JSON");return false};return true}
type metrics struct{hits,misses,attempts,shorts,accepted,completed,rejected atomic.Int64}
type job struct{ID string `json:"id"`;Document string `json:"document"`}
type app struct{
 db *sql.DB
 redis *redis.Client
 conn *amqp.Connection
 pub *amqp.Channel
 pmu sync.Mutex
 b breaker
 m metrics
 shared,health,scholar chan struct{}
 client *http.Client
}
func serve(m http.Handler){log.Fatal((&http.Server{Addr:":8080",Handler:m,ReadHeaderTimeout:5*time.Second,IdleTimeout:30*time.Second}).ListenAndServe())}
func proxy(s string)*httputil.ReverseProxy{
 u,e:=url.Parse(s);if e!=nil{log.Fatal(e)}
 p:=httputil.NewSingleHostReverseProxy(u)
 p.ErrorHandler=func(w http.ResponseWriter,r *http.Request,e error){fail(w,502,"upstream unavailable")}
 return p
}
func gateway(){serve(gatewayHandler())}
func gatewayHandler() http.Handler {
 old,n:=proxy(os.Getenv("OLD_URL")),proxy(os.Getenv("NEW_URL"));m:=http.NewServeMux()
 m.HandleFunc("GET /{$}",func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/"{http.NotFound(w,r);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  fmt.Fprint(w,`<!doctype html><html lang="es"><meta charset="utf-8"><title>SIGA+N</title><style>body{font:16px system-ui;max-width:960px;margin:4rem auto;padding:1rem;background:#f2f5f2;color:#233831}article{background:white;border-radius:14px;padding:1.5rem;margin:1rem 0}a{color:#18634b}code{background:#e6eee8;padding:4px}</style><h1>SIGA+N · Laboratorio Strangler Fig</h1><p>Universidad ficticia · Datos sintéticos · Acceso local</p><article><h2>Flujo de componentes</h2><p>Usuarios / k6 → Fachada → Legado o SIGA+N</p><p>SIGA+N → Redis / Toxiproxy → Legado</p><p>SIGA+N → RabbitMQ → Consumidores → PostgreSQL</p><p>Prometheus → Grafana</p></article><article><h2>Demostración</h2><p><a href="/ready">Disponibilidad</a> · <a href="/api/tramites?id=E1">Trámite sintético</a> · <a href="/lab/results">Contadores</a> · <a href="/metrics">Métricas</a></p><p><a href="http://localhost:3000">Grafana</a> · <a href="http://localhost:15672">RabbitMQ</a></p></article></html>`)
 })
 m.HandleFunc("GET /api/tramites",func(w http.ResponseWriter,r *http.Request){if os.Getenv("ROUTE_STATUS")=="legacy"{old.ServeHTTP(w,r)}else{n.ServeHTTP(w,r)}})
 m.HandleFunc("POST /api/citas",func(w http.ResponseWriter,r *http.Request){if os.Getenv("ROUTE_HEALTH")=="legacy"{old.ServeHTTP(w,r)}else{n.ServeHTTP(w,r)}})
 for _,p:=range []string{"POST /api/becas","GET /api/becas/{id}","GET /ready","GET /metrics","GET /lab/results"}{m.Handle(p,n)}
 return m
}
func main(){
 if os.Getenv("ROLE")=="gateway"{gateway();return}
 db,e:=sql.Open("postgres",os.Getenv("DATABASE_URL"));if e!=nil{log.Fatal(e)}
 db.SetMaxOpenConns(30)
 // La migración concurrente de una misma tabla se serializa con un advisory lock.
 tx,e:=db.Begin();if e!=nil{log.Fatal(e)}
 _,e=tx.Exec("SELECT pg_advisory_xact_lock(92834); CREATE TABLE IF NOT EXISTS appointments (slot text PRIMARY KEY, student text NOT NULL); CREATE TABLE IF NOT EXISTS scholarships (id text PRIMARY KEY, completed_at timestamptz NOT NULL DEFAULT now())")
 if e!=nil{tx.Rollback();log.Fatal(e)};if e=tx.Commit();e!=nil{log.Fatal(e)}
 a:=&app{db:db,redis:redis.NewClient(&redis.Options{Addr:os.Getenv("REDIS_ADDR"),DialTimeout:time.Second,ReadTimeout:time.Second,WriteTimeout:time.Second}),shared:make(chan struct{},8),health:make(chan struct{},8),scholar:make(chan struct{},8),client:&http.Client{Timeout:450*time.Millisecond}}
 if on("QUEUE"){if e=a.connectQueue();e!=nil{log.Fatal(e)}}
 m:=http.NewServeMux()
 m.HandleFunc("GET /ready",func(w http.ResponseWriter,r *http.Request){
  if a.db.PingContext(r.Context())!=nil||(on("QUEUE")&&a.conn.IsClosed()){fail(w,503,"not ready");return}
  send(w,200,map[string]bool{"ready":true})
 })
 m.HandleFunc("GET /api/tramites",a.status)
 m.HandleFunc("POST /api/becas",a.scholarship)
 m.HandleFunc("POST /api/citas",a.appointment)
 m.HandleFunc("GET /api/becas/{id}",func(w http.ResponseWriter,r *http.Request){
  var id string;e:=a.db.QueryRowContext(r.Context(),"SELECT id FROM scholarships WHERE id=$1",r.PathValue("id")).Scan(&id)
  if e==sql.ErrNoRows{fail(w,404,"pending or unknown");return};if e!=nil{fail(w,503,"db");return}
  send(w,200,map[string]string{"id":id,"status":"processed"})
 })
 m.HandleFunc("GET /lab/results",a.results);m.HandleFunc("GET /metrics",a.metrics)
 serve(m)
}
func(a *app) status(w http.ResponseWriter,r *http.Request){
 id:=r.URL.Query().Get("id");if !valid.MatchString(id){fail(w,400,"invalid id");return}
 key:="status:"+id
 if on("CACHE"){
  if s,e:=a.redis.Get(r.Context(),key).Result();e==nil{a.m.hits.Add(1);send(w,200,map[string]string{"id":id,"status":s,"source":"cache"});return}
  a.m.misses.Add(1)
 }
 var g uint64
 if on("BREAKER"){var ok bool;g,ok=a.b.allow();if !ok{a.m.shorts.Add(1);fail(w,503,"circuit open");return}}
 var s string;var e error
 attempts:=1;if on("BREAKER"){attempts=2}
 for i:=0;i<attempts;i++{
  if i>0{select{case <-time.After(50*time.Millisecond):case <-r.Context().Done():a.b.done(g,false);return}}
  s,e=a.legacy(r.Context(),id);if e==nil{break}
 }
 if on("BREAKER"){a.b.done(g,e==nil)}
 if e!=nil{fail(w,503,"legacy unavailable");return}
 if on("CACHE"){_ = a.redis.Set(r.Context(),key,s,30*time.Second).Err()}
 send(w,200,map[string]string{"id":id,"status":s,"source":"new"})
}
func(a *app) legacy(ctx context.Context,id string)(string,error){
 a.m.attempts.Add(1)
 req,e:=http.NewRequestWithContext(ctx,"GET",os.Getenv("LEGACY_URL")+"/old/tramites?id="+url.QueryEscape(id),nil);if e!=nil{return "",e}
 res,e:=a.client.Do(req);if e!=nil{return "",e};defer res.Body.Close()
 if res.StatusCode!=200{return "",fmt.Errorf("legacy %d",res.StatusCode)}
 var old struct{Situation string `json:"situacion"`}
 e=json.NewDecoder(io.LimitReader(res.Body,4096)).Decode(&old)
 if e==nil&&old.Situation==""{e=fmt.Errorf("invalid legacy contract")}
 return old.Situation,e
}
func(a *app) acquire(w http.ResponseWriter,r *http.Request,kind string)(func(),bool){
 pool:=a.shared;if on("BULKHEAD"){pool=a.scholar;if kind=="health"{pool=a.health}}
 select{
 case pool<-struct{}{}:return func(){<-pool},true
 case <-r.Context().Done():return nil,false
 case <-time.After(150*time.Millisecond):a.m.rejected.Add(1);fail(w,503,"capacity");return nil,false
 }
}
func(a *app) process(ctx context.Context,j job)error{
 select{case <-time.After(250*time.Millisecond):case <-ctx.Done():return ctx.Err()}
 res,e:=a.db.ExecContext(ctx,"INSERT INTO scholarships(id) VALUES ($1) ON CONFLICT DO NOTHING",j.ID)
 if e==nil{if count,_:=res.RowsAffected();count>0{a.m.completed.Add(1)}}
 return e
}
func(a *app) scholarship(w http.ResponseWriter,r *http.Request){
 var j job;if !decode(w,r,&j){return}
 if !valid.MatchString(j.ID)||len(j.Document)==0||len(j.Document)>32000{fail(w,400,"invalid job");return}
 if on("QUEUE"){
  body,_:=json.Marshal(j)
  ctx,cancel:=context.WithTimeout(r.Context(),3*time.Second);defer cancel()
  a.pmu.Lock();d,e:=a.pub.PublishWithDeferredConfirmWithContext(ctx,"","scholarships",false,false,amqp.Publishing{ContentType:"application/json",DeliveryMode:amqp.Persistent,MessageId:j.ID,Body:body});a.pmu.Unlock()
  if e!=nil||d==nil{fail(w,503,"publish");return}
  ok,e:=d.WaitContext(ctx);if e!=nil||!ok{fail(w,503,"confirm");return}
  a.m.accepted.Add(1);send(w,202,map[string]string{"id":j.ID,"status":"accepted"});return
 }
 release,ok:=a.acquire(w,r,"scholar");if !ok{return};defer release()
 if a.process(r.Context(),j)!=nil{fail(w,503,"db");return}
 a.m.accepted.Add(1);send(w,201,map[string]string{"id":j.ID,"status":"processed"})
}
func(a *app) connectQueue()error{
 c,e:=amqp.Dial(os.Getenv("AMQP_URL"));if e!=nil{return e};a.conn=c
 p,e:=c.Channel();if e!=nil{return e};a.pub=p
 if _,e=p.QueueDeclare("scholarships",true,false,false,false,nil);e!=nil{return e}
 if e=p.Confirm(false);e!=nil{return e}
 for i:=0;i<8;i++{
  ch,e:=c.Channel();if e!=nil{return e}
  if e=ch.Qos(1,0,false);e!=nil{return e}
  ds,e:=ch.Consume("scholarships","",false,false,false,false,nil);if e!=nil{return e}
  go func(){
   for d:=range ds{
    var j job;if json.Unmarshal(d.Body,&j)!=nil||!valid.MatchString(j.ID){d.Reject(false);continue}
    ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);e:=a.process(ctx,j);cancel()
    if e!=nil{time.Sleep(200*time.Millisecond);d.Nack(false,true)}else{d.Ack(false)}
   }
  }()
 }
 return nil
}
func(a *app) appointment(w http.ResponseWriter,r *http.Request){
 var x struct{Slot string `json:"slot"`;Student string `json:"student"`}
 if !decode(w,r,&x){return}
 if !valid.MatchString(x.Slot)||!valid.MatchString(x.Student){fail(w,400,"invalid appointment");return}
 release,ok:=a.acquire(w,r,"health");if !ok{return};defer release()
 select{case <-time.After(80*time.Millisecond):case <-r.Context().Done():return}
 res,e:=a.db.ExecContext(r.Context(),"INSERT INTO appointments VALUES ($1,$2) ON CONFLICT DO NOTHING",x.Slot,x.Student)
 if e!=nil{fail(w,503,"db");return}
 n,_:=res.RowsAffected();if n==0{fail(w,409,"slot occupied");return};send(w,201,x)
}
func(a *app) snapshot()map[string]int64{return map[string]int64{"cache_hits":a.m.hits.Load(),"cache_misses":a.m.misses.Load(),"legacy_attempts":a.m.attempts.Load(),"breaker_short":a.m.shorts.Load(),"scholarships_accepted":a.m.accepted.Load(),"scholarships_completed":a.m.completed.Load(),"capacity_rejected":a.m.rejected.Load()}}
func(a *app) results(w http.ResponseWriter,r *http.Request){send(w,200,a.snapshot())}
func(a *app) metrics(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Content-Type","text/plain; version=0.0.4")
 for k,v:=range a.snapshot(){fmt.Fprintf(w,"# TYPE siga_%s_total counter\nsiga_%s_total %d\n",k,k,v)}
}
