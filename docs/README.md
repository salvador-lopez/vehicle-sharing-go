# Documentation

## Architecture

How the system is built.

- [Overview](architecture/overview.md) — repository layout, contexts, layers, runtime components
- [REST API](architecture/rest-api.md) — three server libraries, composition, endpoints, flags
- [Event pipeline](architecture/event-pipeline.md) — outbox → binlog → message relay → Kafka → consumer
- [Testing strategy](architecture/testing.md) — kinds of tests, where they live, coverage

## Architecture Decision Records

Why it is built this way: [ADR index](adr/README.md).

## How-to guides

- [Set up the development environment](howto/dev-environment.md)
- [Run the services](howto/running-services.md)
- [Serve the REST API over HTTPS with dev certificates](howto/https-dev-certificates.md)
- [Run the tests](howto/testing.md)
- [Run mutation tests](howto/mutation-testing.md)
- [Generate the OpenAPI 3 docs](howto/api-docs.md)
- [Generate mocks](howto/mocks.md)

## Security learning track

- [Learning plan](security/plan.md) — threats per hop, concepts, libraries, phases
- [Phase 1 — PKI primitives](security/phase-1-pki.md)
- [Phase 2 — HTTPS for the REST API](security/phase-2-https.md)

## Contributing

Development rules (TDD, testing per package, CLI conventions, documentation) are in
[`AGENTS.md`](../AGENTS.md). After editing the docs, run `make docs-check` from the
project root (Docker): it renders every Mermaid diagram and checks relative links and
anchors.
