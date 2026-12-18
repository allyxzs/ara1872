package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	cmd := "demo"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1872 1.0.0")
	case "demo":
		fmt.Println(DemoText())
	case "grafico":
		if len(os.Args) > 2 {
			if err := os.WriteFile(os.Args[2], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "assess":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: ara1872 assess <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var input map[string]any
		if err := json.Unmarshal(data, &input); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		res, err := Analyze(input)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1872 [demo|assess <file.json>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
