# Partner Onboarding

`partner-onboarding` is the **Partner Onboarding** bounded context of the retail
network (partner tier, Supporting subdomain). It owns one aggregate,
`PartnerApplication`: a company applies to work with the network as a seller, a
vendor or both, and a network partner manager reviews and decides. It does not
create accounts: `seller-inbound` and `vendor-connectivity` consume the approval
and create their own. It calls no sibling service.

## Disclaimer

This project is a domain-driven design study. It is not associated with, endorsed by or affiliated with any company, and it uses no company's code, data, logos or trademarks. All names, figures and examples are illustrative or synthetic.

## Architecture

Hexagonal: `internal/domain` (pure Go) <- `internal/application` <- adapters <-
`cmd/`, enforced by `internal/architecture` (`make arch-test`).

## API

REST contract: `apis/openapi.yaml` (gateway prefix `/api/partner-onboarding`).
Events: `apis/asyncapi.yaml`, topic `retailnetwork.partner-onboarding.events`,
published through a transactional outbox (ADR 0003). Every POST takes an
`Idempotency-Key` (ADR 0004). There is no authentication.

## Run

`cmd/api` needs real Postgres and Kafka; there is no in-memory mode.

```bash
DATABASE_URL='postgres://user:pass@localhost:5432/partner_onboarding?sslmode=disable' \
KAFKA_BROKERS=localhost:9092 go run ./cmd/api
curl -s localhost:8080/readyz
```

The other variables are listed at the top of `cmd/api/main.go`.

## Deploy

Helm chart: `charts/partner-onboarding` (`make` is not needed to render it:
`bash charts/partner-onboarding/tests/render_test.sh`). Operating notes:
`docs/operations/runbook.md`. Nothing is released or deployed yet.

## Local development

```bash
make check        # fmt, vet, build, lint, tests
make coverage     # >= 90% over internal/domain and internal/application
make mutation     # gremlins on each domain package
make integration  # real Postgres and Kafka through testcontainers (needs Docker)
```

## Architecture Decision Records

`docs/adr/`.

## License

See `LICENSE`.
