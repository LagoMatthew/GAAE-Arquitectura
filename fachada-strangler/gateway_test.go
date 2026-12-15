package main

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

// Constructing the actual gateway detects ServeMux registration panics.
// Stub upstreams also verify that the facade keeps the Strangler contract.
func TestGatewayRoutes(t *testing.T) {
 upstream := func(label string) *httptest.Server {
  return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
   w.Header().Set("X-Upstream", label)
   w.WriteHeader(http.StatusOK)
   _, _ = w.Write([]byte(r.Method + " " + r.URL.RequestURI()))
  }))
 }
 old := upstream("legacy")
 defer old.Close()
 next := upstream("new")
 defer next.Close()
 t.Setenv("OLD_URL",old.URL)
 t.Setenv("NEW_URL",next.URL)
 t.Setenv("ROUTE_STATUS","new")
 t.Setenv("ROUTE_HEALTH","new")
 handler := gatewayHandler()
 request := func(method,path string, status int, target string) {
  t.Helper()
  rec := httptest.NewRecorder()
  handler.ServeHTTP(rec,httptest.NewRequest(method,path,nil))
  if rec.Code != status { t.Fatalf("%s %s: got %d want %d",method,path,rec.Code,status) }
  if got:=rec.Header().Get("X-Upstream");got!=target {t.Fatalf("%s %s: upstream %q want %q",method,path,got,target)}
  if target!="" && strings.TrimSpace(rec.Body.String())!=method+" "+path {t.Fatalf("unexpected proxied request: %s",rec.Body.String())}
 }
 request("GET","/",200,"")
 request("GET","/ready",200,"new")
 request("GET","/api/tramites?id=E1",200,"new")
 request("POST","/api/citas",200,"new")
 request("POST","/api/becas",200,"new")
 request("GET","/api/becas/abc",200,"new")
 request("GET","/metrics",200,"new")
 request("GET","/lab/results",200,"new")
 request("GET","/unknown",404,"")
 request("POST","/api/tramites",405,"")
 t.Setenv("ROUTE_STATUS","legacy")
 t.Setenv("ROUTE_HEALTH","legacy")
 request("GET","/api/tramites?id=E1",200,"legacy")
 request("POST","/api/citas",200,"legacy")
 request("GET","/ready",200,"new")
}
