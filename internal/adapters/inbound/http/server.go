// Package http is the REST inbound adapter: every route of apis/openapi.yaml on
// a chi router, RFC 9457 problem documents for every error and the liveness and
// readiness endpoints. It has no auth middleware (fleet decision;
// internal/architecture's TestNoAuthMiddlewareReintroduced).
package http

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/claudioed/partner-onboarding/internal/adapters/httpobs"
	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/usecases"
)

// Server holds the use cases the handlers call. Every POST route sits behind
// the Idempotency-Key middleware.
type Server struct {
	SubmitApplication      usecases.SubmitApplication
	GetApplication         usecases.GetApplication
	ListApplications       usecases.ListApplications
	StartApplicationReview usecases.StartApplicationReview
	ApproveApplication     usecases.ApproveApplication
	RejectApplication      usecases.RejectApplication
	WithdrawApplication    usecases.WithdrawApplication

	// IdempotencyStore and Clock back the Idempotency-Key middleware of the
	// POST routes (the key is global, not per route).
	IdempotencyStore ports.IdempotencyStore
	Clock            ports.Clock
	// Readiness backs GET /readyz; nil means always ready (unit tests).
	Readiness *Readiness
}

// DefaultServiceName names the server spans and the HTTP metrics when the
// composition root passes no service name.
const DefaultServiceName = "partner-onboarding"

// NewRouter builds the chi router. A nil logger defaults to slog.Default(); an
// empty serviceName to DefaultServiceName. telemetry.Setup must have run before
// this call.
func NewRouter(s *Server, logger *slog.Logger, serviceName string) http.Handler {
	if serviceName == "" {
		serviceName = DefaultServiceName
	}
	r := chi.NewRouter()
	httpobs.UseObservability(r, r, serviceName, logger)
	// A NUL (U+0000) in the path, the query or a body is a uniform client error,
	// never a Postgres 22021 -> 500; it runs before the Idempotency-Key
	// middleware so a rejected request never records its key.
	r.Use(rejectNUL)

	r.Get("/healthz", handleHealthz)
	r.Get("/readyz", s.handleReadyz)

	r.With(s.idempotent).Post("/applications", s.handleSubmit)
	r.Get("/applications", s.handleList)
	r.Get("/applications/{applicationId}", s.handleGet)
	r.With(s.idempotent).Post("/applications/{applicationId}/reviews", s.handleStartReview)
	r.With(s.idempotent).Post("/applications/{applicationId}/approvals", s.handleApprove)
	r.With(s.idempotent).Post("/applications/{applicationId}/rejections", s.handleReject)
	r.With(s.idempotent).Post("/applications/{applicationId}/withdrawals", s.handleWithdraw)
	return r
}

func (s *Server) idempotent(next http.Handler) http.Handler {
	return RequireIdempotencyKey(s.IdempotencyStore, s.Clock)(next)
}
