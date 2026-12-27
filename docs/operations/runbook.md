# Runbook

## What runs

One Deployment (`cmd/api`): REST, the outbox relay and the idempotency-key
purge. It needs Postgres and Kafka and runs its own migrations at boot.

## Configuration

The chart is `charts/partner-onboarding`. It refuses to render without
`database.url` or `database.existingSecret`, and `kafka.brokers`. The
environment variables are listed at the top of `cmd/api/main.go`.

Create the topic `retailnetwork.partner-onboarding.events` with the fleet's
topic provisioning before the first release.

## Probes

- `GET /healthz`: liveness.
- `GET /readyz`: 200 only while Postgres and a Kafka broker answer.

## A stuck outbox row

After `OUTBOX_MAX_ATTEMPTS` failures (default 20) the relay skips a row. Fix the
cause, then re-arm it:

```sql
SELECT id, event_type, attempts, last_error FROM outbox_events WHERE published_at IS NULL;
UPDATE outbox_events SET attempts = 0 WHERE id = $1;
```

## Metrics

`partner_onboarding.application.transitions{status}` counts applications that
reached each state. Many `SUBMITTED` with few decisions means reviews are
queuing.

## Contact data

`contact_name` and `contact_email` exist only in `partner_applications` and in
the single-application read. It is fictional study data; do not copy it into
logs, tickets or events.
