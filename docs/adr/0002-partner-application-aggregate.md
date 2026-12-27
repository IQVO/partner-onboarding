# 0002. The PartnerApplication aggregate

## Status

Accepted (2026-12-27).

## Fields

| Field | Rule |
|---|---|
| applicationId | issued by the server |
| partnerId | requested account id, `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$` (vendor ids start with a letter or digit) |
| legalName | non-blank, trimmed, at most 120 characters |
| contactName | non-blank, trimmed, at most 120 characters |
| contactEmail | at most 254 characters, exactly one `@` with text on both sides, no spaces |
| countryCode | `^[A-Z]{2}$` |
| lanes | non-empty set of `SELLER`, `VENDOR`; kept in that order |
| ackWindowMinutes | 60 to 1440; required with `VENDOR`, refused without |
| agreementVersion | non-blank, trimmed, at most 32 characters |
| status, decisionReason, submittedAt, decidedAt, version | set by the aggregate |

Every text refuses control characters. "Trimmed" means a value with leading or
trailing white space is refused, not rewritten.

## States

`SUBMITTED` -> `UNDER_REVIEW` -> `APPROVED` or `REJECTED`. `WITHDRAWN` from
`SUBMITTED` or `UNDER_REVIEW`. Approve and reject need `UNDER_REVIEW`; reject
needs a reason of at most 200 characters, checked before the state.

Repeating a command already in effect is a no-op without an event: the first
reason and decision time stay. Every other transition is `illegal-transition`.
`decidedAt` is the instant of an approval or rejection; a withdrawal is not a
decision.

## Invariant across applications

At most one application per `partnerId` is `SUBMITTED`, `UNDER_REVIEW` or
`APPROVED` (a partial unique index; `409 partner-id-taken`). A rejected or
withdrawn application frees the id.

## Known edge

`partnerId` may start with `.`, `_` or `-`. The account contexts require an id
that starts with a letter or a digit, so an approval for such an id is
dead-lettered by them. The rule here follows the published contract; tightening
it is a contract change.

## Events

`PartnerApplicationSubmitted`, `PartnerApplicationReviewStarted`,
`PartnerApplicationApproved`, `PartnerApplicationRejected`,
`PartnerApplicationWithdrawn`. None carries contact data.
