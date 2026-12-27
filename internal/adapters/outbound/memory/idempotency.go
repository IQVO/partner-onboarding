package memory

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/idempotency"
)

// IdempotencyStore is the in-memory ports.IdempotencyStore. Records older than
// idempotency.TTL are treated as absent.
type IdempotencyStore struct{ s *Store }

// PurgeExpired implements ports.IdempotencyStore (retention): it deletes at
// most limit answers that are no longer replayed (age beyond
// idempotency.TTL), oldest first, and returns how many. Do holds the same
// mutex while it runs fn, so a purge waits for a request in flight and then
// finds its answer live.
func (i *IdempotencyStore) PurgeExpired(_ context.Context, limit int) (int, error) {
	i.s.mu.Lock()
	defer i.s.mu.Unlock()
	expired := make([]string, 0, len(i.s.idempotency))
	for key, rec := range i.s.idempotency {
		if i.s.now().Sub(rec.CreatedAt) > idempotency.TTL {
			expired = append(expired, key)
		}
	}
	slices.SortFunc(expired, func(a, b string) int {
		return i.s.idempotency[a].CreatedAt.Compare(i.s.idempotency[b].CreatedAt)
	})
	if limit < len(expired) {
		expired = expired[:max(limit, 0)]
	}
	for _, key := range expired {
		delete(i.s.idempotency, key)
	}
	return len(expired), nil
}

// Do implements ports.IdempotencyStore. Like a unit of work it holds the store
// while fn runs, so same-key requests are serialised and a failed or 5xx fn
// leaves no write behind.
func (i *IdempotencyStore) Do(ctx context.Context, key, requestHash string, at time.Time,
	fn func(ctx context.Context) (idempotency.Record, error),
) (idempotency.Record, bool, error) {
	i.s.mu.Lock()
	defer i.s.mu.Unlock()
	if old, ok := i.s.idempotency[key]; ok && i.s.now().Sub(old.CreatedAt) <= idempotency.TTL {
		return old, true, nil
	}
	before := i.s.capture()
	stored := false
	defer func() {
		if !stored {
			i.s.restore(before)
		}
	}()
	rec, err := fn(context.WithValue(ctx, txKey{i.s}, struct{}{}))
	if err != nil {
		return idempotency.Record{}, false, err
	}
	if rec.Release || rec.Status >= http.StatusInternalServerError {
		return rec, false, nil
	}
	rec.RequestHash, rec.CreatedAt = requestHash, at
	i.s.idempotency[key] = rec
	stored = true
	return rec, false, nil
}
