package renewon

import (
	"context"
	"errors"
	"testing"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
)

type stubAccess struct {
	member bool
	err    error
}

func (s stubAccess) IsMember(context.Context, string, string) (bool, error) {
	return s.member, s.err
}

type stubIdentity struct {
	userID string
	ok     bool
}

func (s stubIdentity) UserID(context.Context, string) (string, bool) { return s.userID, s.ok }

func newSvc(member bool) (*Service, RenewalStore) {
	store := NewDalgoStore(sneatcoretesting.NewMemoryDB())
	return NewService(store, stubAccess{member: member}), store
}

func TestService_CreateRenewal_OK(t *testing.T) {
	ctx := context.Background()
	svc, store := newSvc(true)
	r, err := svc.CreateRenewal(ctx, "sp1", "u1", dto4renewon.RenewalDbo{Title: "Car insurance", RenewalDate: "2026-09-01"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.ID == "" {
		t.Fatal("expected a generated id")
	}
	if r.Dbo.Status != dto4renewon.StatusActive {
		t.Fatalf("expected default status active, got %q", r.Dbo.Status)
	}
	if r.Dbo.CreatedBy != "u1" {
		t.Fatalf("expected createdBy u1, got %q", r.Dbo.CreatedBy)
	}
	got, err := store.GetRenewal(ctx, "sp1", r.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Dbo.Title != "Car insurance" {
		t.Fatalf("persisted title mismatch: %q", got.Dbo.Title)
	}
}

func TestService_CreateRenewal_NonMember(t *testing.T) {
	svc, _ := newSvc(false)
	_, err := svc.CreateRenewal(context.Background(), "sp1", "u1", dto4renewon.RenewalDbo{Title: "X", RenewalDate: "2026-09-01"})
	if !errors.Is(err, ErrNotSpaceMember) {
		t.Fatalf("expected ErrNotSpaceMember, got %v", err)
	}
}

func TestService_CreateRenewal_Invalid(t *testing.T) {
	svc, _ := newSvc(true)
	_, err := svc.CreateRenewal(context.Background(), "sp1", "u1", dto4renewon.RenewalDbo{RenewalDate: "2026-09-01"}) // no title
	if !errors.Is(err, ErrInvalidRenewal) {
		t.Fatalf("expected ErrInvalidRenewal, got %v", err)
	}
}
