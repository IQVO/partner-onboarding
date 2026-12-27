// Package partnerapplication is the PartnerApplication aggregate: one company's
// request to become a partner of the retail network, reviewed and decided by a
// network partner manager (ADR 0002).
//
// States: SUBMITTED -> UNDER_REVIEW -> APPROVED or REJECTED; WITHDRAWN from
// SUBMITTED or UNDER_REVIEW. Approve and reject need UNDER_REVIEW and reject
// needs a reason. Repeating a command already in effect is a no-op without an
// event; every other transition is shared.ErrIllegalTransition.
package partnerapplication

import (
	"errors"
	"slices"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// ErrPartnerIDTaken is raised when another application of the same partnerId is
// SUBMITTED, UNDER_REVIEW or APPROVED (problem type partner-id-taken, 409). It
// spans aggregates, so the repository that stores them raises it.
var ErrPartnerIDTaken = errors.New("partner id is taken")

// ID identifies an application (applicationId), issued by the server.
type ID string

// PartnerID is the account id the applicant asks for.
type PartnerID string

// Lane is one way of working with the network.
type Lane string

// The lanes.
const (
	LaneSeller Lane = "SELLER"
	LaneVendor Lane = "VENDOR"
)

// Valid reports whether l is a known lane.
func (l Lane) Valid() bool { return l == LaneSeller || l == LaneVendor }

// Status is the lifecycle state of an application.
type Status string

// The states of an application.
const (
	StatusSubmitted   Status = "SUBMITTED"
	StatusUnderReview Status = "UNDER_REVIEW"
	StatusApproved    Status = "APPROVED"
	StatusRejected    Status = "REJECTED"
	StatusWithdrawn   Status = "WITHDRAWN"
)

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	switch s {
	case StatusSubmitted, StatusUnderReview, StatusApproved, StatusRejected, StatusWithdrawn:
		return true
	}
	return false
}

// HoldsPartnerID reports whether an application in this state keeps its
// partnerId from any other application.
func (s Status) HoldsPartnerID() bool {
	return s == StatusSubmitted || s == StatusUnderReview || s == StatusApproved
}

// Snapshot is the persisted form of an application. Restore validates it.
type Snapshot struct {
	ID           ID
	PartnerID    PartnerID
	LegalName    string
	ContactName  string
	ContactEmail string
	CountryCode  string
	// Lanes is sorted and without repeats.
	Lanes []Lane
	// AckWindowMinutes is 0 without the VENDOR lane.
	AckWindowMinutes int
	AgreementVersion string
	Status           Status
	DecisionReason   string
	SubmittedAt      time.Time
	// DecidedAt is the instant of the approval or rejection, else zero.
	DecidedAt time.Time
	Version   int64
}

// Application is the aggregate root.
type Application struct {
	s      Snapshot
	loaded int64
}

// Submission is what an applicant sends.
type Submission struct {
	PartnerID    PartnerID
	LegalName    string
	ContactName  string
	ContactEmail string
	CountryCode  string
	Lanes        []Lane
	// AckWindowMinutes is required with the VENDOR lane and refused without
	// it, so an absent value is nil and never 0.
	AckWindowMinutes *int
	AgreementVersion string
}

// Submit creates a SUBMITTED application at version 1 and raises Submitted.
func Submit(id ID, in Submission, now time.Time) (*Application, []shared.Event, error) {
	s := Snapshot{
		ID: id, PartnerID: in.PartnerID, LegalName: in.LegalName, ContactName: in.ContactName,
		ContactEmail: in.ContactEmail, CountryCode: in.CountryCode, Lanes: slices.Clone(in.Lanes),
		AgreementVersion: in.AgreementVersion, Status: StatusSubmitted, SubmittedAt: shared.UTC(now), Version: 1,
	}
	slices.Sort(s.Lanes)
	if in.AckWindowMinutes != nil {
		if !slices.Contains(s.Lanes, LaneVendor) {
			return nil, nil, shared.Invalid("ackWindowMinutes is only accepted with the VENDOR lane")
		}
		s.AckWindowMinutes = *in.AckWindowMinutes
	}
	if err := check(s); err != nil {
		return nil, nil, shared.Invalid("%v", err)
	}
	a := &Application{s: s}
	return a, []shared.Event{Submitted{
		Header: a.header(s.SubmittedAt), ApplicationID: id, PartnerID: s.PartnerID, Lanes: slices.Clone(s.Lanes),
	}}, nil
}

// Snapshot returns the persisted form; it shares nothing with the aggregate.
func (a *Application) Snapshot() Snapshot {
	s := a.s
	s.Lanes = slices.Clone(s.Lanes)
	return s
}

// LoadedVersion is the version the aggregate was loaded at; 0 for a new one.
func (a *Application) LoadedVersion() int64 { return a.loaded }

// MarkPersisted records that the current version is the stored one.
func (a *Application) MarkPersisted() { a.loaded = a.s.Version }

func (a *Application) header(at time.Time) shared.Header {
	return shared.Header{Version: a.s.Version, At: at}
}
