package http

import (
	"time"

	"github.com/claudioed/partner-onboarding/internal/application/views"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// submitRequest is the body of POST /applications.
type submitRequest struct {
	PartnerID        string   `json:"partnerId"`
	LegalName        string   `json:"legalName"`
	ContactName      string   `json:"contactName"`
	ContactEmail     string   `json:"contactEmail"`
	CountryCode      string   `json:"countryCode"`
	Lanes            []string `json:"lanes"`
	AckWindowMinutes *int     `json:"ackWindowMinutes"`
	AgreementVersion string   `json:"agreementVersion"`
}

func (r submitRequest) submission() partnerapplication.Submission {
	lanes := make([]partnerapplication.Lane, len(r.Lanes))
	for i, l := range r.Lanes {
		lanes[i] = partnerapplication.Lane(l)
	}
	return partnerapplication.Submission{
		PartnerID: partnerapplication.PartnerID(r.PartnerID), LegalName: r.LegalName, ContactName: r.ContactName,
		ContactEmail: r.ContactEmail, CountryCode: r.CountryCode, Lanes: lanes,
		AckWindowMinutes: r.AckWindowMinutes, AgreementVersion: r.AgreementVersion,
	}
}

// rejectionRequest is the body of POST /applications/{id}/rejections.
type rejectionRequest struct {
	Reason string `json:"reason"`
}

// summaryResponse is a list row: it has no contact data.
type summaryResponse struct {
	ApplicationID    string     `json:"applicationId"`
	PartnerID        string     `json:"partnerId"`
	LegalName        string     `json:"legalName"`
	CountryCode      string     `json:"countryCode"`
	Lanes            []string   `json:"lanes"`
	AckWindowMinutes int        `json:"ackWindowMinutes,omitempty"`
	AgreementVersion string     `json:"agreementVersion"`
	Status           string     `json:"status"`
	DecisionReason   string     `json:"decisionReason,omitempty"`
	SubmittedAt      time.Time  `json:"submittedAt"`
	DecidedAt        *time.Time `json:"decidedAt,omitempty"`
	Version          int64      `json:"version"`
}

// applicationResponse is one application, contact data included.
type applicationResponse struct {
	summaryResponse
	ContactName  string `json:"contactName"`
	ContactEmail string `json:"contactEmail"`
}

func summaryDTO(s views.Summary) summaryResponse {
	out := summaryResponse{
		ApplicationID: s.ApplicationID, PartnerID: s.PartnerID, LegalName: s.LegalName, CountryCode: s.CountryCode,
		Lanes: s.Lanes, AckWindowMinutes: s.AckWindowMinutes, AgreementVersion: s.AgreementVersion, Status: s.Status,
		DecisionReason: s.DecisionReason, SubmittedAt: s.SubmittedAt, Version: s.Version,
	}
	if !s.DecidedAt.IsZero() {
		out.DecidedAt = &s.DecidedAt
	}
	return out
}

func applicationDTO(v views.Application) applicationResponse {
	return applicationResponse{summaryResponse: summaryDTO(v.Summary), ContactName: v.ContactName, ContactEmail: v.ContactEmail}
}
