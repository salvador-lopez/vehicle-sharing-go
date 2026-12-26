# Set up the development environment

> 💡 Run the commands in your own terminal when you want them to be permanent (e.g. tools
> installed with `go install`).

## Prerequisites

- **Go** — the version in `pkg/go.mod` and `app/inventory/go.mod` (`go 1.27.5`). With
  `GOTOOLCHAIN=auto` (the default) the right toolchain is downloaded automatically.
- **A C toolchain** — tests run with `-race` and the consumer uses
  `confluent-kafka-go` (librdkafka), both need `CGO_ENABLED=1`.
- **Docker** and **Docker Compose**:
  [Get Docker](https://docs.docker.com/get-started/get-docker/),
  [Install Docker Compose](https://docs.docker.com/compose/install/).
- Code generators, only when you change the API or the interfaces:
  [goa and swag](api-docs.md), [mockgen](mocks.md).

## Start the infrastructure

From the project root:

```bash
docker compose up -d
```

| Service | Address | Notes |
|---------|---------|-------|
| `mysql-inventory` | `localhost:3308` | Users `inventory/inventory` and `root/root`; init script `app/inventory/docker/mysql/init.sql` |
| `redis` | `localhost:6379` | Message relay state (binlog position) |
| `zookeeper` | `localhost:2181` | Kafka metadata (to be removed, see [ADR 0010](../adr/0010-kafka-kraft-before-tls.md)) |
| `broker` | `localhost:19092` (host), `broker:9092` (containers) | Kafka |
| `kafka-setup` | — | One-shot: creates the `inventory-vehicles-car` topic |

MySQL only runs `init.sql` when its volume is first created. If an older container is missing
a database (`Unknown database 'inventory_test'`), apply the idempotent script again:

```bash
docker compose exec -T mysql-inventory mysql -uroot -proot < app/inventory/docker/mysql/init.sql
```

Next: [run the services](running-services.md).
