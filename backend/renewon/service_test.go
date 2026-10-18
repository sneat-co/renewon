package renewon

import (
	"context"
	"errors"
	"testing"

	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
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

type stubStore struct {
	createRenewal func(ctx context.Context, r Renewal) error
	getRenewal    func(ctx context.Context, spaceID, id string) (Renewal, error)
	deleteRenewal func(ctx context.Context, spaceID, id string) error
}

func (s stubStore) CreateRenewal(ctx context.Context, r Renewal) error {
	if s.createRenewal != nil {
		return s.createRenewal(ctx, r)
	}
	return nil
}

func (s stubStore) GetRenewal(ctx context.Context, spaceID, id string) (Renewal, error) {
	if s.getRenewal != nil {
		return s.getRenewal(ctx, spaceID, id)
	}
	return Renewal{}, nil
}

func (s stubStore) DeleteRenewal(ctx context.Context, spaceID, id string) error {
	if s.deleteRenewal != nil {
		return s.deleteRenewal(ctx, spaceID, id)
	}
	return nil
}

func TestService_CreateRenewal_StoreError(t *testing.T) {
	storeErr := errors.New("store error")
	svc := NewService(stubStore{
		createRenewal: func(ctx context.Context, r Renewal) error {
			return storeErr
		},
	}, stubAccess{member: true})
	_, err := svc.CreateRenewal(context.Background(), "sp1", "u1", dto4renewon.RenewalDbo{Title: "X", RenewalDate: "2026-09-01"})
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected storeErr, got %v", err)
	}
}

func TestService_DeleteRenewal_OK(t *testing.T) {
	ctx := context.Background()
	svc, store := newSvc(true)
	r, err := svc.CreateRenewal(ctx, "sp1", "u1", dto4renewon.RenewalDbo{Title: "X", RenewalDate: "2026-09-01"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.DeleteRenewal(ctx, "sp1", "u1", r.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.GetRenewal(ctx, "sp1", r.ID); !errors.Is(err, ErrRenewalNotFound) {
		t.Fatalf("expected ErrRenewalNotFound after delete, got %v", err)
	}
}

func TestService_DeleteRenewal_NonMember(t *testing.T) {
	svc, _ := newSvc(false)
	err := svc.DeleteRenewal(context.Background(), "sp1", "u1", "r1")
	if !errors.Is(err, ErrNotSpaceMember) {
		t.Fatalf("expected ErrNotSpaceMember, got %v", err)
	}
}

func TestService_requireMember_Error(t *testing.T) {
	accessErr := errors.New("access error")
	svc := NewService(stubStore{}, stubAccess{err: accessErr})
	err := svc.DeleteRenewal(context.Background(), "sp1", "u1", "r1")
	if !errors.Is(err, accessErr) {
		t.Fatalf("expected accessErr, got %v", err)
	}
}
