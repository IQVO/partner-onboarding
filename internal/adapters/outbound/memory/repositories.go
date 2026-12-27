package memory

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

var (
	_ ports.ApplicationRepository = (*ApplicationRepository)(nil)
	_ ports.EventOutbox           = (*Outbox)(nil)
	_ ports.UnitOfWork            = (*UnitOfWork)(nil)
	_ ports.IdempotencyStore      = (*IdempotencyStore)(nil)
)

// ApplicationRepository is the in-memory ports.ApplicationRepository.
type ApplicationRepository struct{ s *Store }

// Get implements ports.ApplicationRepository.
func (r *ApplicationRepository) Get(ctx context.Context, id partnerapplication.ID) (*partnerapplication.Application, error) {
	defer r.s.enter(ctx)()
	snap, ok := r.s.applications[id]
	if !ok {
		return nil, fmt.Errorf("application %s: %w", id, ports.ErrNotFound)
	}
	return partnerapplication.Restore(snap)
}

// Save implements ports.ApplicationRepository.
func (r *ApplicationRepository) Save(ctx context.Context, a *partnerapplication.Application) error {
	defer r.s.enter(ctx)()
	snap := a.Snapshot()
	stored, exists := r.s.applications[snap.ID]
	loaded := a.LoadedVersion()
	if loaded == 0 && exists || loaded > 0 && (!exists || stored.Version != loaded) {
		return fmt.Errorf("application %s loaded at version %d: %w", snap.ID, loaded, ports.ErrConcurrentUpdate)
	}
	if r.held(snap) {
		return fmt.Errorf("application %s: %w", snap.ID, partnerapplication.ErrPartnerIDTaken)
	}
	r.s.applications[snap.ID] = snap
	a.MarkPersisted()
	return nil
}

// held is the partial unique index of the real adapter.
func (r *ApplicationRepository) held(snap partnerapplication.Snapshot) bool {
	if !snap.Status.HoldsPartnerID() {
		return false
	}
	for id, other := range r.s.applications {
		if id != snap.ID && other.PartnerID == snap.PartnerID && other.Status.HoldsPartnerID() {
			return true
		}
	}
	return false
}

// compare orders applications by (submittedAt, applicationId).
func compare(a, b partnerapplication.Snapshot) int {
	if c := a.SubmittedAt.Compare(b.SubmittedAt); c != 0 {
		return c
	}
	return strings.Compare(string(a.ID), string(b.ID))
}

// List implements ports.ApplicationRepository.
func (r *ApplicationRepository) List(ctx context.Context, f repository.ListFilter) ([]*partnerapplication.Application, error) {
	defer r.s.enter(ctx)()
	var rows []partnerapplication.Snapshot
	for _, s := range r.s.applications {
		if matches(s, f) {
			rows = append(rows, s)
		}
	}
	slices.SortFunc(rows, compare)
	rows = rows[:min(len(rows), f.Limit)]
	out := make([]*partnerapplication.Application, len(rows))
	for i, s := range rows {
		a, err := partnerapplication.Restore(s)
		if err != nil {
			return nil, err
		}
		out[i] = a
	}
	return out, nil
}

func matches(s partnerapplication.Snapshot, f repository.ListFilter) bool {
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	return f.After == nil || compare(s, partnerapplication.Snapshot{SubmittedAt: f.After.SubmittedAt, ID: f.After.ID}) > 0
}

// Outbox is the in-memory ports.EventOutbox.
type Outbox struct{ s *Store }

// Append implements ports.EventOutbox.
func (o *Outbox) Append(ctx context.Context, events ...shared.Event) error {
	defer o.s.enter(ctx)()
	o.s.outbox = append(o.s.outbox, events...)
	return nil
}
