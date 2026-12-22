# vehicle-sharing-go

A vehicle sharing system written in Go as a **monorepo with several applications**.
It is also a hands-on lab to:

- compare HTTP server libraries (net/http, Gin, Goa) behind the same use cases;
- practise DDD + CQRS with a transactional outbox relayed to Kafka;
- learn digital certificates, PKI and cryptography by securing every hop
  ([security learning plan](docs/security/plan.md)).

## Current status

| Area | Status |
|------|--------|
| Inventory context, `vehicle` bounded context | Create a car (`POST /cars`), read its projection (`GET /cars/{id}`) |
| REST API | net/http, Gin and Goa; graceful shutdown; HTTPS with TLS 1.3, HSTS and certificate hot reload (`--secure`) |
| Event pipeline | Outbox → MySQL binlog → message relay (Redis state) → Kafka → domain event consumer → projection |
| Security learning plan | Phase 1 (PKI) ✅ · Phase 2 (HTTPS) 🚧 · Phases 3–12 ⏳ |
| Tests | Unit + integration (MySQL, Redis, real TLS handshakes); system tests planned |

## Quick start

```bash
docker compose up -d                 # MySQL, Redis, Kafka
cd app/inventory
make run-rest-api-net-http-secure    # HTTPS on https://localhost:8088 (generates dev certs)
curl --cacert certs/ca.crt https://localhost:8088/api/inventory/vehicles/cars/<id>
```

Tests, from the project root:

```bash
make unit-test
make integration-test
```

## Documentation

Everything else lives in [`docs/`](docs/README.md):

- **Architecture** — [overview](docs/architecture/overview.md),
  [REST API](docs/architecture/rest-api.md),
  [event pipeline](docs/architecture/event-pipeline.md),
  [testing strategy](docs/architecture/testing.md)
- **Decisions** — [Architecture Decision Records](docs/adr/README.md)
- **How-to** — [dev environment](docs/howto/dev-environment.md),
  [run the services](docs/howto/running-services.md),
  [HTTPS with dev certificates](docs/howto/https-dev-certificates.md),
  [tests](docs/howto/testing.md), [OpenAPI docs](docs/howto/api-docs.md),
  [mocks](docs/howto/mocks.md)
- **Security** — [learning plan](docs/security/plan.md) and per-phase notes

Development rules (TDD, testing per package, CLI conventions): [`AGENTS.md`](AGENTS.md).

## License

[LICENSE](LICENSE)
