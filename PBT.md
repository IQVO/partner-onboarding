# Property-based and fuzz tests

> Fleet rule: `.claude/rules/fleet/property-and-fuzz-testing.md`. Run: `make prop` (rapid, 1000 checks), `make fuzz-smoke` (every `Fuzz*`, 10s each).

## Fuzz targets

| Target | Package | Contract |
|---|---|---|
| `FuzzSubmit` | `internal/domain/partnerapplication` | any submission is accepted only when every rule holds, and nothing panics |
| `FuzzDecodeJSONAcceptsOnlyOneJSONValue` | `internal/adapters/inbound/http` | a request body decodes only when it is exactly one JSON value |
| `FuzzDecodeCursor` | `internal/adapters/inbound/http/page` | any string is rejected as an invalid cursor or round-trips |
| `FuzzLimitAndCursorQuery` | `internal/adapters/inbound/http/page` | any query string never panics the readers; a limit is within 1..500 |

## Properties (pgregory.net/rapid)

| Test | Package | Property |
|---|---|---|
| `TestLifecycleProp` | `internal/domain/partnerapplication` | random commands keep the aggregate equal to its lifecycle model; a refused or repeated command changes nothing and raises no event |
| `TestCursorRoundTripProp` | `internal/adapters/inbound/http/page` | decoding an encoded position returns it |
| `TestPagesConcatenateToTheFullListProp` | `internal/adapters/inbound/http/page` | walking pages returns every row once, in order |
| `TestLimitProp` | `internal/adapters/inbound/http/page` | the limit reader accepts exactly 1..500 |
| `TestDecodeIsIndependentOfMemberOrderProp` | `internal/adapters/kafka/cloudevents` | decoding an envelope does not depend on member order |

## Not covered

- The application layer has example and repository-contract tests only; a model
  test over the use cases and one over the Idempotency-Key guard are the next
  targets.
