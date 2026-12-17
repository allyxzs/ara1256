
package main
import ("encoding/json";"fmt";"os")
func main() {
	args := []string{}
	for _,a := range os.Args[1:] { if len(a) < 6 || a[:6] != "--lang" { args = append(args,a) } }
	cmd := ""; if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version","version": fmt.Println("ara1256 1.0.0")
	case "demo": s,_ := analyze(demoInput()); fmt.Print(s.text())
	case "grafico":
		path := "assets/grafico.svg"; if len(args) > 1 { path = args[1] }
		s,_ := analyze(demoInput())
		if err := os.WriteFile(path, []byte(graficoSVG(s)), 0644); err != nil { fmt.Fprintln(os.Stderr,err); os.Exit(1) }
		fmt.Println("wrote",path)
	case "serve": if err := serve(); err != nil { fmt.Fprintln(os.Stderr,err); os.Exit(1) }
	case "diagnose":
		if len(args) < 2 { fmt.Fprintln(os.Stderr,"usage: ara1256 diagnose <file.json>"); os.Exit(1) }
		b,err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr,err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(b,&in); err != nil { fmt.Fprintln(os.Stderr,err); os.Exit(1) }
		s,err := analyze(in); if err != nil { fmt.Fprintln(os.Stderr,err); os.Exit(1) }
		fmt.Print(s.text())
	default: fmt.Println("ARA 1256 - Cash Flow Consultant\nusage: ara1256 demo|diagnose <file.json>|grafico [path]|serve|--version")
	}
}
