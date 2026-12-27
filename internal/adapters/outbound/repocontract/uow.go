package repocontract

import (
	"context"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// contextT keeps the suite's unit-of-work closures short.
type contextT = context.Context

func testUnitOfWork(t *testing.T, e Env) {
	t.Run("a unit that fails rolls back every table", func(t *testing.T) { uowRollback(t, e) })
	t.Run("a unit that succeeds commits everything", func(t *testing.T) { uowCommit(t, e) })
	t.Run("a nested unit joins the outer one", func(t *testing.T) { uowNested(t, e) })
	t.Run("a nested unit that fails undoes only itself", func(t *testing.T) { uowNestedFailure(t, e) })
}

func saveAndAppend(ctx contextT, t *testing.T, e Env, id, partner string) {
	t.Helper()
	a, events := newApplication(t, id, partner, t0)
	must(t, e.Applications.Save(ctx, a))
	must(t, e.Outbox.Append(ctx, events...))
}

func wantStored(t *testing.T, e Env, id string, stored bool) {
	t.Helper()
	_, err := e.Applications.Get(bg(), partnerapplication.ID(id))
	if stored {
		must(t, err)
		return
	}
	wantErr(t, err, ports.ErrNotFound)
}

func uowRollback(t *testing.T, e Env) {
	err := e.UoW.Do(bg(), func(ctx contextT) error {
		saveAndAppend(ctx, t, e, "app-rb", "rb")
		return errBoom
	})
	wantErr(t, err, errBoom)
	wantStored(t, e, "app-rb", false)
	if n := e.OutboxCount(t); n != 0 {
		t.Fatalf("outbox holds %d events after a rollback", n)
	}
}

func uowCommit(t *testing.T, e Env) {
	must(t, e.UoW.Do(bg(), func(ctx contextT) error {
		saveAndAppend(ctx, t, e, "app-ok", "ok")
		return nil
	}))
	wantStored(t, e, "app-ok", true)
	if n := e.OutboxCount(t); n != 1 {
		t.Fatalf("outbox holds %d events, want 1", n)
	}
}

func uowNested(t *testing.T, e Env) {
	err := e.UoW.Do(bg(), func(ctx contextT) error {
		must(t, e.UoW.Do(ctx, func(ctx contextT) error {
			saveAndAppend(ctx, t, e, "app-nest", "nest")
			return nil
		}))
		return errBoom
	})
	wantErr(t, err, errBoom)
	wantStored(t, e, "app-nest", false)
}

func uowNestedFailure(t *testing.T, e Env) {
	must(t, e.UoW.Do(bg(), func(ctx contextT) error {
		saveAndAppend(ctx, t, e, "app-keep", "keep")
		inner := e.UoW.Do(ctx, func(ctx contextT) error {
			saveAndAppend(ctx, t, e, "app-undone", "undone")
			return errBoom
		})
		wantErr(t, inner, errBoom)
		return nil
	}))
	wantStored(t, e, "app-keep", true)
	wantStored(t, e, "app-undone", false)
}
