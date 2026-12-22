# REST API

The vehicle REST API is the command and query entry point of the inventory context.
It is implemented **three times**, once per HTTP server library, to compare them:

| Library | Subcommand | Handlers | OpenAPI 3 docs |
|---------|------------|----------|----------------|
| [net/http](https://pkg.go.dev/net/http) | `net-http` | `internal/vehicle/handler/net-http/rest` | swag annotations (`make swaggo-gen`) |
| [Gin](https://gin-gonic.com/) | `gin` | `internal/vehicle/handler/gin/rest` | swag annotations (`make swaggo-gen`) |
| [Goa](https://goa.design/) | `goa` | `internal/vehicle/handler/goa/rest` (design-first, generated code) | generated from the design (`make goa-gen`) |

## Endpoints

Base path: `/api/inventory/vehicles` (default address `http://localhost:8088`).

| Method | Path | Side | Use case |
|--------|------|------|----------|
| `POST` | `/cars` | Command | `command.CreateCarHandler`: validates the VIN, stores the car and writes a `CarCreated` event to the outbox in the same transaction |
| `GET` | `/cars/{id}` | Query | Reads the car projection built by the [domain-event-consumer](event-pipeline.md) |

Errors use the shared `pkg/http/rest` responses (bad request, not found, domain
conflict → `409`, internal error).

## Composition

```
cmd/vehicle/rest-api/
├── main.go
├── cmd/          # cobra: root.go (persistent flags), net_http.go, gin.go, goa.go, server.go
├── bootstrap/    # composition root: DB connection, migrations, repositories, use cases
├── net-http/     # router for net/http
├── gin/          # router for gin
└── goa/          # goa server mounting
```

Each subcommand only builds its library's `http.Handler`. Everything else is shared in
`cmd/server.go`:

1. Load the TLS config when `--secure` (fails fast if the files are missing or invalid).
2. `bootstrap.New` connects to MySQL, migrates the write models and wires the use cases.
3. `SIGINT`/`SIGTERM` cancel the context; with `--secure`, `SIGHUP` reloads the
   certificate (`tlsconfig.Server.ReloadOn`).
4. The handler is wrapped with `middleware.HSTS` (sent only over TLS).
5. `pkg/http/server.Run` serves until the context is done and shuts down gracefully
   (5s timeout).

## Flags

Run `go run ./cmd/vehicle/rest-api --help` from `app/inventory` for the full list.

| Flag | Default | Purpose |
|------|---------|---------|
| `--host`, `--domain`, `--http-port` | `localhost`, —, — | Listening address (default port `8088`) |
| `--db-user`, `--db-password`, `--db-name`, `--db-host`, `--db-port`, `--db-debug` | `inventory`, `inventory`, `inventory`, `localhost`, `3308`, `false` | MySQL connection |
| `--secure` | `false` | Serve HTTPS (TLS 1.3 minimum) |
| `--tls-cert`, `--tls-key` | `certs/server.crt`, `certs/server.key` | PEM chain (leaf first) and private key |
| `--hsts-max-age` | `5m` | HSTS `max-age`; keep it short on `localhost` |
| `--debug` (`gin` and `goa` only) | `false` | Log request and response bodies |

See [HTTPS with dev certificates](../howto/https-dev-certificates.md) to run it securely.
