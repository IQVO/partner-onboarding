package partnerapplication

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Limits of the values of an application.
const (
	MaxPartnerID        = 64
	MaxName             = 120
	MaxContactEmail     = 254
	MaxAgreementVersion = 32
	MaxReason           = 200
	MinAckWindowMinutes = 60
	MaxAckWindowMinutes = 1440
)

// check validates every value and invariant of a snapshot. Its errors name the
// field and the rule, never the value.
func check(s Snapshot) error {
	for _, rule := range []func(Snapshot) error{checkIdentity, checkContact, checkLanes, checkLifecycle} {
		if err := rule(s); err != nil {
			return err
		}
	}
	return nil
}

func checkIdentity(s Snapshot) error {
	if s.ID == "" {
		return errors.New("applicationId must not be empty")
	}
	if !validPartnerID(string(s.PartnerID)) {
		return fmt.Errorf("partnerId must be 1 to %d characters from A-Z a-z 0-9 . _ -, starting with a letter or digit", MaxPartnerID)
	}
	if !shared.ValidText(s.LegalName, MaxName) {
		return fmt.Errorf("legalName must be 1 to %d trimmed characters", MaxName)
	}
	if !validCountry(s.CountryCode) {
		return errors.New("countryCode must be two upper-case letters")
	}
	if !shared.ValidText(s.AgreementVersion, MaxAgreementVersion) {
		return fmt.Errorf("agreementVersion must be 1 to %d trimmed characters", MaxAgreementVersion)
	}
	return nil
}

func checkContact(s Snapshot) error {
	if !shared.ValidText(s.ContactName, MaxName) {
		return fmt.Errorf("contactName must be 1 to %d trimmed characters", MaxName)
	}
	if !validEmail(s.ContactEmail) {
		return fmt.Errorf("contactEmail must be at most %d characters with one @ and no spaces", MaxContactEmail)
	}
	return nil
}

func checkLanes(s Snapshot) error {
	if len(s.Lanes) == 0 {
		return errors.New("lanes must hold at least one of SELLER and VENDOR")
	}
	for i, l := range s.Lanes {
		if !l.Valid() || (i > 0 && s.Lanes[i-1] >= l) {
			return errors.New("lanes must be a set of SELLER and VENDOR")
		}
	}
	vendor := slices.Contains(s.Lanes, LaneVendor)
	if !vendor && s.AckWindowMinutes != 0 {
		return errors.New("ackWindowMinutes is only accepted with the VENDOR lane")
	}
	if vendor && (s.AckWindowMinutes < MinAckWindowMinutes || s.AckWindowMinutes > MaxAckWindowMinutes) {
		return fmt.Errorf("ackWindowMinutes must be %d to %d with the VENDOR lane", MinAckWindowMinutes, MaxAckWindowMinutes)
	}
	return nil
}

func checkLifecycle(s Snapshot) error {
	if !s.Status.Valid() {
		return errors.New("status is unknown")
	}
	if s.Version < 1 {
		return errors.New("version must be at least 1")
	}
	if s.SubmittedAt.IsZero() {
		return errors.New("submittedAt must be set")
	}
	return checkDecision(s)
}

func checkDecision(s Snapshot) error {
	decided := s.Status == StatusApproved || s.Status == StatusRejected
	if decided == s.DecidedAt.IsZero() {
		return errors.New("decidedAt is set exactly for an approved or rejected application")
	}
	if s.Status != StatusRejected {
		if s.DecisionReason != "" {
			return errors.New("only a rejected application has a reason")
		}
		return nil
	}
	if !shared.ValidText(s.DecisionReason, MaxReason) {
		return errors.New("a rejected application has a reason")
	}
	return nil
}

func validPartnerID(s string) bool {
	if s == "" || len(s) > MaxPartnerID || strings.IndexByte("._-", s[0]) >= 0 {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return !partnerIDRune(r) })
}

func partnerIDRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-'
}

func validCountry(s string) bool {
	return len(s) == 2 && upper(s[0]) && upper(s[1])
}

func upper(c byte) bool { return c >= 'A' && c <= 'Z' }

// validEmail is deliberately shallow: one @ with something on both sides, no
// white space, at most MaxContactEmail characters.
func validEmail(s string) bool {
	local, domain, found := strings.Cut(s, "@")
	return found && local != "" && domain != "" && !strings.Contains(domain, "@") &&
		shared.ValidText(s, MaxContactEmail) && !strings.ContainsFunc(s, unicode.IsSpace)
}
