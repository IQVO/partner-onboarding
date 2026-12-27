package http

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/claudioed/partner-onboarding/internal/adapters/inbound/http/page"
	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// problemBase is the namespace of this service's RFC 9457 `type` URIs.
const problemBase = "/problems/"

// errMalformedRequest marks a body or parameter the adapter itself rejects
// (bad JSON, unknown field, wrong type).
var errMalformedRequest = errors.New("request is not valid for this operation")

// errUnknownQueryParameter marks a query parameter a collection GET does not
// declare (REST guideline 4.2): a consumer still sending a retired paging
// parameter fails loudly instead of reading page one forever.
var errUnknownQueryParameter = errors.New("unknown query parameter")

func errUnknownQueryParameterNamed(name string) error {
	return fmt.Errorf("%w: %s", errUnknownQueryParameter, name)
}

// problem is the fixed (status, slug, title) of one error category; the detail
// comes from the error at write time.
type problem struct {
	status int
	slug   string
	title  string
}

var internalProblem = problem{http.StatusInternalServerError, "internal-error", "Internal server error"}

// Problems the adapter writes itself, before any use case runs.
var (
	idempotencyKeyRequired = problem{http.StatusBadRequest, "idempotency-key-required", "Idempotency-Key header is required"}
	idempotencyKeyInvalid  = problem{http.StatusBadRequest, "idempotency-key-invalid", "Idempotency-Key header is invalid"}
	idempotencyKeyReused   = problem{http.StatusConflict, "idempotency-key-reused", "Idempotency-Key was already used with a different request"}
)

func unprocessable(slug, title string) problem {
	return problem{http.StatusUnprocessableEntity, slug, title}
}

func conflict(slug, title string) problem {
	return problem{http.StatusConflict, slug, title}
}

// replayClass is what the Idempotency-Key middleware does with the answer of a
// problem type (ADR 0004): FINAL and OUTCOME answers are stored and replayed, a
// RETRYABLE one is not stored and its key is released. A 2xx is stored and a 5xx
// never is, whatever the class. The empty class is "unclassified" and is
// released like RETRYABLE (the fail-safe direction).
type replayClass string

const (
	// replayFinal: the answer is a function of the request (or of state that
	// only ever moves one way) alone; stored and replayed.
	replayFinal replayClass = "FINAL"
	// replayOutcome: the command committed state and then refused; the writes
	// commit with the stored answer. No problem type of this service is one
	// (every keyed use case refuses without committing: its unit of work is a
	// savepoint of the request's transaction, rolled back on the refusal).
	replayOutcome replayClass = "OUTCOME"
	// replayRetryable: nothing committed and the answer depends on state that
	// can change; not stored, the key is released, a retry executes again.
	replayRetryable replayClass = "RETRYABLE"
)

// stored reports whether an error answer of this class is remembered under its key.
func (c replayClass) stored() bool { return c == replayFinal || c == replayOutcome }

// catalogueEntry is one typed error, its problem and the replay class of that
// problem.
type catalogueEntry struct {
	err    error
	p      problem
	replay replayClass
}

// problemCatalogue maps every typed error to its problem and its replay class,
// in match order. The slugs are the ones of apis/openapi.yaml; ADR 0004 holds
// the reason of every class. When unsure the class is RETRYABLE: a refusal that
// rolled everything back costs one more execution, a wrongly stored one pins a
// stale answer for 24 hours.
var problemCatalogue = []catalogueEntry{
	// The body or a parameter is not valid for the operation: a function of the request.
	{errMalformedRequest, problem{http.StatusBadRequest, "malformed-request", "Malformed request"}, replayFinal},
	// GET only; classified for completeness.
	{errUnknownQueryParameter, problem{http.StatusBadRequest, "unknown-query-parameter", "Unknown query parameter"}, replayFinal},
	{page.ErrInvalidLimit, problem{http.StatusBadRequest, "invalid-limit", "limit must be an integer between 1 and 500"}, replayFinal},
	{page.ErrInvalidCursor, problem{http.StatusBadRequest, "invalid-cursor", "cursor is not a valid page token"}, replayFinal},
	// Ids are issued by the server, but the application may be created a moment later.
	{ports.ErrNotFound, problem{http.StatusNotFound, "not-found", "Not found"}, replayRetryable},
	// The holder of the partnerId can be rejected or withdrawn.
	{partnerapplication.ErrPartnerIDTaken, conflict("partner-id-taken", "Another application holds this partnerId"), replayRetryable},
	// The optimistic-lock guard after the use case's own attempts.
	{ports.ErrConcurrentUpdate, conflict("concurrent-update", "The resource was modified by another request; retry"), replayRetryable},
	// The state the command needs is moved by other requests (a review).
	{shared.ErrIllegalTransition, conflict("illegal-transition", "The application does not allow this change in its current state"), replayRetryable},
	// Every rule checks the values of the request alone.
	{shared.ErrValidation, unprocessable("validation-failed", "Validation failed"), replayFinal},
}

// entryFor returns the first catalogue entry err matches; an unmatched error is
// the internal-error problem with no class.
func entryFor(err error) catalogueEntry {
	for _, entry := range problemCatalogue {
		if errors.Is(err, entry.err) {
			return entry
		}
	}
	return catalogueEntry{p: internalProblem}
}
