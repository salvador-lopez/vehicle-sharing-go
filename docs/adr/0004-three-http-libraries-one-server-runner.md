# 0004. Three HTTP libraries, one server runner

- Status: Accepted
- Date: 2026-12-21

## Context

The REST API is implemented with net/http, gin and goa to compare them. Hardening it
(TLS, shutdown, headers) three times would triple the work and the chances of the
implementations drifting apart.

## Decision

- Each library only builds an `http.Handler` (one cobra subcommand per library).
- TLS config, dependencies (`bootstrap`), signals, middlewares such as HSTS, and
  `pkg/http/server.Run` (graceful shutdown) are shared.
- New security features are introduced in the order **net/http → gin → goa**: the
  standard library first to see the raw `tls.Config`, then how the frameworks wrap it.

## Consequences

- A security feature written once applies to the three libraries.
- Library-specific behaviour stays in the handlers and routers.
