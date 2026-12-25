package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

//1) här testar vi hälsan på servern och om den svarar
func TestHealth(t *testing.T) {
	mux := newRouter()
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("förväntade 200, fick %d", rec.Code)
	}
}

//2) här testar vi när en resource inte finnds och vad som händer då
func TestGetResourceNotFound(t *testing.T) {
	mux := newRouter()
	req := httptest.NewRequest("GET", "/resources/finns-inte", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("förväntade 404, fick %d", rec.Code)
	}
}