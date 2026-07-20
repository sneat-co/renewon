package renewon

import (
	"context"
	"errors"
	"testing"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
)

func TestDalgoStore_CreateGetDelete(t *testing.T) {
	ctx := context.Background()
	store := NewDalgoStore(sneatcoretesting.NewMemoryDB())

	r := Renewal{SpaceID: "sp1", ID: "r1", Dbo: dto4renewon.RenewalDbo{
		Title: "Car insurance", RenewalDate: "2026-09-01", Status: dto4renewon.StatusActive,
	}}
	if err := store.CreateRenewal(ctx, r); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := store.GetRenewal(ctx, "sp1", "r1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Dbo.Title != "Car insurance" || got.Dbo.Status != dto4renewon.StatusActive {
		t.Fatalf("round-trip mismatch: %+v", got.Dbo)
	}

	if err := store.DeleteRenewal(ctx, "sp1", "r1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.GetRenewal(ctx, "sp1", "r1"); !errors.Is(err, ErrRenewalNotFound) {
		t.Fatalf("expected ErrRenewalNotFound after delete, got %v", err)
	}
}
