package usecases_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/usecases"
	"github.com/claudioed/partner-onboarding/internal/application/views"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

var bg = context.Background()

func TestSubmitStoresTheApplicationAndItsEvent(t *testing.T) {
	f := newFixture()
	v, err := usecases.SubmitApplication{Deps: f.deps}.Execute(bg, submission("heron"))
	if err != nil {
		t.Fatal(err)
	}
	if v.ApplicationID != "app-1" || v.Status != "SUBMITTED" || v.Version != 1 || v.ContactEmail != "ada@example.test" ||
		!v.SubmittedAt.Equal(t0) || v.AckWindowMinutes != 240 || !slices.Equal(v.Lanes, []string{"SELLER", "VENDOR"}) {
		t.Fatalf("view = %+v", v)
	}
	if names := f.eventNames(); !slices.Equal(names, []string{"PartnerApplicationSubmitted"}) {
		t.Fatalf("outbox = %v", names)
	}
	if !slices.Equal(f.metrics.statuses, []partnerapplication.Status{partnerapplication.StatusSubmitted}) {
		t.Fatalf("metrics = %v", f.metrics.statuses)
	}
	got, err := usecases.GetApplication{Deps: f.deps}.Execute(bg, v.ApplicationID)
	if err != nil || got.ContactName != "Ada Example" || got.Status != "SUBMITTED" {
		t.Fatalf("get = %+v, %v", got, err)
	}
}

func TestSubmitRefusals(t *testing.T) {
	f := newFixture()
	f.submit(t, "heron")
	uc := usecases.SubmitApplication{Deps: f.deps}
	if _, err := uc.Execute(bg, submission("heron")); !errors.Is(err, partnerapplication.ErrPartnerIDTaken) {
		t.Fatalf("second submit = %v", err)
	}
	bad := submission("other")
	bad.LegalName = ""
	if _, err := uc.Execute(bg, bad); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("invalid submit = %v", err)
	}
	if n := len(f.eventNames()); n != 1 {
		t.Fatalf("a refused submit left %d events", n)
	}
	if len(f.metrics.statuses) != 1 {
		t.Fatalf("a refused submit was counted: %v", f.metrics.statuses)
	}
}

type act func(f *fixture, id string) (views.Application, error)

func review(f *fixture, id string) (views.Application, error) {
	return usecases.StartApplicationReview{Deps: f.deps}.Execute(bg, id)
}

func approve(f *fixture, id string) (views.Application, error) {
	return usecases.ApproveApplication{Deps: f.deps}.Execute(bg, id)
}

func reject(f *fixture, id string) (views.Application, error) {
	return usecases.RejectApplication{Deps: f.deps}.Execute(bg, id, "not eligible")
}

func withdraw(f *fixture, id string) (views.Application, error) {
	return usecases.WithdrawApplication{Deps: f.deps}.Execute(bg, id)
}

func run(t *testing.T, f *fixture, id string, steps []act) views.Application {
	t.Helper()
	var last views.Application
	for _, step := range steps {
		f.clock.Advance(time.Minute)
		v, err := step(f, id)
		if err != nil {
			t.Fatal(err)
		}
		last = v
	}
	return last
}

func TestLifecycleCommands(t *testing.T) {
	cases := []struct {
		name   string
		steps  []act
		status string
		events []string
	}{
		{"approval", []act{review, approve}, "APPROVED", []string{"PartnerApplicationReviewStarted", "PartnerApplicationApproved"}},
		{"rejection", []act{review, reject}, "REJECTED", []string{"PartnerApplicationReviewStarted", "PartnerApplicationRejected"}},
		{"withdrawal", []act{withdraw}, "WITHDRAWN", []string{"PartnerApplicationWithdrawn"}},
		{"repeats are silent", []act{review, review, approve, approve}, "APPROVED", []string{"PartnerApplicationReviewStarted", "PartnerApplicationApproved"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			last := run(t, f, f.submit(t, "heron"), c.steps)
			if last.Status != c.status || !slices.Equal(f.eventNames()[1:], c.events) {
				t.Fatalf("status %s, events %v", last.Status, f.eventNames())
			}
			if len(f.metrics.statuses) != len(c.events)+1 {
				t.Fatalf("metrics = %v", f.metrics.statuses)
			}
		})
	}
}

func TestCommandRefusals(t *testing.T) {
	f := newFixture()
	id := f.submit(t, "heron")
	for name, c := range map[string]struct {
		run  act
		id   string
		want error
	}{
		"approve before review": {approve, id, shared.ErrIllegalTransition},
		"reject before review":  {reject, id, shared.ErrIllegalTransition},
		"unknown application":   {review, "app-404", ports.ErrNotFound},
	} {
		if _, err := c.run(f, c.id); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
	}
	if _, err := (usecases.RejectApplication{Deps: f.deps}).Execute(bg, id, " "); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("reject without a reason = %v", err)
	}
	if _, err := (usecases.GetApplication{Deps: f.deps}).Execute(bg, "app-404"); !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("get unknown = %v", err)
	}
	if len(f.eventNames()) != 1 {
		t.Errorf("refusals raised events: %v", f.eventNames())
	}
}

func TestARejectedOrWithdrawnApplicationFreesThePartnerID(t *testing.T) {
	f := newFixture()
	run(t, f, f.submit(t, "heron"), []act{withdraw})
	run(t, f, f.submit(t, "heron"), []act{review, reject})
	f.submit(t, "heron")
}
