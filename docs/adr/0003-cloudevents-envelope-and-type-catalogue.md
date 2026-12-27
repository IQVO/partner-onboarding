# 3. CloudEvents envelope and type catalogue

Date: 2026-12-27

## Status

Accepted

## Context

Other contexts learn what this service emits from this catalogue and from
`apis/asyncapi.yaml`. The fleet envelope is CloudEvents 1.0.

## Decision

Events go to `retailnetwork.partner-onboarding.events` in structured content
mode, through a transactional outbox. `source` is
`/retailnetwork/partner-onboarding`, `subject` and the Kafka key are the
applicationId, and `dataschema` is
`urn:retailnetwork:partner-onboarding:events:<EventName>:v1`. The `id` is
minted once, when the outbox row is written.

| type | data |
|---|---|
| `com.retailnetwork.partner.partner-onboarding.partnerapplication.PartnerApplicationSubmitted` | applicationId, partnerId, lanes, submittedAt |
| `com.retailnetwork.partner.partner-onboarding.partnerapplication.PartnerApplicationReviewStarted` | applicationId, partnerId, startedAt |
| `com.retailnetwork.partner.partner-onboarding.partnerapplication.PartnerApplicationApproved` | applicationId, partnerId, legalName, lanes, ackWindowMinutes, approvedAt |
| `com.retailnetwork.partner.partner-onboarding.partnerapplication.PartnerApplicationRejected` | applicationId, partnerId, reason, rejectedAt |
| `com.retailnetwork.partner.partner-onboarding.partnerapplication.PartnerApplicationWithdrawn` | applicationId, partnerId, withdrawnAt |

`ackWindowMinutes` is present only with the VENDOR lane. No event carries
contact data.

Consumers act on `PartnerApplicationApproved` only: seller-inbound registers a
seller for the SELLER lane and vendor-connectivity a vendor for the VENDOR
lane, both with `partnerId` as the id and `legalName` as the name. The other
four events are history.

## Consequences

Delivery is at least once: a consumer dedupes on `id`. A breaking payload
change is a new `.v2` type.
