package partnerapplication

import "github.com/claudioed/partner-onboarding/internal/domain/shared"

// entity is the CloudEvents aggregate segment of every event of this package.
const entity = "partnerapplication"

// Submitted is PartnerApplicationSubmitted. It carries no contact data.
type Submitted struct {
	shared.Header
	ApplicationID ID
	PartnerID     PartnerID
	Lanes         []Lane
}

// EventName implements shared.Event.
func (Submitted) EventName() string { return "PartnerApplicationSubmitted" }

// Entity implements shared.Event.
func (Submitted) Entity() string { return entity }

// SubjectID implements shared.Event.
func (e Submitted) SubjectID() string { return string(e.ApplicationID) }

// ReviewStarted is PartnerApplicationReviewStarted.
type ReviewStarted struct {
	shared.Header
	ApplicationID ID
	PartnerID     PartnerID
}

// EventName implements shared.Event.
func (ReviewStarted) EventName() string { return "PartnerApplicationReviewStarted" }

// Entity implements shared.Event.
func (ReviewStarted) Entity() string { return entity }

// SubjectID implements shared.Event.
func (e ReviewStarted) SubjectID() string { return string(e.ApplicationID) }

// Approved is PartnerApplicationApproved, the fact the account contexts consume.
type Approved struct {
	shared.Header
	ApplicationID ID
	PartnerID     PartnerID
	LegalName     string
	Lanes         []Lane
	// AckWindowMinutes is 0 without the VENDOR lane.
	AckWindowMinutes int
}

// EventName implements shared.Event.
func (Approved) EventName() string { return "PartnerApplicationApproved" }

// Entity implements shared.Event.
func (Approved) Entity() string { return entity }

// SubjectID implements shared.Event.
func (e Approved) SubjectID() string { return string(e.ApplicationID) }

// Rejected is PartnerApplicationRejected.
type Rejected struct {
	shared.Header
	ApplicationID ID
	PartnerID     PartnerID
	Reason        string
}

// EventName implements shared.Event.
func (Rejected) EventName() string { return "PartnerApplicationRejected" }

// Entity implements shared.Event.
func (Rejected) Entity() string { return entity }

// SubjectID implements shared.Event.
func (e Rejected) SubjectID() string { return string(e.ApplicationID) }

// Withdrawn is PartnerApplicationWithdrawn.
type Withdrawn struct {
	shared.Header
	ApplicationID ID
	PartnerID     PartnerID
}

// EventName implements shared.Event.
func (Withdrawn) EventName() string { return "PartnerApplicationWithdrawn" }

// Entity implements shared.Event.
func (Withdrawn) Entity() string { return entity }

// SubjectID implements shared.Event.
func (e Withdrawn) SubjectID() string { return string(e.ApplicationID) }
