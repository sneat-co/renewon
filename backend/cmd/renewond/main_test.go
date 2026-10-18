package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDevIdentity(t *testing.T) {
	id, ok := devIdentity{}.UserID(context.Background(), "token")
	if !ok || id != "dev-user" {
		t.Errorf("expected dev-user/true, got %s/%v", id, ok)
	}
}

func TestDevAccess(t *testing.T) {
	ok, err := devAccess{}.IsMember(context.Background(), "user", "space")
	if err != nil || !ok {
		t.Errorf("expected true/nil, got %v/%v", ok, err)
	}
}

func TestEnvOr(t *testing.T) {
	t.Setenv("TEST_KEY", "custom")
	if got := envOr("TEST_KEY", "def"); got != "custom" {
		t.Errorf("expected custom, got %s", got)
	}
	if got := envOr("NON_EXISTENT_KEY_123", "def"); got != "def" {
		t.Errorf("expected def, got %s", got)
	}
}

func TestNewServer(t *testing.T) {
	t.Setenv("PORT", "9090")
	mux, addr := newServer()
	if addr != ":9090" {
		t.Errorf("expected :9090, got %s", addr)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/healthz", nil)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "ok" {
		t.Errorf("expected ok, got %s", body)
	}
}

func TestRun(t *testing.T) {
	orig := startServer
	defer func() { startServer = orig }()

	called := false
	startServer = func(addr string, handler http.Handler) error {
		called = true
		return nil
	}

	if err := run(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if !called {
		t.Fatal("expected startServer to be called")
	}

	testErr := errors.New("start failed")
	startServer = func(addr string, handler http.Handler) error {
		return testErr
	}
	if err := run(); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr, got %v", err)
	}
}

func TestMain(t *testing.T) {
	orig := startServer
	defer func() { startServer = orig }()

	startServer = func(addr string, handler http.Handler) error {
		return nil
	}
	main()
}

func TestMain_Error(t *testing.T) {
	origStart := startServer
	origFatal := logFatal
	defer func() {
		startServer = origStart
		logFatal = origFatal
	}()

	testErr := errors.New("boom")
	startServer = func(addr string, handler http.Handler) error {
		return testErr
	}
	fatalCalled := false
	logFatal = func(v ...any) {
		fatalCalled = true
	}
	main()
	if !fatalCalled {
		t.Fatal("expected logFatal to be called")
	}
}

func TestDefaultStartServer(t *testing.T) {
	err := startServer("invalid-addr", nil)
	if err == nil {
		t.Fatal("expected error for invalid address")
	}
}
