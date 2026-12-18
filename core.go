// ARA 1872 Winter Driving Planner — core scoring (Go stdlib only).
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Field struct {
	Key, Unit, Mode   string
	Min, Max, Weight  float64
	Lo, Hi            float64
}

var Fields = []Field{
	{Key: "tempC", Unit: "°C", Min: -40, Max: 25, Weight: 20, Mode: "range", Lo: -12, Hi: 2},
	{Key: "snowDepthCm", Unit: "cm", Min: 0, Max: 80, Weight: 25, Mode: "low", Lo: 2, Hi: 25},
	{Key: "tireGripPct", Unit: "%", Min: 0, Max: 100, Weight: 25, Mode: "high", Lo: 40, Hi: 95},
	{Key: "fuelPct", Unit: "%", Min: 0, Max: 100, Weight: 15, Mode: "high", Lo: 30, Hi: 90},
	{Key: "daylightHours", Unit: "h", Min: 0, Max: 24, Weight: 15, Mode: "high", Lo: 2, Hi: 10},
}

type DemoItem struct {
	Name   string
	Values map[string]float64
}

var DemoItems = []DemoItem{
	{Name: "Pine Pass Route", Values: map[string]float64{"tempC": -4, "snowDepthCm": 6, "tireGripPct": 85, "fuelPct": 80, "daylightHours": 7}},
	{Name: "Lake Ice Road", Values: map[string]float64{"tempC": -11, "snowDepthCm": 12, "tireGripPct": 70, "fuelPct": 60, "daylightHours": 5}},
	{Name: "Coastal Snow Belt", Values: map[string]float64{"tempC": -1, "snowDepthCm": 18, "tireGripPct": 55, "fuelPct": 45, "daylightHours": 6}},
	{Name: "Alpine Switchbacks", Values: map[string]float64{"tempC": -8, "snowDepthCm": 9, "tireGripPct": 92, "fuelPct": 90, "daylightHours": 8}},
	{Name: "Plain Blizzard Run", Values: map[string]float64{"tempC": -16, "snowDepthCm": 28, "tireGripPct": 48, "fuelPct": 35, "daylightHours": 4}},
	{Name: "Valley Commute", Values: map[string]float64{"tempC": 1, "snowDepthCm": 3, "tireGripPct": 78, "fuelPct": 70, "daylightHours": 9}},
}

type Component struct {
	Key    string  `json:"key"`
	Points float64 `json:"points"`
	Max    float64 `json:"max"`
}

