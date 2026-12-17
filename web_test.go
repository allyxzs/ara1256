
package main
import ("net/http";"net/http/httptest";"strings";"testing")
func TestHealth(t *testing.T){ rec:=httptest.NewRecorder()
	handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil))
	if rec.Code!=200||!strings.Contains(rec.Body.String(),`"porta":12560`){t.Fatalf("%d %s",rec.Code,rec.Body.String())} }
func TestDemoAPI(t *testing.T){ rec:=httptest.NewRecorder()
	handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/demo",nil))
	if rec.Code!=200||!strings.Contains(rec.Body.String(),`"score"`){t.Fatal(rec.Body.String())} }
func TestDiagnoseAPI(t *testing.T){ rec:=httptest.NewRecorder()
	req:=httptest.NewRequest("POST","/api/diagnose",strings.NewReader(`{"monthly_revenue":1000,"monthly_costs":800}`))
	handler().ServeHTTP(rec,req); if rec.Code!=200{t.Fatalf("%d",rec.Code)} }
var _ = http.MethodGet
