// Package usecases holds the application's use cases: one per operation of the
// REST contract. Every command follows one shape inside ONE ports.UnitOfWork:
// load the aggregate, call the domain, save it, append the raised events to the
// outbox and return a view. Domain and port errors pass through unchanged
// (errors.Is keeps working): the HTTP adapter maps them to problem types.
package usecases

import (
	"context"
	"errors"
	"fmt"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/views"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Deps bundles the ports the use cases need.
type Deps struct {
	Applications ports.ApplicationRepository
	Outbox       ports.EventOutbox
	UoW          ports.UnitOfWork
	Clock        ports.Clock
	IDs          ports.IDGenerator
	// Metrics records each state an application reaches; nil records nothing.
	Metrics ports.ApplicationMetrics
}

// commandAttempts is how often a command runs when another writer got in
// between its load and its save.
const commandAttempts = 2

// change is the outcome of one attempt of a command.
type change struct {
	view views.Application
	// changed reports that the aggregate raised an event, so its state moved.
	changed bool
}

// transact runs attempt in a unit of work. A ports.ErrConcurrentUpdate means
// another writer got in between the load and the save, so the whole attempt
// runs again on fresh state before the conflict is reported.
func (d Deps) transact(ctx context.Context, attempt func(ctx context.Context) (change, error)) (views.Application, error) {
	var out change
	run := func(ctx context.Context) error {
		v, err := attempt(ctx)
		if err != nil {
			return err
		}
		out = v
		return nil
	}
	var err error
	for range commandAttempts {
		if err = d.UoW.Do(ctx, run); !errors.Is(err, ports.ErrConcurrentUpdate) {
			break
		}
	}
	if err != nil {
		return views.Application{}, err
	}
	if out.changed && d.Metrics != nil {
		d.Metrics.StatusReached(ctx, partnerapplication.Status(out.view.Status))
	}
	return out.view, nil
}

// store saves the aggregate and appends what it raised.
func (d Deps) store(ctx context.Context, a *partnerapplication.Application, events []shared.Event) (change, error) {
	if err := d.Applications.Save(ctx, a); err != nil {
		return change{}, err
	}
	if err := d.Outbox.Append(ctx, events...); err != nil {
		return change{}, fmt.Errorf("append events to outbox: %w", err)
	}
	return change{view: views.From(a), changed: true}, nil
}

// apply runs one command of an existing application. A command already in
// effect raises nothing and saves nothing.
func (d Deps) apply(ctx context.Context, id string,
	command func(a *partnerapplication.Application) ([]shared.Event, error),
) (views.Application, error) {
	return d.transact(ctx, func(ctx context.Context) (change, error) {
		a, err := d.Applications.Get(ctx, partnerapplication.ID(id))
		if err != nil {
			return change{}, err
		}
		events, err := command(a)
		if err != nil {
			return change{}, err
		}
		if len(events) == 0 {
			return change{view: views.From(a)}, nil
		}
		return d.store(ctx, a, events)
	})
}
