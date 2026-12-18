package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "ARA 1708 — Bike Fit Notebook (demo, 2026-12-18)", "pt": "ARA 1708 — Caderno de Bike Fit (demo, 2026-12-18)", "es": "ARA 1708 — Cuaderno de Bike Fit (demo, 2026-12-18)"}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %-12s score %5.1f  saddle %.0f mm (target %.1f, delta %+.1f)  knee %.0f deg  comfort %.0f/10  %v\n",
			r.Name, r.Score, r.SaddleHeightMM, r.TargetSaddleMM, r.SaddleDeltaMM, r.KneeAngleDeg, r.Comfort, r.Recommendations)
	}
	fmt.Printf("best %s · mean score %.1f · %d setups\n", s.Best, s.MeanScore, s.Count)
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
		fmt.Println("ara1708 1.0.0")
	case "demo":
		s, err := Analyze(DemoMeasurements())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1708 analyze exemplo/medidas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Measurements)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoMeasurements())), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
