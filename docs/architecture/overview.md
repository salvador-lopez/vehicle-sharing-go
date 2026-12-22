# Architecture overview

`vehicle-sharing-go` is a vehicle sharing system built as a Go **monorepo with several
applications**. It is also a lab: the same use cases are implemented with three HTTP
server libraries, and the system is progressively secured following the
[security learning plan](../security/plan.md).

## Repository layout

```
.
├── app/                     # one Go module per context
│   └── inventory/           # module vehicle-sharing-go/app/inventory
│       ├── cmd/             # executables (cobra), grouped by bounded context
│       │   ├── devcerts/    #   dev TLS certificates generator
│       │   └── vehicle/     #   vehicle bounded context binaries
│       │       ├── rest-api/
│       │       ├── message-relay/
│       │       └── domain-event-consumer/
│       ├── internal/vehicle/ # vehicle bounded context code (see "Layers")
│       ├── test/            # integration (and future system) tests
│       └── docker/          # container init files (MySQL)
├── pkg/                     # module vehicle-sharing-go/pkg: shared, reusable libraries
├── docs/                    # this documentation
├── .run/                    # GoLand run configurations
├── docker-compose.yml       # local infrastructure
└── AGENTS.md                # development rules (TDD, testing strategy, CLI conventions)
```

- **Context** (`app/{context}`): a separate Go module. Today there is one, `inventory`.
- **Bounded context** (`{bc}`): a slice inside a context, used both in
  `cmd/{bc}` and `internal/{bc}`. Today there is one, `vehicle`.
- **`pkg/`** holds libraries that don't depend on any context (domain base types, gorm
  helpers, outbox, binlog source, HTTP and security building blocks). It never holds
  `main` packages.

## Layers of a bounded context

`app/inventory/internal/vehicle` follows a CQRS split:

| Package | Role |
|---------|------|
| `domain/` | Aggregates (`Car`), value objects (`VIN`), domain events (`CarCreated`) |
| `command/` | Write side: use cases that orchestrate the domain (`CreateCarHandler`) |
| `projection/` | Read side: builds read models from events (`CarProjector`) |
| `database/` | Persistence: `gorm` repositories (write model, projections) and `in-memory` |
| `handler/` | HTTP handlers per library: `net-http`, `gin`, `goa`, plus swag annotations |

Shared base types live in `pkg/domain` (aggregate root, entity, events, publisher).

## Runtime components

```
 Client ──HTTP(S)──▶ rest-api ──▶ MySQL (cars + outbox)
                                     │ binlog
                                     ▼
                     Redis ◀── message-relay ──▶ Kafka (inventory-vehicles-car)
                  (position)                          │
                                                      ▼
                                         domain-event-consumer ──▶ MySQL (car projections)
```

| Binary | Command | What it does | Details |
|--------|---------|--------------|---------|
| rest-api | `inventory-vehicles-rest-api {net-http\|gin\|goa}` | Creates cars (command side) and reads car projections | [rest-api.md](rest-api.md) |
| message-relay | `inventory-message-relay run` | Tails the MySQL binlog for outbox inserts and produces them to Kafka | [event-pipeline.md](event-pipeline.md) |
| domain-event-consumer | `inventory-domain-event-consumer start` | Consumes car events and writes the car projection | [event-pipeline.md](event-pipeline.md) |
| devcerts | `inventory-devcerts` | Writes development TLS certificates | [howto](../howto/https-dev-certificates.md) |

Local infrastructure (`docker-compose.yml`): MySQL 8.2 (`localhost:3308`), Redis 7.0
(`6379`), Kafka 7.4.3 with ZooKeeper (`localhost:19092`), and a one-shot `kafka-setup`
container that creates the `inventory-vehicles-car` topic.

## Further reading

- [REST API](rest-api.md)
- [Event pipeline](event-pipeline.md)
- [Testing strategy](testing.md)
- [Architecture Decision Records](../adr/README.md)
