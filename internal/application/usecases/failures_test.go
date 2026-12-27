package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/application/usecases"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

var errBoom = errors.New("boom")

type brokenOutbox struct{}

func (brokenOutbox) Append(context.Context, ...shared.Event) error { return errBoom }

func TestAFailedOutboxAppendUndoesTheCommand(t *testing.T) {
	f := newFixture()
	id := f.submit(t, "heron")
	f.deps.Outbox = brokenOutbox{}
	if _, err := review(f, id); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
	got, err := usecases.GetApplication{Deps: f.deps}.Execute(bg, id)
	if err != nil || got.Status != "SUBMITTED" || got.Version != 1 {
		t.Fatalf("the change survived: %+v %v", got, err)
	}
	if _, err := (usecases.SubmitApplication{Deps: f.deps}).Execute(bg, submission("other")); !errors.Is(err, errBoom) {
		t.Fatalf("submit err = %v", err)
	}
	if len(f.metrics.statuses) != 1 {
		t.Fatalf("a failed command was counted: %v", f.metrics.statuses)
	}
}

// racing fails the first saves as another writer would.
type racing struct {
	ports.ApplicationRepository
	failures int
}

func (r *racing) Save(ctx context.Context, a *partnerapplication.Application) error {
	if r.failures > 0 {
		r.failures--
		return ports.ErrConcurrentUpdate
	}
	return r.ApplicationRepository.Save(ctx, a)
}

func TestAConcurrentUpdateIsRetriedOnceThenReported(t *testing.T) {
	f := newFixture()
	id := f.submit(t, "heron")
	repo := &racing{ApplicationRepository: f.deps.Applications, failures: 1}
	f.deps.Applications = repo
	if v, err := review(f, id); err != nil || v.Status != "UNDER_REVIEW" {
		t.Fatalf("one conflict must be retried: %+v %v", v, err)
	}
	repo.failures = 2
	if _, err := approve(f, id); !errors.Is(err, ports.ErrConcurrentUpdate) {
		t.Fatalf("two conflicts = %v", err)
	}
}

type brokenList struct{ ports.ApplicationRepository }

func (brokenList) List(context.Context, repository.ListFilter) ([]*partnerapplication.Application, error) {
	return nil, errBoom
}

func TestReadFailuresPassThrough(t *testing.T) {
	f := newFixture()
	f.deps.Applications = brokenList{f.deps.Applications}
	if _, err := (usecases.ListApplications{Deps: f.deps}).Execute(bg, repository.ListFilter{Limit: 10}); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestCommandsRunWithoutMetrics(t *testing.T) {
	f := newFixture()
	f.deps.Metrics = nil
	f.submit(t, "heron")
}
