# 0001. Partner Onboarding is its own bounded context

## Status

Accepted (2026-12-27).

## Context

A company could not register itself with the retail network, and nothing was
reviewed before an account existed: a manager called `onboardSeller` or
`onboardVendor` directly. Those two operations stay as they are. What was
missing is the step before them: an application, a review and a decision.

## Decision

A new context, `partner-onboarding` (retail network, partner tier, Supporting
subdomain), owns one aggregate, `PartnerApplication`.

- It calls no sibling service. It publishes what it decided on
  `retailnetwork.partner-onboarding.events` (CloudEvents 1.0); `seller-inbound`
  and `vendor-connectivity` consume `PartnerApplicationApproved` and create their
  own accounts. An account that already exists is left unchanged by them.
- No authentication (the fleet-wide decision). "Applicant" and "partner manager"
  name who is meant to call an operation; nothing enforces it.
- Contact data is fictional study data. It is stored and returned by the single
  application read, and it never appears in an event, a log line or a list row.

## Deferred

Out of scope for this context now, each to be its own decision when needed:

- an MCP server and an A2A agent;
- a console web remote;
- an analytics read side (no analytics topic, no projector, no reports).

## Consequences

An approval is a fact other contexts act on later: the account appears
asynchronously, and this context does not learn whether it was created.
