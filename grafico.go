
package main
import "fmt"
func graficoSVG(s Summary) string {
	max := 1.0
	for _,l := range s.Leaks { if l.Amount > max { max = l.Amount } }
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 420\" font-family=\"sans-serif\">\n<rect width=\"900\" height=\"420\" fill=\"#04141c\"/>\n<text x=\"40\" y=\"48\" font-size=\"28\" fill=\"#ffffff\">ARA 1256 - cash leaks (demo)</text>\n"
	for i,l := range s.Leaks {
		y := 80+i*58; w := int(l.Amount/max*480)
		out += fmt.Sprintf("<text x=\"40\" y=\"%d\" font-size=\"17\" fill=\"#c7d2e0\">%s</text><rect x=\"260\" y=\"%d\" width=\"%d\" height=\"28\" rx=\"9\" fill=\"#22d3ee\"/><text x=\"%d\" y=\"%d\" font-size=\"17\" fill=\"#ffffff\">%.0f</text>\n", y+20, l.Key, y, w, 275+w, y+20, l.Amount)
	}
	return out + "</svg>\n"
}
