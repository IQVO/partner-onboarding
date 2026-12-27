# Mutation testing

Fleet rule: `.claude/rules/fleet/property-and-fuzz-testing.md`, section 4. Tool: gremlins v0.6.0 with `.gremlins.yaml`
(workers 1, timeout-coefficient 30, thresholds efficacy 99 and mutant-coverage 99, plain numbers, so the gate is live).

## Gates

| Where | What | When |
|---|---|---|
| `mutation-fast` job (`.github/workflows/ci.yml`) | `gremlins unleash` on every package matched by `./internal/domain/*/`, one at a time | every PR, blocking |
| `make mutation` | the same loop | locally |
| `mutation` job (`.github/workflows/scheduled.yml`) / `make mutation-full` | `gremlins unleash ./internal/domain` | weekly |

## Measurements (2026-12-27)

| Package | Killed | Lived | Not covered |
|---|---|---|---|
| `internal/domain/partnerapplication` | 56 | 0 | 0 |
| `internal/domain/shared` | 7 | 0 | 0 |
