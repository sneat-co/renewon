package renewon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
)

func testMux(member bool, authed bool) (*http.ServeMux, *Service) {
	svc, _ := newSvc(member)
	h := NewHandler(svc, stubIdentity{userID: "u1", ok: authed})
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, svc
}

func post(mux *http.ServeMux, path, body string, authed bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	if authed {
		req.Header.Set("Authorization", "Bearer tok")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandler_CreateRenewal(t *testing.T) {
	const path = "/v0/api4renewon/spaces/sp1/renewals"
	const good = `{"title":"Car insurance","renewalDate":"2026-09-01"}`

	if rec := post(mustMux(t, true, true), path, good, true); rec.Code != http.StatusCreated {
		t.Fatalf("member+authed: expected 201, got %d: %s", rec.Code, rec.Body)
	}
	if rec := post(mustMux(t, true, false), path, good, false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: expected 401, got %d", rec.Code)
	}
	if rec := post(mustMux(t, false, true), path, good, true); rec.Code != http.StatusForbidden {
		t.Fatalf("non-member: expected 403, got %d", rec.Code)
	}
	if rec := post(mustMux(t, true, true), path, `not json`, true); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad body: expected 400, got %d", rec.Code)
	}
	if rec := post(mustMux(t, true, true), path, `{"renewalDate":"2026-09-01"}`, true); rec.Code != http.StatusBadRequest {
		t.Fatalf("missing title: expected 400, got %d", rec.Code)
	}
}

func TestHandler_DeleteRenewal(t *testing.T) {
	mux, svc := testMux(true, true)
	created, err := svc.CreateRenewal(context.Background(), "sp1", "u1", dto4renewon.RenewalDbo{Title: "X", RenewalDate: "2026-09-01"})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	req := httptest.NewRequest("DELETE", "/v0/api4renewon/spaces/sp1/renewals/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
}

func mustMux(t *testing.T, member, authed bool) *http.ServeMux {
	t.Helper()
	mux, _ := testMux(member, authed)
	return mux
}
