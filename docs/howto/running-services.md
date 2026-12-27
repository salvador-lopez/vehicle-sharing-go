# Run the services

All commands run from `app/inventory` unless stated otherwise. The root `Makefile`
delegates every `run-*` target and `dev-certs`, so `make run-message-relay` also works from
the repo root. Start the [infrastructure](dev-environment.md) first.

## REST API

Pick a server library (`net-http`, `gin` or `goa`):

```bash
make run-rest-api-net-http          # http://localhost:8088/api/inventory/vehicles
make run-rest-api-net-http-secure   # https://..., generates dev certificates if missing
```

Same targets exist for `gin` and `goa`. Or run the command directly to pass
[flags](../architecture/rest-api.md#flags):

```bash
go run ./cmd/vehicle/rest-api gin --secure --hsts-max-age 1m
```

Try it:

```bash
curl -X POST http://localhost:8088/api/inventory/vehicles/cars \
  -H 'Content-Type: application/json' \
  -d '{"id":"9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41","vin":"4Y1SL65848Z411439","color":"Spectral Blue"}'
curl http://localhost:8088/api/inventory/vehicles/cars/9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41
```

`GET` reads the car projection, so it only finds the car once the message relay and the
domain event consumer are running.

## Message relay and domain event consumer

Both read a YAML file next to their `root.go`, resolved relative to `app/inventory`. The
`make` targets copy it from the committed `*.yaml.dist` template when it's missing:

```bash
make run-message-relay
make run-domain-event-consumer
```

Or create the files once and run the commands directly:

```bash
cp cmd/vehicle/message-relay/cmd/message-relay.yaml.dist cmd/vehicle/message-relay/cmd/message-relay.yaml
cp cmd/vehicle/domain-event-consumer/cmd/consumer.yaml.dist cmd/vehicle/domain-event-consumer/cmd/consumer.yaml
go run ./cmd/vehicle/message-relay run
go run ./cmd/vehicle/domain-event-consumer start
```

## GoLand run configurations

The `.run` folder mirrors the `make` targets (see [`.run/README.md`](../../.run/README.md)
for the full mapping):

- REST API: [goa](../../.run/inventory/vehicles/rest-api-goa.run.xml),
  [net/http](../../.run/inventory/vehicles/rest-api-net-http.run.xml),
  [gin](../../.run/inventory/vehicles/rest-api-gin.run.xml), each with a `-secure` variant
- [Domain event consumer (Kafka)](../../.run/inventory/vehicles/domain-event-consumer-kafka.run.xml)
- [Message relay (MySQL binlog)](../../.run/inventory/vehicles/message-relay-mysql-binlog.run.xml)
- Unit, integration and mutation tests
- Tasks: `mock-gen`, `goa-gen`, `swaggo-gen`, `dev-certs`, `docs-check`, `sniffer`

Service configurations run from `app/inventory`, like the `make` targets, so the default
`certs/` and YAML paths resolve. They don't create missing files: run `make dev-certs` (or
the `dev-certs` config) before a `-secure` config, and create the YAML files once (or run
the `make` target once).
