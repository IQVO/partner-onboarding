package usecases

import (
	"context"

	"github.com/claudioed/partner-onboarding/internal/application/views"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// SubmitApplication is the command behind POST /applications.
type SubmitApplication struct{ Deps }

// Execute creates a SUBMITTED application with a server-issued id.
func (u SubmitApplication) Execute(ctx context.Context, in partnerapplication.Submission) (views.Application, error) {
	id := u.IDs.NewApplicationID()
	return u.transact(ctx, func(ctx context.Context) (change, error) {
		a, events, err := partnerapplication.Submit(id, in, u.Clock.Now())
		if err != nil {
			return change{}, err
		}
		return u.store(ctx, a, events)
	})
}

// StartApplicationReview is the command behind
// POST /applications/{applicationId}/reviews.
type StartApplicationReview struct{ Deps }

// Execute moves the application to UNDER_REVIEW.
func (u StartApplicationReview) Execute(ctx context.Context, id string) (views.Application, error) {
	return u.apply(ctx, id, func(a *partnerapplication.Application) ([]shared.Event, error) {
		return a.StartReview(u.Clock.Now())
	})
}

// ApproveApplication is the command behind
// POST /applications/{applicationId}/approvals.
type ApproveApplication struct{ Deps }

// Execute approves the application.
func (u ApproveApplication) Execute(ctx context.Context, id string) (views.Application, error) {
	return u.apply(ctx, id, func(a *partnerapplication.Application) ([]shared.Event, error) {
		return a.Approve(u.Clock.Now())
	})
}

// RejectApplication is the command behind
// POST /applications/{applicationId}/rejections.
type RejectApplication struct{ Deps }

// Execute rejects the application for reason.
func (u RejectApplication) Execute(ctx context.Context, id, reason string) (views.Application, error) {
	return u.apply(ctx, id, func(a *partnerapplication.Application) ([]shared.Event, error) {
		return a.Reject(reason, u.Clock.Now())
	})
}

// WithdrawApplication is the command behind
// POST /applications/{applicationId}/withdrawals.
type WithdrawApplication struct{ Deps }

// Execute withdraws the application.
func (u WithdrawApplication) Execute(ctx context.Context, id string) (views.Application, error) {
	return u.apply(ctx, id, func(a *partnerapplication.Application) ([]shared.Event, error) {
		return a.Withdraw(u.Clock.Now())
	})
}
