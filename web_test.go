package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":10760`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"decision":"caution"`) {
		t.Fatalf("demo %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide",
		strings.NewReader(`{"bridge_type":"arch","signs":[],"crossing":"pedestrian","weather":"calm"}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"decision":"proceed"`) {
		t.Fatalf("guide %d %s", rec.Code, rec.Body.String())
	}
	if rec.Code == http.StatusInternalServerError {
		t.Fatal("500")
	}
}
