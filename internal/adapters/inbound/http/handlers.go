package http

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/views"
)

// maxIDLength bounds a path identifier; a longer one cannot name a resource.
const maxIDLength = 128

// pathID returns the applicationId of the path, or false after writing 404 for
// one that can never name a resource.
func pathID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "applicationId")
	if id == "" || len(id) > maxIDLength {
		writeError(w, r, ports.ErrNotFound)
		return "", false
	}
	return id, true
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, statusBody{Status: "ok"})
}

// reply writes the application with status, or the problem of err.
func reply(w http.ResponseWriter, r *http.Request, status int, view views.Application, err error) {
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, status, applicationDTO(view))
}

func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	view, err := s.SubmitApplication.Execute(r.Context(), req.submission())
	reply(w, r, http.StatusCreated, view, err)
}

// onApplication serves a route that names one application.
func onApplication(w http.ResponseWriter, r *http.Request,
	run func(ctx context.Context, id string) (views.Application, error),
) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	view, err := run(r.Context(), id)
	reply(w, r, http.StatusOK, view, err)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	onApplication(w, r, s.GetApplication.Execute)
}

func (s *Server) handleStartReview(w http.ResponseWriter, r *http.Request) {
	onApplication(w, r, s.StartApplicationReview.Execute)
}

func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	onApplication(w, r, s.ApproveApplication.Execute)
}

func (s *Server) handleWithdraw(w http.ResponseWriter, r *http.Request) {
	onApplication(w, r, s.WithdrawApplication.Execute)
}

func (s *Server) handleReject(w http.ResponseWriter, r *http.Request) {
	var req rejectionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	onApplication(w, r, func(ctx context.Context, id string) (views.Application, error) {
		return s.RejectApplication.Execute(ctx, id, req.Reason)
	})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	filter, err := listFilter(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	res, err := s.ListApplications.Execute(r.Context(), filter)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pageOut(res))
}
