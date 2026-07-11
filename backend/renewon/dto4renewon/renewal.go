// Package dto4renewon holds the RenewOn wire/persistence DTOs.
package dto4renewon

import (
	"fmt"

	"github.com/strongo/strongoapp/with"
)

// RenewalStatus is the lifecycle state of a renewal.
type RenewalStatus string

const (
	StatusActive    RenewalStatus = "active"
	StatusOverdue   RenewalStatus = "overdue"
	StatusCancelled RenewalStatus = "cancelled"
	StatusDone      RenewalStatus = "done"
)

// Valid reports whether s is a known status.
func (s RenewalStatus) Valid() bool {
	switch s {
	case StatusActive, StatusOverdue, StatusCancelled, StatusDone:
		return true
	}
	return false
}

// Amount is a money value with an ISO currency code.
type Amount struct {
	Value    float64 `json:"value" firestore:"value"`
	Currency string  `json:"currency" firestore:"currency"`
}

// RenewalDbo is a renewal record persisted at
// spaces/{spaceID}/ext/renewon/renewals/{renewalID}. Grouping (upcoming /
// overdue / failed-payment / price-change) is a frontend concern over the read
// stream; the backend only validates and stores.
type RenewalDbo struct {
	Title          string        `json:"title" firestore:"title"`
	CounterpartyID string        `json:"counterpartyID,omitempty" firestore:"counterpartyID,omitempty"`
	RenewalDate    string        `json:"renewalDate" firestore:"renewalDate"` // ISO yyyy-mm-dd
	ExpiryDate     string        `json:"expiryDate,omitempty" firestore:"expiryDate,omitempty"`
	Amount         *Amount       `json:"amount,omitempty" firestore:"amount,omitempty"`
	AutoRenew      *bool         `json:"autoRenew,omitempty" firestore:"autoRenew,omitempty"`
	Status         RenewalStatus `json:"status" firestore:"status"`
	PaymentRisk    bool          `json:"paymentRisk,omitempty" firestore:"paymentRisk,omitempty"`
	DocumentID     string        `json:"documentID,omitempty" firestore:"documentID,omitempty"`
	AssetID        string        `json:"assetID,omitempty" firestore:"assetID,omitempty"`
	with.CreatedFields
}

// Validate checks the required fields and enumerations.
func (r *RenewalDbo) Validate() error {
	if r.Title == "" {
		return fmt.Errorf("missing required field: title")
	}
	if r.RenewalDate == "" {
		return fmt.Errorf("missing required field: renewalDate")
	}
	if !r.Status.Valid() {
		return fmt.Errorf("invalid status: %q", r.Status)
	}
	if r.Amount != nil && r.Amount.Currency == "" {
		return fmt.Errorf("amount.currency is required when amount is set")
	}
	return nil
}
