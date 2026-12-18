package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoPage(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &health)
	if health["agente"] != "ara1872" || health["porta"] != float64(18720) {
		t.Fatalf("health %v", health)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "summary") {
		t.Fatal("demo endpoint")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), `data-lang="pt"`) {
		t.Fatal("page")
	}
}

func TestPostVerb(t *testing.T) {
	data, _ := os.ReadFile("exemplo/entrada.json")
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader(string(data))))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "score") {
		t.Fatalf("post %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader("{}")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("expected 400")
	}
}
