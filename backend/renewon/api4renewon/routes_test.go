package api4renewon

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterHttpRoutes(t *testing.T) {
	var registeredMethod, registeredPath string
	var registeredHandler http.HandlerFunc

	RegisterHttpRoutes(func(method, path string, handler http.HandlerFunc) {
		registeredMethod = method
		registeredPath = path
		registeredHandler = handler
	})

	if registeredMethod != "POST" {
		t.Errorf("expected method POST, got %s", registeredMethod)
	}
	if registeredPath != "/api4renewon/about" {
		t.Errorf("expected path /api4renewon/about, got %s", registeredPath)
	}
	if registeredHandler == nil {
		t.Fatal("expected non-nil handler")
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", registeredPath, nil)
	registeredHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "api4renewon" {
		t.Errorf("expected body api4renewon, got %s", body)
	}
}
