package main

import (
	"fmt"
	"strings"
)

// graficoSVG renders the demo 7-day recovery trend as battery bars.
func graficoSVG() string {
	demo := demoResult()
	const base, top = 350, 70
	bw := 720 / len(demo.Trend)
	var b strings.Builder
	for i, v := range demo.Trend {
		h := v * (base - top) / 100
		x := 90 + i*bw
		opacity := 0.45 + 0.55*float64(i+1)/float64(len(demo.Trend))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="#4ade80" opacity="%.2f"/>`,
			x, base-h, bw-18, h, opacity)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="#e5edf7" font-size="19" font-weight="700">%d</text>`,
			x+(bw-18)/2, base-h-10, v)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="#a8b8cc" font-size="15">day %d</text>`,
			x+(bw-18)/2, base+28, i+1)
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 420">` +
		`<rect width="880" height="420" rx="24" fill="#0b1220"/>` +
		`<text x="48" y="46" fill="#e5edf7" font-size="25" font-weight="800">ARA 1720 · demo recovery trend (7 days)</text>` +
		fmt.Sprintf(`<line x1="70" y1="%d" x2="830" y2="%d" stroke="#334155" stroke-width="3"/>`, base, base) +
		b.String() + "</svg>\n"
}
