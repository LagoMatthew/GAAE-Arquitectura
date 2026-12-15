package main
import("testing";"time")
func TestBreaker(t *testing.T){
 var b breaker
 for i:=0;i<3;i++{g,ok:=b.allow();if !ok{t.Fatal("early open")};b.done(g,false)}
 if _,ok:=b.allow();ok{t.Fatal("not open")}
 b.until=time.Now().Add(-time.Second)
 g,ok:=b.allow();if !ok{t.Fatal("no probe")}
 if _,ok=b.allow();ok{t.Fatal("parallel probe")}
 b.done(g,true);if _,ok=b.allow();!ok{t.Fatal("did not close")}
}
func TestLateResponse(t *testing.T){
 var b breaker
 g,_:=b.allow()
 for i:=0;i<3;i++{n,_:=b.allow();b.done(n,false)}
 b.done(g,true)
 if _,ok:=b.allow();ok{t.Fatal("late response closed circuit")}
}
