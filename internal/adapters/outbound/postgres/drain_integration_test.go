//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/postgres"
	"github.com/claudioed/partner-onboarding/internal/application/outbox"
	"github.com/claudioed/partner-onboarding/internal/testing/pgtest"
)

var errBroker = errors.New("broker down")

// sender records what it is handed and fails for one event type.
type sender struct {
	sent []string
	fail string
}

func (s *sender) send(_ context.Context, m outbox.Message) error {
	if m.EventType == s.fail {
		return errBroker
	}
	s.sent = append(s.sent, m.EventType)
	return nil
}

func TestDrainStopsAtTheFirstFailureAndResumesInOrder(t *testing.T) {
	pool := pgtest.NewPool(t)
	repo := postgres.NewOutboxRepo(pool, stubEncoder{n: new(int)})
	first := pgtest.InsertOutboxRow(t, pool, "a", "k")
	second := pgtest.InsertOutboxRow(t, pool, "b", "k")
	third := pgtest.InsertOutboxRow(t, pool, "c", "k")

	s := &sender{fail: "b"}
	n, err := repo.Drain(context.Background(), 10, 0, s.send)
	var failure *outbox.SendError
	if n != 1 || !errors.As(err, &failure) || !errors.Is(err, errBroker) || failure.RowID != second || failure.Attempts != 1 {
		t.Fatalf("drain = %d, %v", n, err)
	}
	wantRow(t, pool, first, 1, "", true)
	wantRow(t, pool, second, 1, "broker down", false)
	wantRow(t, pool, third, 0, "", false)

	s.fail = ""
	n, err = repo.Drain(context.Background(), 10, 0, s.send)
	if n != 2 || err != nil || !slices.Equal(s.sent, []string{"a", "b", "c"}) {
		t.Fatalf("second pass = %d %v, sent %v", n, err, s.sent)
	}
}

func TestDrainLeavesARowThatReachedTheAttemptCap(t *testing.T) {
	pool := pgtest.NewPool(t)
	repo := postgres.NewOutboxRepo(pool, stubEncoder{n: new(int)})
	poisoned := pgtest.InsertOutboxRow(t, pool, "poison", "k")
	pgtest.InsertOutboxRow(t, pool, "good", "k")
	s := &sender{fail: "poison"}
	for range 2 {
		if _, err := repo.Drain(context.Background(), 1, 2, s.send); !errors.Is(err, errBroker) {
			t.Fatalf("drain = %v", err)
		}
	}
	n, err := repo.Drain(context.Background(), 1, 2, s.send)
	if n != 1 || err != nil || !slices.Equal(s.sent, []string{"good"}) {
		t.Fatalf("after the cap = %d %v, sent %v", n, err, s.sent)
	}
	wantRow(t, pool, poisoned, 2, "broker down", false)
}

func wantRow(t *testing.T, pool *pgtest.Pool, id int64, attempts int, lastErr string, published bool) {
	t.Helper()
	gotAttempts, gotErr, gotPublished := pgtest.OutboxRowState(t, pool, id)
	if gotAttempts != attempts || gotErr != lastErr || gotPublished != published {
		t.Errorf("row %d = attempts %d, error %q, published %v; want %d %q %v", id, gotAttempts, gotErr, gotPublished, attempts, lastErr, published)
	}
}
