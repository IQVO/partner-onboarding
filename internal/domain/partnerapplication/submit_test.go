package partnerapplication_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

func TestSubmitCreatesASubmittedApplication(t *testing.T) {
	a, _, err := partnerapplication.Submit(appID, submission(), t0.Add(1500*time.Nanosecond))
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	want := partnerapplication.Snapshot{
		ID: appID, PartnerID: partnerID, LegalName: "Blue Heron Supplies",
		ContactName: "Ada Example", ContactEmail: "ada@example.test", CountryCode: "NL",
		Lanes:            []partnerapplication.Lane{partnerapplication.LaneSeller, partnerapplication.LaneVendor},
		AckWindowMinutes: 240, AgreementVersion: "2026-01",
		Status: partnerapplication.StatusSubmitted, SubmittedAt: t0.Add(time.Microsecond), Version: 1,
	}
	if got := a.Snapshot(); !reflect.DeepEqual(got, want) || a.LoadedVersion() != 0 {
		t.Fatalf("snapshot = %+v, loaded %d; want %+v", got, a.LoadedVersion(), want)
	}
}

func TestSubmitRaisesOneSubmittedEvent(t *testing.T) {
	_, events, err := partnerapplication.Submit(appID, submission(), t0)
	if err != nil || len(events) != 1 {
		t.Fatalf("events = %v, %v", events, err)
	}
	want := partnerapplication.Submitted{
		Header: shared.Header{Version: 1, At: t0}, ApplicationID: appID, PartnerID: partnerID,
		Lanes: []partnerapplication.Lane{partnerapplication.LaneSeller, partnerapplication.LaneVendor},
	}
	ev, ok := events[0].(partnerapplication.Submitted)
	if !ok || !reflect.DeepEqual(ev, want) {
		t.Fatalf("event = %+v, want %+v", events[0], want)
	}
	if ev.EventName() != "PartnerApplicationSubmitted" || ev.Entity() != "partnerapplication" || ev.SubjectID() != "app-1" {
		t.Fatalf("identity = %s %s %s", ev.EventName(), ev.Entity(), ev.SubjectID())
	}
}

func TestSubmitDoesNotAliasTheCallersLanes(t *testing.T) {
	in := submission()
	a, events, err := partnerapplication.Submit(appID, in, t0)
	if err != nil {
		t.Fatal(err)
	}
	in.Lanes[0] = "OTHER"
	s := a.Snapshot()
	s.Lanes[0] = "OTHER"
	events[0].(partnerapplication.Submitted).Lanes[1] = "OTHER"
	if got := a.Snapshot().Lanes; got[0] != partnerapplication.LaneSeller || got[1] != partnerapplication.LaneVendor {
		t.Fatalf("aggregate lanes were changed from outside: %v", got)
	}
}

func seller(s *partnerapplication.Submission) {
	s.Lanes = []partnerapplication.Lane{partnerapplication.LaneSeller}
	s.AckWindowMinutes = nil
}

