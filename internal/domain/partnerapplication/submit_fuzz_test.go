package partnerapplication_test

import (
	"errors"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// FuzzSubmit: Submit never panics, returns either a valid application or
// ErrValidation, and whatever it accepts restores from its own snapshot.
func FuzzSubmit(f *testing.F) {
	f.Add("heron", "Blue Heron", "Ada", "ada@example.test", "NL", "SELLER", "VENDOR", 240, true, "1")
	f.Add("", " x", "\x00", "@", "nl", "BUYER", "", -1, false, "")
	f.Fuzz(func(t *testing.T, partner, legal, contact, email, country, lane1, lane2 string, window int, hasWindow bool, agreement string) {
		sub := partnerapplication.Submission{
			PartnerID: partnerapplication.PartnerID(partner), LegalName: legal, ContactName: contact,
			ContactEmail: email, CountryCode: country, AgreementVersion: agreement,
		}
		for _, l := range []string{lane1, lane2} {
			if l != "" {
				sub.Lanes = append(sub.Lanes, partnerapplication.Lane(l))
			}
		}
		if hasWindow {
			sub.AckWindowMinutes = &window
		}
		a, events, err := partnerapplication.Submit(appID, sub, t0)
		if err != nil {
			if !errors.Is(err, shared.ErrValidation) || a != nil || events != nil {
				t.Fatalf("Submit = %v %v %v", a, events, err)
			}
			return
		}
		if _, err := partnerapplication.Restore(a.Snapshot()); err != nil {
			t.Fatalf("accepted but not restorable: %v", err)
		}
	})
}
