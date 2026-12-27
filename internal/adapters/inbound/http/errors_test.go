package http

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Every catalogue entry declares what the idempotency middleware does with it.
func TestEveryProblemTypeDeclaresAReplayClass(t *testing.T) {
	for _, e := range problemCatalogue {
		if e.replay != replayFinal && e.replay != replayOutcome && e.replay != replayRetryable {
			t.Errorf("%s has no replay class", e.p.slug)
		}
		if got := entryFor(e.err); got.p.slug != e.p.slug || got.p.status != e.p.status {
			t.Errorf("%v maps to %s, want %s", e.err, got.p.slug, e.p.slug)
		}
	}
}

// An unmapped error is a 500 whose detail and log never leak its message.
func TestAnUnmappedErrorIsAnOpaque500(t *testing.T) {
	var logs strings.Builder
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	rec := httptest.NewRecorder()
	writeError(rec, httptest.NewRequest(http.MethodGet, "/applications/app-1", http.NoBody), shared.Corrupt("row holds secret-value"))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret-value") || !strings.Contains(rec.Body.String(), "/problems/internal-error") {
		t.Fatalf("reply = %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(logs.String(), "request failed") {
		t.Fatalf("log = %s", logs.String())
	}
	if got := entryFor(errors.New("other")); got.p != internalProblem || got.replay.stored() {
		t.Fatalf("entry = %+v", got)
	}
}
