package repocontract

import (
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

func get(t *testing.T, e Env, id string) *partnerapplication.Application {
	t.Helper()
	a, err := e.Applications.Get(bg(), partnerapplication.ID(id))
	must(t, err)
	return a
}

// roundTrip asserts the stored snapshot equals the live one.
func roundTrip(t *testing.T, e Env, live *partnerapplication.Application) {
	t.Helper()
	got := get(t, e, string(live.Snapshot().ID))
	if !reflect.DeepEqual(got.Snapshot(), live.Snapshot()) || got.LoadedVersion() != live.Snapshot().Version {
		t.Fatalf("stored %+v (loaded %d), want %+v", got.Snapshot(), got.LoadedVersion(), live.Snapshot())
	}
}

func testApplications(t *testing.T, e Env) {
	_, err := e.Applications.Get(bg(), "app-none")
	wantErr(t, err, ports.ErrNotFound)

	a := save(t, e, "app-1", "heron", t0.Add(123456*time.Microsecond))
	if a.LoadedVersion() != 1 {
		t.Fatalf("Save must mark the aggregate persisted, loaded = %d", a.LoadedVersion())
	}
	roundTrip(t, e, a)

	_, err = a.StartReview(at(1))
	must(t, err)
	must(t, e.Applications.Save(bg(), a))
	roundTrip(t, e, a)
	_, err = a.Reject("incomplete papers", at(2))
	must(t, err)
	must(t, e.Applications.Save(bg(), a))
	roundTrip(t, e, a)

	seller, _, err := partnerapplication.Submit("app-2", partnerapplication.Submission{
		PartnerID: "teal", LegalName: "Teal Goods", ContactName: "Bo Example", ContactEmail: "bo@example.test",
		CountryCode: "DE", Lanes: []partnerapplication.Lane{partnerapplication.LaneSeller}, AgreementVersion: "1",
	}, at(3))
	must(t, err)
	must(t, e.Applications.Save(bg(), seller))
	roundTrip(t, e, seller)
}

func testVersions(t *testing.T, e Env) {
	save(t, e, "app-1", "heron", t0)
	duplicate, _ := newApplication(t, "app-1", "other", t0)
	wantErr(t, e.Applications.Save(bg(), duplicate), ports.ErrConcurrentUpdate)

	first, second := get(t, e, "app-1"), get(t, e, "app-1")
	_, err := first.StartReview(at(1))
	must(t, err)
	_, err = second.Withdraw(at(1))
	must(t, err)
	must(t, e.Applications.Save(bg(), first))
	wantErr(t, e.Applications.Save(bg(), second), ports.ErrConcurrentUpdate)
	roundTrip(t, e, first)

	ghost, _ := newApplication(t, "app-ghost", "ghost", t0)
	ghost.MarkPersisted()
	wantErr(t, e.Applications.Save(bg(), ghost), ports.ErrConcurrentUpdate)
}

// testPartnerID: one application per partnerId holds it while SUBMITTED,
// UNDER_REVIEW or APPROVED; a rejected or withdrawn one frees it.
func testPartnerID(t *testing.T, e Env) {
	refused := func(t *testing.T, id, partner string) {
		t.Helper()
		a, _ := newApplication(t, id, partner, t0)
		wantErr(t, e.Applications.Save(bg(), a), partnerapplication.ErrPartnerIDTaken)
	}
	a := save(t, e, "app-1", "heron", t0)
	refused(t, "app-2", "heron")
	save(t, e, "app-3", "Heron", t0) // ids are case sensitive

	_, err := a.StartReview(at(1))
	must(t, err)
	must(t, e.Applications.Save(bg(), a))
	refused(t, "app-4", "heron")
	_, err = a.Approve(at(2))
	must(t, err)
	must(t, e.Applications.Save(bg(), a))
	refused(t, "app-5", "heron")

	b := save(t, e, "app-6", "teal", t0)
	_, err = b.Withdraw(at(3))
	must(t, err)
	must(t, e.Applications.Save(bg(), b))
	c := save(t, e, "app-7", "teal", t0)
	_, err = c.StartReview(at(4))
	must(t, err)
	_, err = c.Reject("no", at(5))
	must(t, err)
	must(t, e.Applications.Save(bg(), c))
	save(t, e, "app-8", "teal", t0)
}

// testConcurrentPartnerID: of concurrent submissions of one partnerId exactly
// one is stored.
func testConcurrentPartnerID(t *testing.T, e Env) {
	const writers = 6
	apps := make([]*partnerapplication.Application, writers)
	for i := range apps {
		apps[i], _ = newApplication(t, "app-race-"+string(rune('a'+i)), "race", t0)
	}
	errs := make([]error, writers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, a := range apps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = e.UoW.Do(bg(), func(ctx contextT) error { return e.Applications.Save(ctx, a) })
		}()
	}
	close(start)
	wg.Wait()
	stored := 0
	for _, err := range errs {
		if err == nil {
			stored++
			continue
		}
		wantErr(t, err, partnerapplication.ErrPartnerIDTaken)
	}
	if stored != 1 {
		t.Fatalf("%d submissions of one partnerId were stored, want 1", stored)
	}
}

func listIDs(t *testing.T, e Env, f repository.ListFilter) []string {
	t.Helper()
	apps, err := e.Applications.List(bg(), f)
	must(t, err)
	out := make([]string, len(apps))
	for i, a := range apps {
		out[i] = string(a.Snapshot().ID)
	}
	return out
}

func wantIDs(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("list = %v, want %v", got, want)
	}
}

// testList: ordered by (submittedAt, applicationId), filtered by status,
// paged by the keyset.
func testList(t *testing.T, e Env) {
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 10}))
	save(t, e, "app-d", "d", at(2))
	save(t, e, "app-c", "c", at(1))
	save(t, e, "app-b", "b", at(1))
	a := save(t, e, "app-a", "a", at(3))
	_, err := a.StartReview(at(4))
	must(t, err)
	must(t, e.Applications.Save(bg(), a))

	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 10}), "app-b", "app-c", "app-d", "app-a")
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 2}), "app-b", "app-c")
	// a tie on submittedAt continues by id
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 10, After: &repository.Position{SubmittedAt: at(1), ID: "app-b"}}), "app-c", "app-d", "app-a")
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 1, After: &repository.Position{SubmittedAt: at(2), ID: "app-d"}}), "app-a")
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 10, After: &repository.Position{SubmittedAt: at(3), ID: "app-a"}}))
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 10, Status: partnerapplication.StatusUnderReview}), "app-a")
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 2, Status: partnerapplication.StatusSubmitted,
		After: &repository.Position{SubmittedAt: at(1), ID: "app-c"}}), "app-d")
	wantIDs(t, listIDs(t, e, repository.ListFilter{Limit: 10, Status: partnerapplication.StatusApproved}))
}
