package partnerapplication_test

import (
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

const (
	appID     = partnerapplication.ID("app-1")
	partnerID = partnerapplication.PartnerID("heron-supplies")
)

var t0 = time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)

func minutes(n int) *int { return &n }

// submission is a valid application for both lanes. Every value is synthetic.
func submission() partnerapplication.Submission {
	return partnerapplication.Submission{
		PartnerID:        partnerID,
		LegalName:        "Blue Heron Supplies",
		ContactName:      "Ada Example",
		ContactEmail:     "ada@example.test",
		CountryCode:      "NL",
		Lanes:            []partnerapplication.Lane{partnerapplication.LaneVendor, partnerapplication.LaneSeller},
		AckWindowMinutes: minutes(240),
		AgreementVersion: "2026-01",
	}
}

func submitted(t *testing.T) *partnerapplication.Application {
	t.Helper()
	a, _, err := partnerapplication.Submit(appID, submission(), t0)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	return a
}

// in returns a freshly submitted application driven to status s.
func in(t *testing.T, s partnerapplication.Status) *partnerapplication.Application {
	t.Helper()
	a := submitted(t)
	var err error
	switch s {
	case partnerapplication.StatusSubmitted:
	case partnerapplication.StatusUnderReview:
		_, err = a.StartReview(t0.Add(time.Minute))
	case partnerapplication.StatusApproved:
		if _, err = a.StartReview(t0.Add(time.Minute)); err == nil {
			_, err = a.Approve(t0.Add(2 * time.Minute))
		}
	case partnerapplication.StatusRejected:
		if _, err = a.StartReview(t0.Add(time.Minute)); err == nil {
			_, err = a.Reject("incomplete papers", t0.Add(2*time.Minute))
		}
	case partnerapplication.StatusWithdrawn:
		_, err = a.Withdraw(t0.Add(time.Minute))
	}
	if err != nil {
		t.Fatalf("drive to %s: %v", s, err)
	}
	return a
}

var allStatuses = []partnerapplication.Status{
	partnerapplication.StatusSubmitted, partnerapplication.StatusUnderReview,
	partnerapplication.StatusApproved, partnerapplication.StatusRejected,
	partnerapplication.StatusWithdrawn,
}
