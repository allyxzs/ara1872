package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const Port = 18720

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not_found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, Page)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1872", "porta": Port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/assess", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]string{"error": "not_found"})
			return
		}
		var input map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 65536)).Decode(&input); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid_json"})
			return
		}
		res, err := Analyze(input)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1872 Winter Driving Planner at http://127.0.0.1:%d\n", Port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Port), handler())
}
