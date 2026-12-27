package http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/claudioed/partner-onboarding/internal/adapters/inbound/http/page"
	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/application/views"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// statusParam is the one filter of GET /applications.
const statusParam = "status"

// listFilter reads `status`, `limit` and `cursor`; any other parameter is
// errUnknownQueryParameter. The list is ordered by (submittedAt,
// applicationId), so the opaque cursor is that pair.
func listFilter(r *http.Request) (repository.ListFilter, error) {
	var f repository.ListFilter
	if name := page.Unknown(r, statusParam); name != "" {
		return f, errUnknownQueryParameterNamed(name)
	}
	var err error
	if f.Status, err = statusFilter(r); err != nil {
		return f, err
	}
	if f.Limit, err = page.Limit(r); err != nil {
		return f, err
	}
	f.After, err = after(r)
	return f, err
}

func statusFilter(r *http.Request) (partnerapplication.Status, error) {
	values, present := r.URL.Query()[statusParam]
	if !present {
		return "", nil
	}
	if len(values) != 1 || !partnerapplication.Status(values[0]).Valid() {
		return "", fmt.Errorf("%w: status must be one of SUBMITTED, UNDER_REVIEW, APPROVED, REJECTED, WITHDRAWN", errMalformedRequest)
	}
	return partnerapplication.Status(values[0]), nil
}

func after(r *http.Request) (*repository.Position, error) {
	pos, err := page.After(r)
	if err != nil || pos == nil {
		return nil, err
	}
	at, err := time.Parse(time.RFC3339Nano, pos.Sort)
	if err != nil {
		return nil, page.ErrInvalidCursor
	}
	return &repository.Position{SubmittedAt: at.UTC(), ID: partnerapplication.ID(pos.ID)}, nil
}

// pageOut renders one use case page as the {items,nextCursor} envelope.
func pageOut(p views.Page) page.Page[summaryResponse] {
	out := page.Page[summaryResponse]{Items: make([]summaryResponse, len(p.Items))}
	for i, s := range p.Items {
		out.Items[i] = summaryDTO(s)
	}
	if p.Next != nil {
		out.NextCursor = page.Encode(page.Position{Sort: p.Next.SubmittedAt.Format(time.RFC3339Nano), ID: string(p.Next.ID)})
	}
	return out
}
