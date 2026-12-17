
package main
import ("os";"strings";"testing")
func TestDemo(t *testing.T){ s,err:=analyze(demoInput()); if err!=nil{t.Fatal(err)}
	if s.GapDays!=59{t.Fatalf("gap %v",s.GapDays)}; if s.TiedCash!=236000{t.Fatalf("tied %v",s.TiedCash)}
	if s.MarginPct!=20{t.Fatalf("margin %v",s.MarginPct)}; if len(s.Leaks)!=5{t.Fatal("leaks")}
	if s.Leaks[0].Key!="leak_gap"{t.Fatalf("top leak %s",s.Leaks[0].Key)} }
func TestInvalid(t *testing.T){ if _,err:=analyze(Input{});err==nil{t.Fatal("expected error")}
	in:=demoInput(); in.LateRate=2; if _,err:=analyze(in);err==nil{t.Fatal("expected rate error")} }
func TestGraficoDeterministic(t *testing.T){ s,_:=analyze(demoInput())
	if graficoSVG(s)!=graficoSVG(s)||!strings.Contains(graficoSVG(s),"<svg"){t.Fatal("chart")} }
func TestTrilingualPage(t *testing.T){
	for _,k:=range []string{`"en"`,`"pt"`,`"es"`,`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,"localStorage","ara1256-lang"}{
		if !strings.Contains(paginaHTML,k){t.Fatalf("missing %s",k)} }
	for _,k:=range []string{"title","slogan","demo_btn","run_btn","score","gap_days","tied_cash","margin_pct","hero","leak_gap"}{
		if c:=strings.Count(paginaHTML,`"`+k+`":`);c!=3{t.Fatalf("key %s count %d",k,c)} } }
func TestReadmes(t *testing.T){
	for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{
		b,err:=os.ReadFile(f); if err!=nil{t.Fatal(err)}
		for _,l:=range []string{"README.md","README.pt-BR.md","README.es.md","assets/demo.gif","assets/print.png","assets/grafico.svg"}{
			if !strings.Contains(string(b),l){t.Fatalf("%s missing %s",f,l)} } } }
