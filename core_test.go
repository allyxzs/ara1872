package main

import (
	"os"
	"strings"
	"testing"
)

func TestIdealScoresHigh(t *testing.T) {
	r, err := Analyze(map[string]any{"tempC": -5.0, "snowDepthCm": 2.0, "tireGripPct": 95.0, "fuelPct": 90.0, "daylightHours": 10.0})
	if err != nil || r.Score < 95 || r.Band != "excellent" {
		t.Fatalf("score=%v band=%v err=%v", r.Score, r.Band, err)
	}
	if len(r.Derived) != 2 {
		t.Fatal("derived")
	}
}

func TestPoorScoresLow(t *testing.T) {
	r, err := Analyze(map[string]any{"tempC": 25.0, "snowDepthCm": 80.0, "tireGripPct": 0.0, "fuelPct": 0.0, "daylightHours": 0.0})
	if err != nil || r.Score >= 50 || len(r.Recommendations) < 3 {
		t.Fatalf("score=%v recs=%v err=%v", r.Score, r.Recommendations, err)
	}
}

func TestValidation(t *testing.T) {
	if _, err := Analyze(map[string]any{}); err == nil {
		t.Fatal("expected error")
	}
	over := map[string]any{"tempC": -5.0, "snowDepthCm": 2.0, "tireGripPct": 95.0, "fuelPct": 90.0, "daylightHours": 10.0}
	over[Fields[0].Key] = Fields[0].Max + 1
	if _, err := Analyze(over); err == nil {
		t.Fatal("expected range error")
	}
}

func TestDemoAndGrafico(t *testing.T) {
	d := Demo()
	if len(d.Items) != 6 || d.Summary.Average <= 0 {
		t.Fatalf("demo %+v", d.Summary)
	}
	if DemoText() != DemoText() || !strings.Contains(DemoText(), "ARA 1872") {
		t.Fatal("demo text")
	}
	svg := GraficoSVG()
	if !strings.Contains(svg, "#e2e8f0") || svg != GraficoSVG() {
		t.Fatal("grafico")
	}
}

func TestI18nPageAndReadmes(t *testing.T) {
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `var lang="en"`} {
		if !strings.Contains(Page, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	for _, key := range []string{"title", "slogan", "calc", "limitsText", "d1", "d2"} {
		if strings.Count(Page, `"`+key+`":`) < 3 {
			t.Fatalf("key %s not in 3 dictionaries", key)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(f)
		}
	}
	md, _ := os.ReadFile("README.md")
	if !strings.Contains(string(md), "README.pt-BR.md") || !strings.Contains(string(md), "README.es.md") {
		t.Fatal("readme links")
	}
}
