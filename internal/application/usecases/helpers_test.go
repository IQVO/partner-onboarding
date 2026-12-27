package usecases_test

import (
	"context"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/memory"
	"github.com/claudioed/partner-onboarding/internal/application/usecases"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

var t0 = time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)

// recorder is the ports.ApplicationMetrics of the tests.
type recorder struct{ statuses []partnerapplication.Status }

func (r *recorder) StatusReached(_ context.Context, s partnerapplication.Status) {
	r.statuses = append(r.statuses, s)
}

type fixture struct {
	store   *memory.Store
	clock   *memory.Clock
	metrics *recorder
	deps    usecases.Deps
}

func newFixture() *fixture {
	clock := memory.NewClock(t0)
	store := memory.NewStore(clock)
	f := &fixture{store: store, clock: clock, metrics: &recorder{}}
	f.deps = usecases.Deps{
		Applications: store.Applications(), Outbox: store.Outbox(), UoW: store.UnitOfWork(),
		Clock: clock, IDs: &memory.SequentialIDs{}, Metrics: f.metrics,
	}
	return f
}

func submission(partner string) partnerapplication.Submission {
	window := 240
	return partnerapplication.Submission{
		PartnerID: partnerapplication.PartnerID(partner), LegalName: "Blue Heron Supplies",
		ContactName: "Ada Example", ContactEmail: "ada@example.test", CountryCode: "NL",
		Lanes:            []partnerapplication.Lane{partnerapplication.LaneSeller, partnerapplication.LaneVendor},
		AckWindowMinutes: &window, AgreementVersion: "2026-01",
	}
}

func (f *fixture) submit(t *testing.T, partner string) string {
	t.Helper()
	v, err := usecases.SubmitApplication{Deps: f.deps}.Execute(context.Background(), submission(partner))
	if err != nil {
		t.Fatalf("submit %s: %v", partner, err)
	}
	return v.ApplicationID
}

func (f *fixture) eventNames() []string {
	events := f.store.Events()
	names := make([]string, len(events))
	for i, e := range events {
		names[i] = e.EventName()
	}
	return names
}
