package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":17080`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
func TestDemoAndAnalyze(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Road A") {
		t.Fatalf("demo %d %s", rec.Code, rec.Body.String())
	}
	body := `{"measurements":[{"name":"X","inseam_mm":840,"saddle_height_mm":742,"saddle_setback_mm":62,"reach_mm":385,"stack_mm":565,"crank_mm":172.5,"knee_angle_deg":32,"comfort":9}]}`
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("analyze %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"measurements":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty should be 400, got %d", rec.Code)
	}
}
func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1708") {
		t.Fatal("page")
	}
}
