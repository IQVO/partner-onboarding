package http_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	inboundhttp "github.com/claudioed/partner-onboarding/internal/adapters/inbound/http"
	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/memory"
	"github.com/claudioed/partner-onboarding/internal/application/usecases"
)

var t0 = time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)

type api struct {
	store   *memory.Store
	clock   *memory.Clock
	handler http.Handler
	keys    int
}

func newServer(deps usecases.Deps) *inboundhttp.Server {
	return &inboundhttp.Server{
		SubmitApplication:      usecases.SubmitApplication{Deps: deps},
		GetApplication:         usecases.GetApplication{Deps: deps},
		ListApplications:       usecases.ListApplications{Deps: deps},
		StartApplicationReview: usecases.StartApplicationReview{Deps: deps},
		ApproveApplication:     usecases.ApproveApplication{Deps: deps},
		RejectApplication:      usecases.RejectApplication{Deps: deps},
		WithdrawApplication:    usecases.WithdrawApplication{Deps: deps},
	}
}

func newAPI() *api {
	clock := memory.NewClock(t0)
	store := memory.NewStore(clock)
	s := newServer(usecases.Deps{
		Applications: store.Applications(), Outbox: store.Outbox(), UoW: store.UnitOfWork(),
		Clock: clock, IDs: &memory.SequentialIDs{},
	})
	s.IdempotencyStore, s.Clock = store.Idempotency(), clock
	return &api{store: store, clock: clock, handler: inboundhttp.NewRouter(s, slog.New(slog.NewTextHandler(io.Discard, nil)), "")}
}

type reply struct {
	status int
	header http.Header
	body   string
}

func (a *api) do(method, path, key, body string) reply {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return reply{status: rec.Code, header: rec.Header(), body: rec.Body.String()}
}

// post sends a POST with a fresh Idempotency-Key.
func (a *api) post(path, body string) reply {
	a.keys++
	return a.do(http.MethodPost, path, "key-"+strconv.Itoa(a.keys), body)
}

func (r reply) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(r.body), &m); err != nil {
		t.Fatalf("not JSON (%d): %q", r.status, r.body)
	}
	return m
}

func wantProblem(t *testing.T, r reply, status int, slug string) {
	t.Helper()
	if r.status != status || r.header.Get("Content-Type") != "application/problem+json" || r.json(t)["type"] != "/problems/"+slug {
		t.Errorf("reply = %d %s %s, want %d %s", r.status, r.header.Get("Content-Type"), r.body, status, slug)
	}
}

func body(partner string) string {
	return `{"partnerId":"` + partner + `","legalName":"Blue Heron Supplies","contactName":"Ada Example",` +
		`"contactEmail":"ada@example.test","countryCode":"NL","lanes":["VENDOR","SELLER"],"ackWindowMinutes":240,"agreementVersion":"2026-01"}`
}

// submit creates an application and returns its id.
func (a *api) submit(t *testing.T, partner string) string {
	t.Helper()
	r := a.post("/applications", body(partner))
	if r.status != http.StatusCreated {
		t.Fatalf("submit %s = %d %s", partner, r.status, r.body)
	}
	return r.json(t)["applicationId"].(string)
}
