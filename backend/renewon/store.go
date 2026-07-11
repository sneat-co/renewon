package renewon

import (
	"context"
	"errors"

	"github.com/sneat-co/renewon/backend/renewon/dto4renewon"
)

// ErrRenewalNotFound is returned when a renewal record does not exist.
var ErrRenewalNotFound = errors.New("renewon: renewal not found")

// Renewal is a renewal aggregate: its space, id and persisted body.
type Renewal struct {
	SpaceID string
	ID      string
	Dbo     dto4renewon.RenewalDbo
}

// RenewalStore persists renewal records. Writes go through the backend (admin
// SDK); reads for lists are served client-side from Firestore, so the store
// only needs by-key create/get/delete.
type RenewalStore interface {
	CreateRenewal(ctx context.Context, r Renewal) error
	GetRenewal(ctx context.Context, spaceID, id string) (Renewal, error)
	DeleteRenewal(ctx context.Context, spaceID, id string) error
}
