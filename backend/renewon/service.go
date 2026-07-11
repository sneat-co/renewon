package renewon

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
	"github.com/strongo/strongoapp/with"
)

// ErrNotSpaceMember is returned when the caller is not a member of the space.
var ErrNotSpaceMember = errors.New("renewon: not a member of the space")

// ErrInvalidRenewal wraps DTO validation failures (mapped to HTTP 400).
var ErrInvalidRenewal = errors.New("renewon: invalid renewal")

// nowFunc is a seam so tests can pin createdAt.
var nowFunc = time.Now

// SpaceAccess reports whether a user may write to a space's data. Production
// reads spaces/{spaceID}.userIDs; tests pass a stub.
type SpaceAccess interface {
	IsMember(ctx context.Context, spaceID, userID string) (bool, error)
}

// Service applies authorization + validation over the RenewalStore. Writes are
// backend-only (Firestore rules deny client writes); reads are client-side.
type Service struct {
	store  RenewalStore
	access SpaceAccess
}

// NewService wires a Service over a store and a space-access checker.
func NewService(store RenewalStore, access SpaceAccess) *Service {
	return &Service{store: store, access: access}
}

// CreateRenewal validates and persists a new renewal for a space member.
func (s *Service) CreateRenewal(ctx context.Context, spaceID, userID string, in dto4renewon.RenewalDbo) (Renewal, error) {
	if err := s.requireMember(ctx, spaceID, userID); err != nil {
		return Renewal{}, err
	}
	if in.Status == "" {
		in.Status = dto4renewon.StatusActive
	}
	if err := in.Validate(); err != nil {
		return Renewal{}, fmt.Errorf("%w: %v", ErrInvalidRenewal, err)
	}
	in.CreatedFields = with.CreatedFields{
		CreatedAtField: with.CreatedAtField{CreatedAt: nowFunc()},
		CreatedByField: with.CreatedByField{CreatedBy: userID},
	}
	r := Renewal{SpaceID: spaceID, ID: newRenewalID(), Dbo: in}
	if err := s.store.CreateRenewal(ctx, r); err != nil {
		return Renewal{}, err
	}
	return r, nil
}

// DeleteRenewal removes a renewal for a space member.
func (s *Service) DeleteRenewal(ctx context.Context, spaceID, userID, id string) error {
	if err := s.requireMember(ctx, spaceID, userID); err != nil {
		return err
	}
	return s.store.DeleteRenewal(ctx, spaceID, id)
}

func (s *Service) requireMember(ctx context.Context, spaceID, userID string) error {
	ok, err := s.access.IsMember(ctx, spaceID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotSpaceMember
	}
	return nil
}

func newRenewalID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
