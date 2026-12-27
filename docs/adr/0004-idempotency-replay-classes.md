# 4. What an Idempotency-Key stores

Date: 2026-12-27

## Status

Accepted

## Context

Every POST takes an `Idempotency-Key`. Storing every answer would pin a refusal
that depends on state for 24 hours.

## Decision

The key row, the application change and the outbox rows commit in one
transaction. Each problem type has one replay class:

| class | what happens | answers |
|---|---|---|
| final | stored and replayed | 2xx, malformed-request, validation-failed |
| retryable | rolled back, key released | not-found, partner-id-taken, illegal-transition, concurrent-update |
| server error | rolled back, key released | 5xx |

No use case here commits state and then refuses.

## Consequences

A retry after a retryable refusal runs the command again and may succeed. When
in doubt a new problem type is retryable.
