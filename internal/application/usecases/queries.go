package usecases

import (
	"context"

	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/application/views"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// GetApplication is the query behind GET /applications/{applicationId}.
type GetApplication struct{ Deps }

// Execute returns the application, or ports.ErrNotFound.
func (u GetApplication) Execute(ctx context.Context, id string) (views.Application, error) {
	a, err := u.Applications.Get(ctx, partnerapplication.ID(id))
	if err != nil {
		return views.Application{}, err
	}
	return views.From(a), nil
}

// ListApplications is the query behind GET /applications.
type ListApplications struct{ Deps }

// Execute returns one page, oldest submission first. f.Limit is at least 1.
func (u ListApplications) Execute(ctx context.Context, f repository.ListFilter) (views.Page, error) {
	limit := f.Limit
	f.Limit = limit + 1 // one more tells whether another page exists
	apps, err := u.Applications.List(ctx, f)
	if err != nil {
		return views.Page{}, err
	}
	n := min(len(apps), limit)
	page := views.Page{Items: make([]views.Summary, n)}
	for i, a := range apps[:n] {
		page.Items[i] = views.SummaryFrom(a)
	}
	if len(apps) > limit {
		last := page.Items[n-1]
		page.Next = &repository.Position{SubmittedAt: last.SubmittedAt, ID: partnerapplication.ID(last.ApplicationID)}
	}
	return page, nil
}
