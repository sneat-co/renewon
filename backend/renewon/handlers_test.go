package renewon

import (
	"context"
	"errors"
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

	// Unauthenticated
	unauthMux, _ := testMux(true, false)
	reqUnauth := httptest.NewRequest("DELETE", "/v0/api4renewon/spaces/sp1/renewals/"+created.ID, nil)
	recUnauth := httptest.NewRecorder()
	unauthMux.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: expected 401, got %d", recUnauth.Code)
	}

	// Non-member
	nonMemberMux, _ := testMux(false, true)
	reqNonMember := httptest.NewRequest("DELETE", "/v0/api4renewon/spaces/sp1/renewals/"+created.ID, nil)
	reqNonMember.Header.Set("Authorization", "Bearer tok")
	recNonMember := httptest.NewRecorder()
	nonMemberMux.ServeHTTP(recNonMember, reqNonMember)
	if recNonMember.Code != http.StatusForbidden {
		t.Fatalf("non-member: expected 403, got %d", recNonMember.Code)
	}

	// Not found
	notFoundSvc := NewService(stubStore{
		deleteRenewal: func(ctx context.Context, spaceID, id string) error {
			return ErrRenewalNotFound
		},
	}, stubAccess{member: true})
	hNotFound := NewHandler(notFoundSvc, stubIdentity{userID: "u1", ok: true})
	notFoundMux := http.NewServeMux()
	hNotFound.Register(notFoundMux)
	reqNotFound := httptest.NewRequest("DELETE", "/v0/api4renewon/spaces/sp1/renewals/r1", nil)
	reqNotFound.Header.Set("Authorization", "Bearer tok")
	recNotFound := httptest.NewRecorder()
	notFoundMux.ServeHTTP(recNotFound, reqNotFound)
	if recNotFound.Code != http.StatusNotFound {
		t.Fatalf("not found: expected 404, got %d", recNotFound.Code)
	}

	// Invalid renewal error (400)
	invalidSvc := NewService(stubStore{
		deleteRenewal: func(ctx context.Context, spaceID, id string) error {
			return ErrInvalidRenewal
		},
	}, stubAccess{member: true})
	hInvalid := NewHandler(invalidSvc, stubIdentity{userID: "u1", ok: true})
	invalidMux := http.NewServeMux()
	hInvalid.Register(invalidMux)
	reqInvalid := httptest.NewRequest("DELETE", "/v0/api4renewon/spaces/sp1/renewals/r1", nil)
	reqInvalid.Header.Set("Authorization", "Bearer tok")
	recInvalid := httptest.NewRecorder()
	invalidMux.ServeHTTP(recInvalid, reqInvalid)
	if recInvalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid: expected 400, got %d", recInvalid.Code)
	}

	// Unexpected service error (500)
	errSvc := NewService(stubStore{}, stubAccess{err: errors.New("boom")})
	h := NewHandler(errSvc, stubIdentity{userID: "u1", ok: true})
	errMux := http.NewServeMux()
	h.Register(errMux)
	reqErr := httptest.NewRequest("DELETE", "/v0/api4renewon/spaces/sp1/renewals/r1", nil)
	reqErr.Header.Set("Authorization", "Bearer tok")
	recErr := httptest.NewRecorder()
	errMux.ServeHTTP(recErr, reqErr)
	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("internal error: expected 500, got %d", recErr.Code)
	}
}

func mustMux(t *testing.T, member, authed bool) *http.ServeMux {
	t.Helper()
	mux, _ := testMux(member, authed)
	return mux
}
