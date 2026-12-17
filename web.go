
package main
import ("encoding/json";"fmt";"net/http")
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","text/html; charset=utf-8"); fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","application/json"); fmt.Fprint(w, `{"ok":true,"agente":"ara1256","porta":12560}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s,_ := analyze(demoInput()); w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(s.jsonMap())
	})
	mux.HandleFunc("/api/diagnose", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w,"method",405); return }
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w,"bad json",400); return }
		s,err := analyze(in); if err != nil { http.Error(w,err.Error(),400); return }
		w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(s.jsonMap())
	})
	return mux
}
func serve() error { fmt.Println("ARA 1256 at http://127.0.0.1:12560"); return http.ListenAndServe("127.0.0.1:12560", handler()) }
