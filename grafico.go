package main

import (
	"fmt"
	"strings"
)

func ChartSVG(ms []Measurement) string {
	s, _ := Analyze(ms)
	var bars strings.Builder
	for i, r := range s.Reports {
		x := 300 + i*140
		h := r.Score / 100 * 280
		fmt.Fprintf(&bars, "<rect x=\"%d\" y=\"%.1f\" width=\"96\" height=\"%.1f\" rx=\"14\" fill=\"#22d3ee\" opacity=\"%.2f\"/><text x=\"%d\" y=\"458\" fill=\"#cffafe\" font-size=\"16\" font-family=\"sans-serif\">%s %.0f</text>",
			x, 430-h, h, 0.55+0.15*float64(i), x, r.Name, r.Score)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 500\"><rect width=\"760\" height=\"500\" rx=\"28\" fill=\"#04141a\"/>"+
		"<circle cx=\"105\" cy=\"360\" r=\"62\" fill=\"none\" stroke=\"#e0f7ff\" stroke-width=\"6\"/><circle cx=\"255\" cy=\"360\" r=\"62\" fill=\"none\" stroke=\"#e0f7ff\" stroke-width=\"6\"/>"+
		"<path d=\"M105 360 L168 245 L232 258 L255 360 L180 360 Z\" fill=\"none\" stroke=\"#22d3ee\" stroke-width=\"7\" stroke-linejoin=\"round\"/>"+
		"<text x=\"40\" y=\"58\" fill=\"#ecfeff\" font-size=\"30\" font-weight=\"700\" font-family=\"sans-serif\">ARA 1708 · Bike Fit Notebook</text>"+
		"<text x=\"40\" y=\"92\" fill=\"#67e8f9\" font-size=\"18\" font-family=\"sans-serif\">best %s · mean score %.1f / 100</text>%s</svg>\n",
		s.Best, s.MeanScore, bars.String())
}