func TestSubmitAcceptsBoundaryValues(t *testing.T) {
	cases := map[string]func(*partnerapplication.Submission){
		"seller only":        seller,
		"ack window minimum": func(s *partnerapplication.Submission) { s.AckWindowMinutes = minutes(60) },
		"ack window maximum": func(s *partnerapplication.Submission) { s.AckWindowMinutes = minutes(1440) },
		"partner id 64": func(s *partnerapplication.Submission) {
			s.PartnerID = partnerapplication.PartnerID(strings.Repeat("a", 64))
		},
		"partner id symbols":    func(s *partnerapplication.Submission) { s.PartnerID = "A.z_0-9" },
		"legal name 120":        func(s *partnerapplication.Submission) { s.LegalName = strings.Repeat("é", 120) },
		"contact name 120":      func(s *partnerapplication.Submission) { s.ContactName = strings.Repeat("a", 120) },
		"contact email 254":     func(s *partnerapplication.Submission) { s.ContactEmail = strings.Repeat("a", 249) + "@b.cd" },
		"partner id range ends": func(s *partnerapplication.Submission) { s.PartnerID = "azAZ09" },
		"country range ends":    func(s *partnerapplication.Submission) { s.CountryCode = "AZ" },
		"agreement version 32":  func(s *partnerapplication.Submission) { s.AgreementVersion = strings.Repeat("1", 32) },
	}
	for name, mutate := range cases {
		s := submission()
		mutate(&s)
		if _, _, err := partnerapplication.Submit(appID, s, t0); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func invalidSubmissions() map[string]func(*partnerapplication.Submission) {
	type sub = partnerapplication.Submission
	return map[string]func(*sub){
		"empty partner id":         func(s *sub) { s.PartnerID = "" },
		"partner id 65":            func(s *sub) { s.PartnerID = partnerapplication.PartnerID(strings.Repeat("a", 65)) },
		"partner id leading dot":   func(s *sub) { s.PartnerID = ".a" },
		"partner id leading score": func(s *sub) { s.PartnerID = "_a" },
		"partner id leading dash":  func(s *sub) { s.PartnerID = "-a" },
		"partner id space":         func(s *sub) { s.PartnerID = "a b" },
		"partner id colon":         func(s *sub) { s.PartnerID = "a:b" },
		"partner id non ascii":     func(s *sub) { s.PartnerID = "é" },
		"blank legal name":         func(s *sub) { s.LegalName = "  " },
		"untrimmed legal name":     func(s *sub) { s.LegalName = " Heron" },
		"legal name 121":           func(s *sub) { s.LegalName = strings.Repeat("a", 121) },
		"blank contact name":       func(s *sub) { s.ContactName = "" },
		"contact name 121":         func(s *sub) { s.ContactName = strings.Repeat("a", 121) },
		"email without at":         func(s *sub) { s.ContactEmail = "ada.example.test" },
		"email with two ats":       func(s *sub) { s.ContactEmail = "a@b@c" },
		"email without local part": func(s *sub) { s.ContactEmail = "@example.test" },
		"email without domain":     func(s *sub) { s.ContactEmail = "ada@" },
		"email with a space":       func(s *sub) { s.ContactEmail = "ada lo@example.test" },
		"email 255":                func(s *sub) { s.ContactEmail = strings.Repeat("a", 250) + "@b.cd" },
		"partner id before a":      func(s *sub) { s.PartnerID = "a`" },
		"partner id after z":       func(s *sub) { s.PartnerID = "a{" },
		"partner id before A":      func(s *sub) { s.PartnerID = "a@" },
		"partner id after Z":       func(s *sub) { s.PartnerID = "a[" },
		"partner id before 0":      func(s *sub) { s.PartnerID = "a/" },
		"country before A":         func(s *sub) { s.CountryCode = "@A" },
		"country after Z":          func(s *sub) { s.CountryCode = "A[" },
		"lower case country":       func(s *sub) { s.CountryCode = "nl" },
		"one letter country":       func(s *sub) { s.CountryCode = "N" },
		"three letter country":     func(s *sub) { s.CountryCode = "NLD" },
		"digit country":            func(s *sub) { s.CountryCode = "N1" },
		"digit first country":      func(s *sub) { s.CountryCode = "1N" },
		"no lanes":                 func(s *sub) { s.Lanes, s.AckWindowMinutes = nil, nil },
		"unknown lane":             func(s *sub) { s.Lanes = []partnerapplication.Lane{"BUYER"}; s.AckWindowMinutes = nil },
		"repeated lane":            func(s *sub) { seller(s); s.Lanes = append(s.Lanes, partnerapplication.LaneSeller) },
		"vendor without window":    func(s *sub) { s.AckWindowMinutes = nil },
		"window too short":         func(s *sub) { s.AckWindowMinutes = minutes(59) },
		"window too long":          func(s *sub) { s.AckWindowMinutes = minutes(1441) },
		"seller with a window":     func(s *sub) { seller(s); s.AckWindowMinutes = minutes(240) },
		"seller with a zero window": func(s *sub) {
			seller(s)
			s.AckWindowMinutes = minutes(0)
		},
		"blank agreement version": func(s *sub) { s.AgreementVersion = "" },
		"agreement version 33":    func(s *sub) { s.AgreementVersion = strings.Repeat("1", 33) },
	}
}

func TestSubmitRefusesInvalidValues(t *testing.T) {
	for name, mutate := range invalidSubmissions() {
		s := submission()
		mutate(&s)
		a, events, err := partnerapplication.Submit(appID, s, t0)
		if !errors.Is(err, shared.ErrValidation) || a != nil || events != nil {
			t.Errorf("%s: Submit = %v, %v, %v; want ErrValidation", name, a, events, err)
		}
	}
}

func TestSubmitErrorsNeverCarryContactData(t *testing.T) {
	s := submission()
	s.ContactName = "Secret Person" + strings.Repeat("x", 120)
	_, _, err := partnerapplication.Submit(appID, s, t0)
	if err == nil || strings.Contains(err.Error(), "Secret Person") {
		t.Errorf("error = %v", err)
	}
	s = submission()
	s.ContactEmail = "secret@@example.test"
	_, _, err = partnerapplication.Submit(appID, s, t0)
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("error = %v", err)
	}
}

func TestSubmitRefusesAnEmptyApplicationID(t *testing.T) {
	if _, _, err := partnerapplication.Submit("", submission(), t0); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("err = %v", err)
	}
}
