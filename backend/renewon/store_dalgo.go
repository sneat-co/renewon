package renewon

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/renewon/backend/renewon/const4renewon"
	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
)

const (
	spacesCollection   = "spaces"
	extCollection      = "ext"
	renewalsCollection = "renewals"
)

// renewalKey builds the dalgo key for
// spaces/{spaceID}/ext/renewon/renewals/{renewalID} — the canonical location
// shared with the frontend's Firestore reads.
func renewalKey(spaceID, id string) *record.Key {
	space := record.NewKeyWithID(spacesCollection, spaceID)
	ext := record.NewKeyWithParentAndID(space, extCollection, const4renewon.ModuleID)
	return record.NewKeyWithParentAndID(ext, renewalsCollection, id)
}

type dalgoStore struct{ db dal.DB }

// NewDalgoStore returns a RenewalStore backed by the given dalgo database
// (dalgo2memory for tests/dev; a Firestore-backed dalgo DB in production).
func NewDalgoStore(db dal.DB) RenewalStore { return &dalgoStore{db: db} }

func (s *dalgoStore) CreateRenewal(ctx context.Context, r Renewal) error {
	dbo := r.Dbo
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(renewalKey(r.SpaceID, r.ID), &dbo)
		rec.SetError(nil) // mark data valid for write (dalgo2firestore reads record.Data())
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to create renewal: %w", err)
		}
		return nil
	})
}

func (s *dalgoStore) GetRenewal(ctx context.Context, spaceID, id string) (Renewal, error) {
	var dbo dto4renewon.RenewalDbo
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(renewalKey(spaceID, id), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return ErrRenewalNotFound
			}
			return fmt.Errorf("failed to read renewal: %w", err)
		}
		return nil
	})
	if err != nil {
		return Renewal{}, err
	}
	return Renewal{SpaceID: spaceID, ID: id, Dbo: dbo}, nil
}

func (s *dalgoStore) DeleteRenewal(ctx context.Context, spaceID, id string) error {
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := tx.Delete(ctx, renewalKey(spaceID, id)); err != nil {
			return fmt.Errorf("failed to delete renewal: %w", err)
		}
		return nil
	})
}
