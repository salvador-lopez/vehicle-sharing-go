# Testing strategy

The rules (TDD workflow, coverage targets, what to test per package) are defined in
[`AGENTS.md`](../../AGENTS.md), which is the source of truth. This page summarises them
and shows where each kind of test lives. To run them, see
[howto/testing.md](../howto/testing.md).

## Workflow

Every change follows **Red → Green → Refactor**, one test case per cycle, with a review
stop after each step. When a behaviour already exists (for example, an error that is
already propagated), a **mutation check** replaces the Red step: break the code, see the
new test fail, restore it.

Tests go through the exported API, and every exported function is tested with all its
cases, even when the behaviour lives in private code shared with other functions of the
same package. Behaviour from another package is tested there; the caller only tests that
it propagates the error, with one case. Cases
already covered by that shared code are added as regression cases after the function's
own cycles, each with its mutation check.

## Mutation testing

Two checks complement each other
([ADR 0018](../adr/0018-mutation-testing-manual-per-case-gremlins-sweep.md)):

- **Per case, by hand:** every regression case is proved by breaking the code it
  protects and seeing that case fail. Each step (the edit, the `git diff`, the single
  `go test -run`, the restore) is shown in the review; no scripts.
- **Per package, with [Gremlins](https://github.com/go-gremlins/gremlins):**
  `make mutation-test` mutates the packages a cycle changed, or every module at the end
  of a phase, and reports mutants no test catches. Each one gets a test or a documented
  reason. Gremlins can't say which test caught a mutant, so it never replaces the
  per-case check.

How to run both: [howto/mutation-testing.md](../howto/mutation-testing.md).

## Kinds of tests

| Kind | Build tag | Where | Dependencies |
|------|-----------|-------|--------------|
| Unit | `unit` | Next to the code (`*_test.go`) | Mocked with `gomock` (mocks are generated, never committed) |
| Integration | `integration` | `app/{context}/test/integration/{bc}/...` and `pkg/{name}/test/integration/...` | Real MySQL, Redis, TLS handshakes |
| System *(planned)* | — | `app/{context}/test/system/{bc}` and `app/{context}/test/system` | Built binaries, alone and together |

Integration test paths mirror the tested package. For example,
`app/inventory/test/integration/vehicle/rest-api/bootstrap` tests
`app/inventory/cmd/vehicle/rest-api/bootstrap` (see
[ADR 0002](../adr/0002-test-layout-per-bounded-context.md)).

## What is tested how

| Package kind | Tests | Coverage |
|--------------|-------|----------|
| `pkg/...` | Unit (mandatory), integration (optional, for persistence/TLS) | 100% |
| `command/` | Unit, with the real domain (never mocked) | 100% |
| `projection/` | Unit | 100% |
| `domain/` | Indirectly, through `command/` and `projection/` | — |
| `database/` | Integration; `database/in-memory` with unit tests | 100% of the integration scope |
| `handler/` | Unit, mocking the use cases; responses validated against JSON Schemas | — |
| `cmd/` (cobra glue) | Verified manually; logic is moved to tested libraries | — |

REST response contracts are hand-written JSON Schemas in
`app/inventory/internal/vehicle/handler/handlertest/schema`. Handler tests validate real
response bodies against them with `handlertest.RequireMatchesSchema`, which builds on the
generic `pkg/testing/jsonschematest`. goa responses go
through the generated HTTP server, so goa's own encoding and validation are covered too (see
[ADR 0014](../adr/0014-json-schema-rest-contracts.md)).

Coverage must be 100% except for unreachable `return err` branches (errors are always
propagated, even when they can't happen today) and plain config pass-through.

Concurrency in tests uses `testing/synctest` and `sync.WaitGroup` rather than
`time.After` timeouts, so deadlocks fail immediately.
