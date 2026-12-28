# IDE Run Configurations

Every configuration has a `make` equivalent, so services and test suites can be run from
GoLand or from the terminal with the same working directory, flags and environment.

The `Makefile` is the source of truth (the docs use it); the configurations are an IDE
convenience on top. Which kind a configuration is depends on what GoLand adds:

- **Native Go configurations** (Go Test, Go Application) when GoLand adds something `make`
  can't: the test tree, rerun failed tests, Coverage and Debug for test suites; Debug with
  breakpoints for services. They repeat the flags and environment of their `make` target,
  so change both together.
- **Makefile target configurations** (Makefile plugin, bundled with GoLand) when it adds
  nothing: generators, Docker checks, mutation sweeps. They call the target, so nothing is
  repeated.

## Services (folder `inventory/vehicles`)

All run from `app/inventory`, the same directory the `make` targets use.

| Configuration | `make` target (in `app/inventory` or repo root) |
|---------------|-------------------------------------------------|
| `rest-api-goa`, `rest-api-goa-secure` | `run-rest-api-goa`, `run-rest-api-goa-secure` |
| `rest-api-net-http`, `rest-api-net-http-secure` | `run-rest-api-net-http`, `run-rest-api-net-http-secure` |
| `rest-api-gin`, `rest-api-gin-secure` | `run-rest-api-gin`, `run-rest-api-gin-secure` |
| `message-relay-mysql-binlog` | `run-message-relay` |
| `domain-event-consumer-kafka` | `run-domain-event-consumer` |

The `make` targets also create missing prerequisites; the IDE configurations don't:

- `-secure` configs need `certs/server.crt` and `certs/server.key`: run `make dev-certs`
  (optionally `CERTS_SOURCE=self-signed` or `CERTS_SOURCE=mkcert`).
- The message relay and the consumer need their YAML file: copy it from `*.yaml.dist` or
  run the `make` target once.

## Test configs

| Configuration | `make` target |
|---------------|---------------|
| `unit-test-inventory` (folder `inventory`) | `make -C app/inventory unit-test` |
| `unit-test-pkg` (folder `pkg`) | `make -C pkg unit-test` |
| `unit-test` (Compound) | `make unit-test` |
| `integration-test-inventory` (folder `inventory`) | `make -C app/inventory integration-test` |
| `integration-test-pkg` (folder `pkg`) | `make -C pkg integration-test` |
| `integration-test` (Compound) | `make integration-test` |

`pkg` is a separate Go module, so it can't be covered by one `go test` invocation rooted in
`app/inventory`; hence one config per module plus a Compound. JetBrains Compound configs run
their children in parallel, each in its own tab, and support Run, Debug and Run with
Coverage. `make` runs the modules one after the other.

The `make` targets regenerate mocks (and goa code) first; the IDE configs assume they
already exist (`make mock-gen`).

### Notes

- Coverage requires `-coverpkg=./...` in each child's Go tool arguments,
  otherwise coverage is (incorrectly) measured only against the test's own
  package instead of the production code it exercises, showing as 0%.
- Debugging via the compound config debugs each child process
  independently; set breakpoints in the relevant module's code as usual.
- Integration tests use `-p 1` because packages share the same databases.

Integration tests require the local MySQL (`inventory_test` and `message_relay_test`
DBs) and Redis containers to be up (`docker compose up -d` from the repo root).

## Mutation test configs

| Configuration | `make` target |
|---------------|---------------|
| `mutation-test-inventory` (folder `inventory`) | `make -C app/inventory mutation-test` |
| `mutation-test-pkg` (folder `pkg`) | `make -C pkg mutation-test` |
| `mutation-test` | `make mutation-test` (every module, unit tests) |
| `mutation-test-integration-inventory` (folder `inventory`) | `make -C app/inventory mutation-test MUTATION_TAGS=integration` |
| `mutation-test-integration-pkg` (folder `pkg`) | `make -C pkg mutation-test MUTATION_TAGS=integration` |
| `mutation-test-integration` | `make mutation-test MUTATION_TAGS=integration` (needs the containers) |

They are Makefile target configurations (Makefile plugin, bundled with GoLand): Gremlins
isn't `go test`, so there's no test tree, Debug or Coverage, only the report in the
console. The two global ones run the root `Makefile`, which sweeps the modules one after
the other. They are deliberately not Compounds: a Compound runs its children in parallel,
and two Gremlins runs would compete for the CPU and, for integration, share the test
databases. Sweeps of some packages (`MODULE=... PKG=...`) and the manual per-case check
stay on the command line; see
[docs/howto/mutation-testing.md](../docs/howto/mutation-testing.md).

## Task configs (folder `tasks`)

Makefile target configurations that run the root `Makefile` from the project root.

| Configuration | `make` target | Notes |
|---------------|---------------|-------|
| `mock-gen` | `make mock-gen` | Regenerates the mocks of every module |
| `goa-gen` | `make goa-gen` | Regenerates the goa code of `app/inventory` |
| `swaggo-gen` | `make swaggo-gen` | Regenerates the swaggo OpenAPI docs |
| `dev-certs` | `make dev-certs` | Needed before a `-secure` service config; for another source (`CERTS_SOURCE=self-signed` or `CERTS_SOURCE=mkcert`), add it to the configuration's arguments |
| `docs-check` | `make docs-check` | Needs Docker |
| `sniffer` | `make sniffer` | Builds the eavesdropping demo image; needs Docker |

