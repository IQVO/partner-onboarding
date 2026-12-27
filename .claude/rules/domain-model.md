# Domain model

Ubiquitous language: **application** (a company's request to become a partner),
**applicant**, **partner manager**, **lane** (`SELLER`, `VENDOR`), **decision**
(approval or rejection). One aggregate: `PartnerApplication` in
`internal/domain/partnerapplication`; shared errors and the `Event` interface in
`internal/domain/shared`. Rules and states: ADR 0002.

- The domain takes `now` from the caller and imports only the standard library.
- A command already in effect returns no events and no error; a command the
  state does not allow is `shared.ErrIllegalTransition`; a bad value is
  `shared.ErrValidation`.
- Error texts name the field and the rule, never the value: contact data must
  not reach a log.
- Events carry no contact data.
