package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printGuide(res GuideResult, lang string) {
	titles := map[string]string{"en": "ARA 1076 — Bridge Guide (demo, 2026-12-17)",
		"pt": "ARA 1076 — Guia de Pontes (demo, 2026-12-17)",
		"es": "ARA 1076 — Guía de Puentes (demo, 2026-12-17)"}
	fmt.Println(titles[lang])
	fmt.Printf("- type %s · signs %v · risk %d/100 · decision %s\n",
		res.BridgeType, res.Signs, res.RiskScore, res.Decision)
	for _, g := range res.Guides {
		fmt.Printf("- %-13s preventive maintenance every %2d months: %v\n", g.Type, g.IntervalMonths, g.Checks)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1076 1.0.0")
	case "demo":
		res, err := Guide(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printGuide(res, lang)
	case "guide", "guiar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1076 guide exemplo/guia.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req GuideRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Guide(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printGuide(res, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
