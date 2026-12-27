package partnerapplication

import (
	"fmt"
	"slices"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// move changes the status to target when the current one is in from. It reports
// false, without an error, when the command is already in effect.
func (a *Application) move(target Status, from ...Status) (bool, error) {
	if a.s.Status == target {
		return false, nil
	}
	if !slices.Contains(from, a.s.Status) {
		return false, fmt.Errorf("%w: a %s application cannot become %s", shared.ErrIllegalTransition, a.s.Status, target)
	}
	a.s.Status = target
	a.s.Version++
	return true, nil
}

// StartReview moves SUBMITTED to UNDER_REVIEW.
func (a *Application) StartReview(now time.Time) ([]shared.Event, error) {
	changed, err := a.move(StatusUnderReview, StatusSubmitted)
	if !changed {
		return nil, err
	}
	return []shared.Event{ReviewStarted{
		Header: a.header(shared.UTC(now)), ApplicationID: a.s.ID, PartnerID: a.s.PartnerID,
	}}, nil
}

// Approve moves UNDER_REVIEW to APPROVED.
func (a *Application) Approve(now time.Time) ([]shared.Event, error) {
	changed, err := a.move(StatusApproved, StatusUnderReview)
	if !changed {
		return nil, err
	}
	a.s.DecidedAt = shared.UTC(now)
	return []shared.Event{Approved{
		Header: a.header(a.s.DecidedAt), ApplicationID: a.s.ID, PartnerID: a.s.PartnerID,
		LegalName: a.s.LegalName, Lanes: slices.Clone(a.s.Lanes), AckWindowMinutes: a.s.AckWindowMinutes,
	}}, nil
}

// Reject moves UNDER_REVIEW to REJECTED with a reason. The reason is checked
// first: a request without one is invalid in every state.
func (a *Application) Reject(reason string, now time.Time) ([]shared.Event, error) {
	if !shared.ValidText(reason, MaxReason) {
		return nil, shared.Invalid("reason must be 1 to %d trimmed characters", MaxReason)
	}
	changed, err := a.move(StatusRejected, StatusUnderReview)
	if !changed {
		return nil, err
	}
	a.s.DecisionReason, a.s.DecidedAt = reason, shared.UTC(now)
	return []shared.Event{Rejected{
		Header: a.header(a.s.DecidedAt), ApplicationID: a.s.ID, PartnerID: a.s.PartnerID, Reason: reason,
	}}, nil
}

// Withdraw moves SUBMITTED or UNDER_REVIEW to WITHDRAWN.
func (a *Application) Withdraw(now time.Time) ([]shared.Event, error) {
	changed, err := a.move(StatusWithdrawn, StatusSubmitted, StatusUnderReview)
	if !changed {
		return nil, err
	}
	return []shared.Event{Withdrawn{
		Header: a.header(shared.UTC(now)), ApplicationID: a.s.ID, PartnerID: a.s.PartnerID,
	}}, nil
}
