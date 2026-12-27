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
