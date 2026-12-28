package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

//1) här testar vi hälsan på servern och om den svarar
func TestHealth(t *testing.T) {
	mux := newRouter(devTokenVerifier)
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("förväntade 200, fick %d", rec.Code)
	}
}

//2) här testar vi när en resource inte finnds och vad som händer då
func TestGetResourceNotFound(t *testing.T) {
	mux := newRouter(devTokenVerifier)
	req := httptest.NewRequest("GET", "/resources/finns-inte", nil)
	req.Header.Set("Authorization", "Bearer dev-member")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("förväntade 404, fick %d", rec.Code)
	}
}

//här testar vi att en oinloggad besökare (dvs no token) NEKAS åtkomst till /resources med 401
func TestResourcesRequiresLogin(t *testing.T) {
	mux := newRouter(devTokenVerifier)
	req := httptest.NewRequest("GET", "/resources", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("förväntade 401, fick %d", rec.Code)
	}
}

//här testar vi att en vanlig medlem nekas att skapa en ny resurs (dvs POST /resources) med 403
func TestMemberCannotCreateResource(t *testing.T) {
	mux := newRouter(devTokenVerifier)
	body := strings.NewReader(`{"name":"Hemligt rum","type":"room"}`)
	req := httptest.NewRequest("POST", "/resources", body)
	req.Header.Set("Authorization", "Bearer dev-member")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("förväntade 403, fick %d", rec.Code)
	}
}

//här testar vi att en ADMIN tillåts att skapa en ny resurs (dvs POST /resources) och får 201
func TestAdminCanCreateResource(t *testing.T) {
	mux := newRouter(devTokenVerifier)
	body := strings.NewReader(`{"name":"Studio C","type":"room"}`)
	req := httptest.NewRequest("POST", "/resources", body)
	req.Header.Set("Authorization", "Bearer dev-admin")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("förväntade 201, fick %d", rec.Code)
	}
}

// Vi testar att en medlem kan se alla fyra rummen på kartan.
func TestMapRooms(t *testing.T) {
	t.Setenv("MONGO_URI", "")
	mux := newRouter(devTokenVerifier)

	req := httptest.NewRequest("GET", "/resources", nil)
	req.Header.Set("Authorization", "Bearer dev-member")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("förväntade 200, fick %d", rec.Code)
	}

	var resources []Resource
	if err := json.NewDecoder(rec.Body).Decode(&resources); err != nil {
		t.Fatal(err)
	}

	// Vi sparar bara ID för aktiva rum.
	rooms := make(map[string]bool)
	for _, res := range resources {
		if res.Type == "room" && res.Active {
			rooms[res.ID] = true
		}
	}

	// Vi kontrollerar att alla fyra rum finns.
	for _, id := range []string{"1", "room-2", "room-3", "room-4"} {
		if !rooms[id] {
			t.Errorf("saknar aktivt rum med ID %s", id)
		}
	}
}
