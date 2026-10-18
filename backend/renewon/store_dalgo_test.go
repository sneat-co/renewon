package renewon

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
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

func TestDalgoStore_Errors(t *testing.T) {
	ctx := context.Background()

	// 1. Create error
	setErr := errors.New("set failed")
	cdbSet := customDB{
		DB: sneatcoretesting.NewMemoryDB(),
		mockReadwriteTx: func(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
			return f(ctx, customReadwriteTransaction{
				mockSet: func(ctx context.Context, r record.Record) error {
					return setErr
				},
			})
		},
	}
	sSet := NewDalgoStore(cdbSet)
	r := Renewal{SpaceID: "sp1", ID: "r1"}
	if err := sSet.CreateRenewal(ctx, r); !errors.Is(err, setErr) {
		t.Fatalf("expected setErr on Create, got %v", err)
	}

	// 2. Get error (non-not-found)
	getErr := errors.New("get failed")
	cdbGet := customDB{
		DB: sneatcoretesting.NewMemoryDB(),
		mockReadonlyTx: func(ctx context.Context, f dal.ROTxWorker, options ...dal.TransactionOption) error {
			return f(ctx, customReadTransaction{
				mockGet: func(ctx context.Context, r record.Record) error {
					return getErr
				},
			})
		},
	}
	sGet := NewDalgoStore(cdbGet)
	if _, err := sGet.GetRenewal(ctx, "sp1", "r1"); !errors.Is(err, getErr) {
		t.Fatalf("expected getErr on Get, got %v", err)
	}

	// 3. Delete error
	deleteErr := errors.New("delete failed")
	cdbDelete := customDB{
		DB: sneatcoretesting.NewMemoryDB(),
		mockReadwriteTx: func(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
			return f(ctx, customReadwriteTransaction{
				mockDelete: func(ctx context.Context, key *record.Key) error {
					return deleteErr
				},
			})
		},
	}
	sDelete := NewDalgoStore(cdbDelete)
	if err := sDelete.DeleteRenewal(ctx, "sp1", "r1"); !errors.Is(err, deleteErr) {
		t.Fatalf("expected deleteErr on Delete, got %v", err)
	}
}
