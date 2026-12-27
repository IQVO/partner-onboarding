// Package memory holds in-memory TEST DOUBLES of the application's out ports.
// They are for unit, BDD and contract tests only: cmd/** never imports this
// package (enforced by internal/architecture) because the service runs on real
// Postgres and Kafka.
//
// Every repository round-trips its aggregate through Snapshot and Restore, so a
// loaded aggregate never aliases stored state and the doubles keep the
// persistence contract of the real adapters.
//
// One Store backs every double. Its UnitOfWork is atomic: it holds the store
// for the whole unit and restores the state taken at the start when the unit
// fails or panics, outbox included.
package memory

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/idempotency"
	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Store is the shared state of the in-memory doubles.
type Store struct {
	mu           sync.Mutex
	applications map[partnerapplication.ID]partnerapplication.Snapshot
	outbox       []shared.Event
	idempotency  map[string]idempotency.Record
	clock        ports.Clock
}

// NewStore returns an empty store. The clock is the authority the
// IdempotencyStore judges the record TTL against.
func NewStore(clock ports.Clock) *Store {
	return &Store{
		applications: map[partnerapplication.ID]partnerapplication.Snapshot{},
		idempotency:  map[string]idempotency.Record{}, clock: clock,
	}
}

// now is the store's time: the injected clock.
func (s *Store) now() time.Time { return s.clock.Now() }

// state is a copy of everything a unit of work can change. Stored values are
// replaced, never edited in place, so copying the map is enough.
type state struct {
	applications map[partnerapplication.ID]partnerapplication.Snapshot
	outbox       []shared.Event
}

func (s *Store) capture() state {
	return state{applications: maps.Clone(s.applications), outbox: slices.Clone(s.outbox)}
}

func (s *Store) restore(st state) { s.applications, s.outbox = st.applications, st.outbox }

// txKey marks a ctx that carries the open unit of work of one store.
type txKey struct{ store *Store }

// enter locks the store for one repository call, unless ctx already carries the
// unit of work that holds it. The returned func releases the lock.
func (s *Store) enter(ctx context.Context) func() {
	if ctx.Value(txKey{s}) != nil {
		return func() {}
	}
	s.mu.Lock()
	return s.mu.Unlock
}

// Applications returns the ApplicationRepository double.
func (s *Store) Applications() *ApplicationRepository { return &ApplicationRepository{s} }

// Outbox returns the EventOutbox double.
func (s *Store) Outbox() *Outbox { return &Outbox{s} }

// UnitOfWork returns the UnitOfWork double.
func (s *Store) UnitOfWork() *UnitOfWork { return &UnitOfWork{s} }

// Idempotency returns the IdempotencyStore double.
func (s *Store) Idempotency() *IdempotencyStore { return &IdempotencyStore{s} }

// Events returns the events the outbox holds, in order.
func (s *Store) Events() []shared.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.outbox)
}
