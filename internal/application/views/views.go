// Package views holds what the use cases return: plain copies of the
// aggregate, so an adapter never holds domain objects.
package views

import (
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// Summary is a list row. It deliberately has no contact data.
type Summary struct {
	ApplicationID string
	PartnerID     string
	LegalName     string
	CountryCode   string
	Lanes         []string
	// AckWindowMinutes is 0 without the VENDOR lane.
	AckWindowMinutes int
	AgreementVersion string
	Status           string
	DecisionReason   string
	SubmittedAt      time.Time
	DecidedAt        time.Time
	Version          int64
}

// Application is one application, contact data included.
type Application struct {
	Summary
	ContactName  string
	ContactEmail string
}

// Page is one page of summaries; Next is nil on the last page.
type Page struct {
	Items []Summary
	Next  *repository.Position
}

// SummaryFrom copies a into a list row.
func SummaryFrom(a *partnerapplication.Application) Summary {
	s := a.Snapshot()
	lanes := make([]string, len(s.Lanes))
	for i, l := range s.Lanes {
		lanes[i] = string(l)
	}
	return Summary{
		ApplicationID: string(s.ID), PartnerID: string(s.PartnerID), LegalName: s.LegalName, CountryCode: s.CountryCode,
		Lanes: lanes, AckWindowMinutes: s.AckWindowMinutes, AgreementVersion: s.AgreementVersion, Status: string(s.Status),
		DecisionReason: s.DecisionReason, SubmittedAt: s.SubmittedAt, DecidedAt: s.DecidedAt, Version: s.Version,
	}
}

// From copies a into the full view.
func From(a *partnerapplication.Application) Application {
	s := a.Snapshot()
	return Application{Summary: SummaryFrom(a), ContactName: s.ContactName, ContactEmail: s.ContactEmail}
}
