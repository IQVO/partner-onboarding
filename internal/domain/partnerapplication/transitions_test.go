package partnerapplication_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

type command struct {
	name string
	run  func(*partnerapplication.Application, time.Time) ([]shared.Event, error)
	// from lists the statuses the command changes; to is the result.
	from  []partnerapplication.Status
	to    partnerapplication.Status
	event string
}

func commands() []command {
	type app = *partnerapplication.Application
	return []command{
		{
			"startReview", func(a app, at time.Time) ([]shared.Event, error) { return a.StartReview(at) },
			[]partnerapplication.Status{partnerapplication.StatusSubmitted},
			partnerapplication.StatusUnderReview, "PartnerApplicationReviewStarted",
		},
		{
			"approve", func(a app, at time.Time) ([]shared.Event, error) { return a.Approve(at) },
			[]partnerapplication.Status{partnerapplication.StatusUnderReview},
			partnerapplication.StatusApproved, "PartnerApplicationApproved",
		},
		{
			"reject", func(a app, at time.Time) ([]shared.Event, error) { return a.Reject("not eligible", at) },
			[]partnerapplication.Status{partnerapplication.StatusUnderReview},
			partnerapplication.StatusRejected, "PartnerApplicationRejected",
		},
		{
			"withdraw", func(a app, at time.Time) ([]shared.Event, error) { return a.Withdraw(at) },
			[]partnerapplication.Status{partnerapplication.StatusSubmitted, partnerapplication.StatusUnderReview},
			partnerapplication.StatusWithdrawn, "PartnerApplicationWithdrawn",
		},
	}
}

func contains(s []partnerapplication.Status, v partnerapplication.Status) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// TestEveryCommandInEveryStatus walks the whole 4x5 transition table: a change
// with one event, a repeat that is a no-op, or illegal-transition.
func TestEveryCommandInEveryStatus(t *testing.T) {
	for _, c := range commands() {
		for _, from := range allStatuses {
			switch {
			case contains(c.from, from):
				assertChanges(t, c, from)
			case from == c.to:
				assertNoOp(t, c, from)
			default:
				assertIllegal(t, c, from)
			}
		}
	}
}

func apply(t *testing.T, c command, from partnerapplication.Status) (before, after partnerapplication.Snapshot, events []shared.Event, err error) {
	t.Helper()
	a := in(t, from)
	before = a.Snapshot()
	events, err = c.run(a, t0.Add(time.Hour))
	return before, a.Snapshot(), events, err
}

func assertChanges(t *testing.T, c command, from partnerapplication.Status) {
	t.Helper()
	before, after, events, err := apply(t, c, from)
	if err != nil || len(events) != 1 || after.Status != c.to || after.Version != before.Version+1 {
		t.Errorf("%s from %s: events %v, err %v, after %+v", c.name, from, events, err, after)
		return
	}
	e := events[0]
	if e.EventName() != c.event || e.AggregateVersion() != after.Version || !e.OccurredAt().Equal(t0.Add(time.Hour)) ||
		e.SubjectID() != "app-1" || e.Entity() != "partnerapplication" {
		t.Errorf("%s from %s: event %+v", c.name, from, e)
	}
}

func assertNoOp(t *testing.T, c command, from partnerapplication.Status) {
	t.Helper()
	before, after, events, err := apply(t, c, from)
	if err != nil || len(events) != 0 || !reflect.DeepEqual(before, after) {
		t.Errorf("%s repeated in %s: events %v, err %v, after %+v", c.name, from, events, err, after)
	}
}

func assertIllegal(t *testing.T, c command, from partnerapplication.Status) {
	t.Helper()
	before, after, events, err := apply(t, c, from)
	if !errors.Is(err, shared.ErrIllegalTransition) || len(events) != 0 || !reflect.DeepEqual(before, after) {
		t.Errorf("%s from %s: events %v, err %v, after %+v; want illegal-transition", c.name, from, events, err, after)
	}
}

func TestApproveCarriesTheAccountFacts(t *testing.T) {
	a := in(t, partnerapplication.StatusUnderReview)
	events, err := a.Approve(t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	ev := events[0].(partnerapplication.Approved)
	if ev.ApplicationID != appID || ev.PartnerID != partnerID || ev.LegalName != "Blue Heron Supplies" ||
		len(ev.Lanes) != 2 || ev.AckWindowMinutes != 240 {
		t.Fatalf("event = %+v", ev)
	}
	ev.Lanes[0] = "OTHER"
	s := a.Snapshot()
	if s.Lanes[0] != partnerapplication.LaneSeller || !s.DecidedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("snapshot = %+v", s)
	}
}

func TestApproveOfASellerCarriesNoWindow(t *testing.T) {
	sub := submission()
	seller(&sub)
	a, _, err := partnerapplication.Submit(appID, sub, t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.StartReview(t0); err != nil {
		t.Fatal(err)
	}
	events, err := a.Approve(t0)
	if err != nil {
		t.Fatal(err)
	}
	if got := events[0].(partnerapplication.Approved).AckWindowMinutes; got != 0 {
		t.Errorf("ack window = %d, want 0", got)
	}
}

func TestRejectRecordsTheReason(t *testing.T) {
	a := in(t, partnerapplication.StatusUnderReview)
	reason := strings.Repeat("é", 200)
	events, err := a.Reject(reason, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	ev := events[0].(partnerapplication.Rejected)
	s := a.Snapshot()
	if ev.Reason != reason || ev.ApplicationID != appID || ev.PartnerID != partnerID ||
		s.DecisionReason != reason || !s.DecidedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("event = %+v, snapshot = %+v", ev, s)
	}
}

func TestRejectNeedsAReason(t *testing.T) {
	for name, reason := range map[string]string{
		"empty": "", "blank": "   ", "untrimmed": " x", "too long": strings.Repeat("a", 201), "control": "a\nb",
	} {
		for _, from := range allStatuses {
			a := in(t, from)
			before := a.Snapshot()
			events, err := a.Reject(reason, t0)
			if !errors.Is(err, shared.ErrValidation) || len(events) != 0 || a.Snapshot().Version != before.Version {
				t.Errorf("%s reason from %s: events %v, err %v", name, from, events, err)
			}
		}
	}
}

func TestEventsOfReviewAndWithdrawalNameTheApplication(t *testing.T) {
	a := submitted(t)
	events, err := a.StartReview(t0)
	if err != nil {
		t.Fatal(err)
	}
	started := events[0].(partnerapplication.ReviewStarted)
	events, err = a.Withdraw(t0)
	if err != nil {
		t.Fatal(err)
	}
	withdrawn := events[0].(partnerapplication.Withdrawn)
	if started.ApplicationID != appID || started.PartnerID != partnerID ||
		withdrawn.ApplicationID != appID || withdrawn.PartnerID != partnerID || !a.Snapshot().DecidedAt.IsZero() {
		t.Fatalf("events = %+v %+v", started, withdrawn)
	}
}

func TestHoldsPartnerID(t *testing.T) {
	want := map[partnerapplication.Status]bool{
		partnerapplication.StatusSubmitted: true, partnerapplication.StatusUnderReview: true,
		partnerapplication.StatusApproved: true, partnerapplication.StatusRejected: false,
		partnerapplication.StatusWithdrawn: false,
	}
	for s, w := range want {
		if got := s.HoldsPartnerID(); got != w {
			t.Errorf("%s.HoldsPartnerID() = %v, want %v", s, got, w)
		}
		if !s.Valid() {
			t.Errorf("%s must be valid", s)
		}
	}
	if partnerapplication.Status("OTHER").Valid() {
		t.Error("OTHER must not be valid")
	}
}
