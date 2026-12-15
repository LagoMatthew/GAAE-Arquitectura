package main

import (
 "database/sql"
 "encoding/json"
 "fmt"
 "log"
 "net/http"
 "os"
 "regexp"
 "sync/atomic"
 "time"
 _ "github.com/lib/pq"
)
var calls atomic.Int64
var pool = make(chan struct{},12)
var valid = regexp.MustCompile("^[a-zA-Z0-9_-]{1,100}$")
func send(w http.ResponseWriter,n int,v any) {
 w.Header().Set("Content-Type","application/json"); w.WriteHeader(n); json.NewEncoder(w).Encode(v)
}
func main() {
 db,e:=sql.Open("postgres",os.Getenv("DATABASE_URL")); if e!=nil {log.Fatal(e)}
 tx,e:=db.Begin();if e!=nil{log.Fatal(e)}; _,e=tx.Exec("SELECT pg_advisory_xact_lock(92834); CREATE TABLE IF NOT EXISTS appointments (slot text PRIMARY KEY, student text NOT NULL)"); if e!=nil {tx.Rollback();log.Fatal(e)};if e=tx.Commit();e!=nil{log.Fatal(e)}
 m:=http.NewServeMux()
 status:=func(w http.ResponseWriter,r *http.Request){
  id:=r.URL.Query().Get("id"); if !valid.MatchString(id) {send(w,400,map[string]string{"error":"id invalido"});return}
  calls.Add(1)
  select {case pool<-struct{}{}:defer func(){<-pool}();case <-r.Context().Done():return}
  select {case <-time.After(150*time.Millisecond):case <-r.Context().Done():return}
  if r.URL.Path=="/old/tramites" {send(w,200,map[string]string{"codigo":id,"situacion":"EN_REVISION"});return}
  send(w,200,map[string]string{"id":id,"status":"EN_REVISION","source":"legacy"})
 }
 m.HandleFunc("GET /old/tramites",status);m.HandleFunc("GET /api/tramites",status)
 m.HandleFunc("POST /api/citas",func(w http.ResponseWriter,r *http.Request){
  var x struct{Slot string `json:"slot"`;Student string `json:"student"`}
  if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&x)!=nil||!valid.MatchString(x.Slot)||!valid.MatchString(x.Student){send(w,400,map[string]string{"error":"invalid"});return}
  a,e:=db.ExecContext(r.Context(),"INSERT INTO appointments VALUES ($1,$2) ON CONFLICT DO NOTHING",x.Slot,x.Student)
  if e!=nil{send(w,503,map[string]string{"error":"db"});return}
  n,_:=a.RowsAffected();if n==0{send(w,409,map[string]string{"error":"ocupado"});return};send(w,201,x)
 })
 m.HandleFunc("GET /metrics",func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","text/plain; version=0.0.4");fmt.Fprintf(w,"# TYPE siga_legacy_requests_total counter\nsiga_legacy_requests_total %d\n",calls.Load())
 })
 log.Fatal((&http.Server{Addr:":8080",Handler:m,ReadHeaderTimeout:5*time.Second}).ListenAndServe())
}
