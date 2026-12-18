package main

import "fmt"

func GraficoSVG() string {
	d := Demo()
	bars := ""
	for i, it := range d.Items {
		y := 90 + i*64
		w := int(it.Score * 6.2)
		bars += fmt.Sprintf(`<text x="40" y="%d" font-family="sans-serif" font-size="19" fill="#e2e8f0">%s</text>`+
			`<rect x="40" y="%d" width="620" height="16" rx="8" fill="#ffffff22"/>`+
			`<rect x="40" y="%d" width="%d" height="16" rx="8" fill="#e2e8f0"/>`+
			`<text x="%d" y="%d" font-family="sans-serif" font-size="18" font-weight="bold" fill="#38bdf8">%.2f</text>`,
			y+24, it.Name, y+34, y+34, w, 52+w, y+48, it.Score)
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 520">` +
		`<rect width="900" height="520" fill="#0a1018"/>` +
		`<text x="40" y="52" font-family="sans-serif" font-size="27" font-weight="bold" fill="#f8fafc">ARA 1872 · Winter Driving Planner</text>` +
		bars + "</svg>\n"
}
