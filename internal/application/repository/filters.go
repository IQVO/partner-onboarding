// Package repository holds the plain query vocabulary of the repositories (the
// ports package stays interfaces-only).
package repository

import (
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// Position is the keyset a page starts after: the last row's sort key and id.
type Position struct {
	SubmittedAt time.Time
	ID          partnerapplication.ID
}

// ListFilter selects a page of applications.
type ListFilter struct {
	// Status filters by state; "" keeps every state.
	Status partnerapplication.Status
	// After, when set, starts strictly after that position.
	After *Position
	// Limit is the most rows returned.
	Limit int
}
