package renewon

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
)

// UserIdentity verifies a request's Firebase bearer token and returns the
// authenticated user id, or ("", false) for an absent/invalid token. Production
// (sneat-go) supplies the real Firebase-token adapter; tests pass a stub.
type UserIdentity interface {
	UserID(ctx context.Context, bearerToken string) (userID string, ok bool)
}

// Handler exposes the api4renewon write surface over a Service. Reads are
// served client-side from Firestore and are not handled here.
type Handler struct {
	svc      *Service
	identity UserIdentity
}

// NewHandler wraps a Service in an HTTP Handler.
func NewHandler(svc *Service, identity UserIdentity) *Handler {
	return &Handler{svc: svc, identity: identity}
}

// Register wires the api4renewon routes onto mux (Go 1.22 method+pattern mux).
//
//	POST   /v0/api4renewon/spaces/{spaceID}/renewals               — create
//	DELETE /v0/api4renewon/spaces/{spaceID}/renewals/{renewalID}   — delete
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v0/api4renewon/spaces/{spaceID}/renewals", h.createRenewal)
	mux.HandleFunc("DELETE /v0/api4renewon/spaces/{spaceID}/renewals/{renewalID}", h.deleteRenewal)
}

func (h *Handler) createRenewal(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	var body dto4renewon.RenewalDbo
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid renewal body")
		return
	}
	created, err := h.svc.CreateRenewal(r.Context(), r.PathValue("spaceID"), userID, body)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": created.ID, "renewal": created.Dbo})
}

func (h *Handler) deleteRenewal(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	err := h.svc.DeleteRenewal(r.Context(), r.PathValue("spaceID"), userID, r.PathValue("renewalID"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := h.identity.UserID(r.Context(), bearerToken(r))
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "sign in to perform this action")
		return "", false
	}
	return userID, true
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotSpaceMember):
		writeError(w, http.StatusForbidden, "forbidden", "you are not a member of this space")
	case errors.Is(err, ErrRenewalNotFound):
		writeError(w, http.StatusNotFound, "not_found", "renewal not found")
	case errors.Is(err, ErrInvalidRenewal):
		writeError(w, http.StatusBadRequest, "invalid_renewal", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", "unexpected error")
	}
}

func bearerToken(r *http.Request) string {
	if t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return strings.TrimSpace(t)
	}
	return ""
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, code int, errCode, msg string) {
	writeJSON(w, code, map[string]string{"error": errCode, "message": msg})
}
