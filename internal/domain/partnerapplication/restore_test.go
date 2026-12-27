package partnerapplication_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

func TestRestoreRoundTripsEveryStatus(t *testing.T) {
	for _, s := range allStatuses {
		snap := in(t, s).Snapshot()
		a, err := partnerapplication.Restore(snap)
		if err != nil {
			t.Fatalf("%s: Restore: %v", s, err)
		}
		if !reflect.DeepEqual(a.Snapshot(), snap) || a.LoadedVersion() != snap.Version {
			t.Errorf("%s: restored %+v (loaded %d), want %+v", s, a.Snapshot(), a.LoadedVersion(), snap)
		}
	}
}

func TestRestoreNormalizesTimesToUTCMicroseconds(t *testing.T) {
	snap := in(t, partnerapplication.StatusApproved).Snapshot()
	zone := time.FixedZone("x", 7200)
	snap.SubmittedAt = snap.SubmittedAt.Add(1500 * time.Nanosecond).In(zone)
	snap.DecidedAt = snap.DecidedAt.Add(2500 * time.Nanosecond).In(zone)
	a, err := partnerapplication.Restore(snap)
	if err != nil {
		t.Fatal(err)
	}
	got := a.Snapshot()
	if got.SubmittedAt.Location() != time.UTC || got.SubmittedAt.Nanosecond() != 1000 ||
		got.DecidedAt.Location() != time.UTC || got.DecidedAt.Nanosecond() != 2000 {
		t.Errorf("times = %v %v", got.SubmittedAt, got.DecidedAt)
	}
}

func TestRestoreRefusesACorruptRow(t *testing.T) {
	type snap = partnerapplication.Snapshot
	cases := map[string]struct {
		status partnerapplication.Status
		mutate func(*snap)
	}{
		"no id":                    {partnerapplication.StatusSubmitted, func(s *snap) { s.ID = "" }},
		"bad partner id":           {partnerapplication.StatusSubmitted, func(s *snap) { s.PartnerID = "a b" }},
		"bad legal name":           {partnerapplication.StatusSubmitted, func(s *snap) { s.LegalName = "" }},
		"bad contact email":        {partnerapplication.StatusSubmitted, func(s *snap) { s.ContactEmail = "x" }},
		"no lanes":                 {partnerapplication.StatusSubmitted, func(s *snap) { s.Lanes = nil }},
		"vendor without window":    {partnerapplication.StatusSubmitted, func(s *snap) { s.AckWindowMinutes = 0 }},
		"unknown status":           {partnerapplication.StatusSubmitted, func(s *snap) { s.Status = "OTHER" }},
		"no version":               {partnerapplication.StatusSubmitted, func(s *snap) { s.Version = 0 }},
		"no submission time":       {partnerapplication.StatusSubmitted, func(s *snap) { s.SubmittedAt = time.Time{} }},
		"open with decision time":  {partnerapplication.StatusSubmitted, func(s *snap) { s.DecidedAt = t0 }},
		"approved with no time":    {partnerapplication.StatusApproved, func(s *snap) { s.DecidedAt = time.Time{} }},
		"rejected with no time":    {partnerapplication.StatusRejected, func(s *snap) { s.DecidedAt = time.Time{} }},
		"rejected with no reason":  {partnerapplication.StatusRejected, func(s *snap) { s.DecisionReason = "" }},
		"approved with a reason":   {partnerapplication.StatusApproved, func(s *snap) { s.DecisionReason = "x" }},
		"withdrawn with a reason":  {partnerapplication.StatusWithdrawn, func(s *snap) { s.DecisionReason = "x" }},
		"reason over the limit":    {partnerapplication.StatusRejected, func(s *snap) { s.DecisionReason = " x" }},
		"bad country":              {partnerapplication.StatusSubmitted, func(s *snap) { s.CountryCode = "x" }},
		"bad contact name":         {partnerapplication.StatusSubmitted, func(s *snap) { s.ContactName = "" }},
		"bad agreement version":    {partnerapplication.StatusSubmitted, func(s *snap) { s.AgreementVersion = "" }},
		"withdrawn with decidedAt": {partnerapplication.StatusWithdrawn, func(s *snap) { s.DecidedAt = t0 }},
	}
	for name, c := range cases {
		s := in(t, c.status).Snapshot()
		c.mutate(&s)
		a, err := partnerapplication.Restore(s)
		if !errors.Is(err, shared.ErrInvalidSnapshot) || errors.Is(err, shared.ErrValidation) || a != nil {
			t.Errorf("%s: Restore = %v, %v; want ErrInvalidSnapshot only", name, a, err)
		}
	}
}

func TestMarkPersistedMovesTheLoadedVersion(t *testing.T) {
	a := submitted(t)
	a.MarkPersisted()
	if a.LoadedVersion() != 1 {
		t.Fatalf("loaded = %d", a.LoadedVersion())
	}
	if _, err := a.StartReview(t0); err != nil {
		t.Fatal(err)
	}
	if a.LoadedVersion() != 1 || a.Snapshot().Version != 2 {
		t.Fatalf("loaded = %d version = %d", a.LoadedVersion(), a.Snapshot().Version)
	}
}
