package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG draws warning-sign weights, deterministic byte-for-byte.
func ChartSVG() string {
	type kv struct {
		k string
		v int
	}
	var rows []kv
	for k, v := range SignWeights {
		rows = append(rows, kv{k, v})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].v != rows[j].v {
			return rows[i].v > rows[j].v
		}
		return rows[i].k < rows[j].k
	})
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 620\" role=\"img\" aria-label=\"Warning sign weights\">\n")
	b.WriteString("<rect width=\"880\" height=\"620\" fill=\"#171006\"/><text x=\"40\" y=\"46\" font-family=\"monospace\" font-size=\"24\" font-weight=\"700\" fill=\"#fff4e0\">ARA 1076 — Warning-sign weights (0-100)</text>\n")
	for i, r := range rows {
		y := 86 + i*62
		w := float64(r.v) / 50.0 * 420.0
		color := "#ffb340"
		if r.v >= 30 {
			color = "#ff5a5a"
		} else if r.v < 15 {
			color = "#34d399"
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-family=\"monospace\" font-size=\"16\" fill=\"#f5ddba\">%s</text>", y+22, r.k)
		fmt.Fprintf(&b, "<rect x=\"250\" y=\"%d\" width=\"%.1f\" height=\"34\" rx=\"9\" fill=\"%s\"/>", y, w, color)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-family=\"monospace\" font-size=\"16\" font-weight=\"700\" fill=\"#ffffff\">%d</text>\n", 262+w, y+22, r.v)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
