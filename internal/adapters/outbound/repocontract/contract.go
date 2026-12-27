// Package repocontract is the repository contract suite: the behaviours every
// persistence adapter (the in-memory doubles and Postgres) must show. It is
// test support (it imports "testing") kept out of _test.go files so both
// adapters can run it; the shipped binary never links it (enforced by
// internal/architecture).
package repocontract

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Env is what an adapter hands to the suite. Every test gets a fresh Env.
type Env struct {
	Applications ports.ApplicationRepository
	Outbox       ports.EventOutbox
	UoW          ports.UnitOfWork
	Idempotency  ports.IdempotencyStore
	// Clock is the store's time authority: the idempotency cases stamp
	// records with it, so an expired record expires relative to the SAME clock
	// the store judges the TTL with.
	Clock ports.Clock
	// OutboxCount returns how many events the outbox holds.
	OutboxCount func(t *testing.T) int
}

// Run executes the whole suite; newEnv must return an empty Env each time.
func Run(t *testing.T, newEnv func(t *testing.T) Env) {
	t.Helper()
	suites := []struct {
		name string
		run  func(*testing.T, Env)
	}{
		{"applications", testApplications},
		{"versions", testVersions},
		{"partner id", testPartnerID},
		{"concurrent partner id", testConcurrentPartnerID},
		{"list", testList},
		{"unit of work", testUnitOfWork},
		{"idempotency", testIdempotency},
	}
	for _, s := range suites {
		t.Run(s.name, func(t *testing.T) { s.run(t, newEnv(t)) })
	}
}

var t0 = time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC)

// at returns t0 plus m minutes.
func at(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }

var bg = context.Background

var errBoom = errors.New("boom")

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

// newApplication builds a SUBMITTED application for both lanes.
func newApplication(t *testing.T, id, partner string, submitted time.Time) (*partnerapplication.Application, []shared.Event) {
	t.Helper()
	window := 240
	a, events, err := partnerapplication.Submit(partnerapplication.ID(id), partnerapplication.Submission{
		PartnerID: partnerapplication.PartnerID(partner), LegalName: "Blue Heron Supplies", ContactName: "Ada Example",
		ContactEmail: "ada@example.test", CountryCode: "NL", AckWindowMinutes: &window, AgreementVersion: "2026-01",
		Lanes: []partnerapplication.Lane{partnerapplication.LaneSeller, partnerapplication.LaneVendor},
	}, submitted)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	return a, events
}

// save stores a new application for partner.
func save(t *testing.T, e Env, id, partner string, submitted time.Time) *partnerapplication.Application {
	t.Helper()
	a, _ := newApplication(t, id, partner, submitted)
	must(t, e.Applications.Save(bg(), a))
	return a
}
