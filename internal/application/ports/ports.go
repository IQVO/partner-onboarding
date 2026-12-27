// Package ports declares the application's OUT ports: interfaces only
// (enforced by internal/architecture). Their non-interface vocabulary is the
// sentinels of errors.go and the data packages repository, outbox and
// idempotency.
//
// Optimistic concurrency: an aggregate is saved under the rule "stored version
// == LoadedVersion()"; a create (LoadedVersion 0) expects that the id is not
// stored. After a successful Save the adapter calls MarkPersisted(). Inside a
// UnitOfWork every repository joins the transaction carried by the ctx the unit
// handed to its function.
package ports

import (
	"context"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/idempotency"
	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// ApplicationRepository persists PartnerApplication aggregates.
type ApplicationRepository interface {
	// Get returns the application, or ErrNotFound.
	Get(ctx context.Context, id partnerapplication.ID) (*partnerapplication.Application, error)
	// Save persists the snapshot under the concurrency rule of the package
	// comment. It returns partnerapplication.ErrPartnerIDTaken when another
	// application already holds the partnerId.
	Save(ctx context.Context, a *partnerapplication.Application) error
	// List returns at most f.Limit applications ordered by (submittedAt,
	// applicationId), filtered by f.Status and starting strictly after f.After.
	List(ctx context.Context, f repository.ListFilter) ([]*partnerapplication.Application, error)
}

// EventOutbox is the write side of the transactional outbox. Called with the
// ctx handed to UnitOfWork.Do it joins the SAME transaction as the aggregate
// Save calls. Appending no events is a no-op.
type EventOutbox interface {
	Append(ctx context.Context, events ...shared.Event) error
}

// UnitOfWork runs fn as ONE atomic unit: every repository and outbox call fn
// makes with the ctx it is handed commits together when fn returns nil, or
// rolls back together when fn returns an error (or panics). Do is re-entrant;
// the error fn returns is returned unchanged.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// IdempotencyStore remembers the first answer per Idempotency-Key for 24 hours
// and serialises the requests that share a key. The key is global: the same key
// on another route is a different fingerprint (a reuse).
type IdempotencyStore interface {
	// Do runs fn at most once for a live key.
	//
	// A live record is returned with replayed true and fn does not run; the
	// caller compares the record's RequestHash with its own. Otherwise Do claims
	// the key and runs fn with a ctx that carries the unit of work: everything fn
	// writes through the repositories, the outbox included, commits atomically
	// with the record fn returns, stamped with at. A released record
	// (Record.Release), a 5xx record, an error or a panic rolls everything back,
	// key row included, so the retry runs fn again. A concurrent Do for the same
	// key waits for the claimant, then replays its answer (or runs fn itself
	// when nothing was stored).
	Do(ctx context.Context, key, requestHash string, at time.Time,
		fn func(ctx context.Context) (idempotency.Record, error)) (rec idempotency.Record, replayed bool, err error)

	// PurgeExpired deletes at most limit rows older than the TTL and returns
	// how many it deleted. It never deletes a live row and never waits for a
	// request that holds a key.
	PurgeExpired(ctx context.Context, limit int) (deleted int, err error)
}

// Clock is the service's notion of "now"; use cases stamp aggregates with it.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints the ids of new aggregates.
type IDGenerator interface {
	NewApplicationID() partnerapplication.ID
}

// ApplicationMetrics counts the business outcome of the commands. A command
// that changed nothing records nothing.
type ApplicationMetrics interface {
	// StatusReached counts an application that moved into status.
	StatusReached(ctx context.Context, status partnerapplication.Status)
}