type Result struct {
	Score           float64            `json:"score"`
	Band            string             `json:"band"`
	Components      []Component        `json:"components"`
	Recommendations []string           `json:"recommendations"`
	Derived         []float64          `json:"derived"`
	Input           map[string]float64 `json:"input"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func bandOf(score float64) string {
	switch {
	case score >= 85:
		return "excellent"
	case score >= 70:
		return "good"
	case score >= 50:
		return "watch"
	default:
		return "risky"
	}
}

func component(f Field, v float64) float64 {
	var t float64
	switch f.Mode {
	case "high":
		t = (v - f.Lo) / (f.Hi - f.Lo)
	case "low":
		t = (f.Hi - v) / (f.Hi - f.Lo)
	default:
		if v >= f.Lo && v <= f.Hi {
			t = 1
		} else if v < f.Lo {
			t = 1 - (f.Lo-v)/(math.Abs(f.Lo)*0.8+10)
		} else {
			t = 1 - (v-f.Hi)/(math.Abs(f.Hi)*0.8+10)
		}
	}
	return round2(math.Max(0, math.Min(1, t)) * f.Weight)
}

func Analyze(input map[string]any) (Result, error) {
	values := map[string]float64{}
	for _, f := range Fields {
		raw, ok := input[f.Key]
		v, isNum := raw.(float64)
		if !ok || !isNum || math.IsNaN(v) || math.IsInf(v, 0) {
			return Result{}, fmt.Errorf("missing_or_invalid:%s", f.Key)
		}
		if v < f.Min || v > f.Max {
			return Result{}, fmt.Errorf("out_of_range:%s", f.Key)
		}
		values[f.Key] = v
	}
	res := Result{Input: values, Recommendations: []string{}}
	for _, f := range Fields {
		pts := component(f, values[f.Key])
		res.Components = append(res.Components, Component{f.Key, pts, f.Weight})
		res.Score += pts
		if pts < f.Weight*0.6 {
			res.Recommendations = append(res.Recommendations, f.Key)
		}
	}
	res.Score = round2(res.Score)
	res.Band = bandOf(res.Score)
	tempC := values["tempC"]
	_ = tempC
	snowDepthCm := values["snowDepthCm"]
	_ = snowDepthCm
	tireGripPct := values["tireGripPct"]
	_ = tireGripPct
	fuelPct := values["fuelPct"]
	_ = fuelPct
	daylightHours := values["daylightHours"]
	_ = daylightHours
	res.Derived = []float64{round2(14 + 193 / (2 * (1.2 + tireGripPct * 0.028))), round2(max(20, min(90, 95 - snowDepthCm * 2.2 - max(0, 70 - tireGripPct) * 0.5)))}
	return res, nil
}

type DemoEntry struct {
	Name            string    `json:"name"`
	Score           float64   `json:"score"`
	Band            string    `json:"band"`
	Recommendations []string  `json:"recommendations"`
	Derived         []float64 `json:"derived"`
}

type DemoSummary struct {
	Count      int            `json:"count"`
	Average    float64        `json:"average"`
	Best       string         `json:"best"`
	BestScore  float64        `json:"bestScore"`
	Worst      string         `json:"worst"`
	WorstScore float64        `json:"worstScore"`
	Bands      map[string]int `json:"bands"`
}

type DemoResult struct {
	Items   []DemoEntry `json:"items"`
	Summary DemoSummary `json:"summary"`
}

func Demo() DemoResult {
	var items []DemoEntry
	bands := map[string]int{"excellent": 0, "good": 0, "watch": 0, "risky": 0}
	total := 0.0
	for _, d := range DemoItems {
		input := map[string]any{}
		for k, v := range d.Values {
			input[k] = v
		}
		r, _ := Analyze(input)
		items = append(items, DemoEntry{d.Name, r.Score, r.Band, r.Recommendations, r.Derived})
		bands[r.Band]++
		total += r.Score
	}
	sorted := append([]DemoEntry{}, items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Score > sorted[j].Score })
	return DemoResult{items, DemoSummary{len(items), round2(total / float64(len(items))),
		sorted[0].Name, sorted[0].Score, sorted[len(sorted)-1].Name, sorted[len(sorted)-1].Score, bands}}
}

func num(x float64) string { return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", x), "0"), ".") }

func DemoText() string {
	d := Demo()
	s := d.Summary
	lines := []string{
		"ARA 1872 Winter Driving Planner — demo (fictional data, 2026-12-18)",
		fmt.Sprintf("Items: %d · Average: %s/100 · Best: %s (%s) · Worst: %s (%s)",
			s.Count, num(s.Average), s.Best, num(s.BestScore), s.Worst, num(s.WorstScore)),
		fmt.Sprintf("Bands: excellent %d · good %d · watch %d · risky %d",
			s.Bands["excellent"], s.Bands["good"], s.Bands["watch"], s.Bands["risky"]),
	}
	var worst DemoEntry
	for _, it := range d.Items {
		lines = append(lines, fmt.Sprintf("  %s — %s %s", it.Name, num(it.Score), it.Band))
		if it.Name == s.Worst {
			worst = it
		}
	}
	recs := "none"
	if len(worst.Recommendations) > 0 {
		recs = strings.Join(worst.Recommendations, ", ")
	}
	lines = append(lines, "Recommendations for worst: "+recs)
	return strings.Join(lines, "\n")
}
