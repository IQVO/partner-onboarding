package usecases_test

import (
	"slices"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/application/usecases"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

func ids(t *testing.T, f *fixture, filter repository.ListFilter) ([]string, *repository.Position) {
	t.Helper()
	page, err := usecases.ListApplications{Deps: f.deps}.Execute(bg, filter)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(page.Items))
	for i, s := range page.Items {
		out[i] = s.ApplicationID
	}
	return out, page.Next
}

func threeApplications(t *testing.T) *fixture {
	t.Helper()
	f := newFixture()
	for _, p := range []string{"c", "a", "b"} {
		f.submit(t, p)
		f.clock.Advance(time.Minute)
	}
	if _, err := review(f, "app-2"); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestListPagesOldestFirst(t *testing.T) {
	f := threeApplications(t)
	got, next := ids(t, f, repository.ListFilter{Limit: 2})
	if !slices.Equal(got, []string{"app-1", "app-2"}) || next == nil || next.ID != "app-2" {
		t.Fatalf("page 1 = %v, next %+v", got, next)
	}
	got, next = ids(t, f, repository.ListFilter{Limit: 2, After: next})
	if !slices.Equal(got, []string{"app-3"}) || next != nil {
		t.Fatalf("page 2 = %v, next %+v", got, next)
	}
	got, next = ids(t, f, repository.ListFilter{Limit: 3})
	if len(got) != 3 || next != nil {
		t.Fatalf("an exactly full page has no next: %v %+v", got, next)
	}
}

func TestListFiltersByStatus(t *testing.T) {
	f := threeApplications(t)
	got, _ := ids(t, f, repository.ListFilter{Limit: 10, Status: partnerapplication.StatusSubmitted})
	if !slices.Equal(got, []string{"app-1", "app-3"}) {
		t.Fatalf("submitted = %v", got)
	}
	got, _ = ids(t, f, repository.ListFilter{Limit: 10, Status: partnerapplication.StatusApproved})
	if len(got) != 0 {
		t.Fatalf("approved = %v", got)
	}
}
