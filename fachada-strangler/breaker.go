package main
import("sync";"time")

// generation impide que una respuesta atrasada reabra o cierre otro ciclo.
type breaker struct {
 mu sync.Mutex
 failures int
 until time.Time
 probe bool
 generation uint64
}
func(b *breaker) allow()(uint64,bool){
 b.mu.Lock();defer b.mu.Unlock()
 if !b.until.IsZero(){if time.Now().Before(b.until)||b.probe{return 0,false};b.probe=true}
 return b.generation,true
}
func(b *breaker) done(g uint64,ok bool){
 b.mu.Lock();defer b.mu.Unlock()
 if g!=b.generation{return}
 if ok{b.failures=0;b.until=time.Time{};b.probe=false;return}
 b.failures++
 if b.failures>=3||b.probe{b.until=time.Now().Add(5*time.Second);b.generation++}
 b.probe=false
}
