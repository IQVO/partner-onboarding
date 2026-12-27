# Draft for CLAUDE.md (not applied: the write was refused at the permission prompt)

Copy the text below the line to `CLAUDE.md` at the repository root and run
`ln -s CLAUDE.md AGENTS.md` once the owner approves it.

---

# CLAUDE.md - partner-onboarding

`partner-onboarding` is the **Partner Onboarding** bounded context of the retail
network (GitHub org `IQVO`, Go module `github.com/claudioed/partner-onboarding`,
partner tier, Supporting subdomain). It owns one aggregate,
`PartnerApplication`: a company applies, a network partner manager reviews and
decides. It calls no sibling service; `seller-inbound` and
`vendor-connectivity` consume the approval.

This project is a domain-driven design study, not associated with any company:
never name a real company, brand or product in code, comments, ADRs, specs,
tests or fixtures.

## Hard rules

1. Hexagonal dependency rule, fitness-tested (`make arch-test`).
2. Contact data (`contactName`, `contactEmail`) is never in an event, a log line
   or a list row.
3. No auth layer (fleet-wide decision).
4. CloudEvents 1.0 is mandatory; events leave only through the transactional
   outbox; the relay's Kafka writer uses `BatchSize: 1`.
5. Real infrastructure only: `cmd/*` never imports the in-memory adapters.
6. An ADR comes first for a new consumed or published contract or any auth.

## Commands

`make check-fast` before saying "done"; `make check-all`; `make integration`
(needs Docker); `make mutation`; `make guide-lint`.

## Where things are written down

`.claude/rules/`, `docs/adr/`, `docs/operations/runbook.md`, `apis/`, `charts/`,
`HARNESS.md`, `INCIDENTS.md`.

## Workflow

GitFlow: `feature/*` -> pull request into `develop`, every check green before
merge, never push `develop` or `main`, never `--no-verify`.

harness-template: v4
