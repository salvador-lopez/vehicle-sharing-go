# 0007. HSTS over TLS with a short default max-age

- Status: Accepted
- Date: 2026-12-22

## Context

Browsers that first reach the API over plain HTTP can be victims of SSL stripping.
HSTS prevents it, but on `localhost` it applies to every port of the host, so a long
`max-age` breaks other local plain-HTTP services.

## Decision

`pkg/http/middleware.HSTS` always wraps the rest-api handler and sends
`Strict-Transport-Security` **only over TLS** (browsers ignore it over HTTP, where it
could be forged). `--hsts-max-age` defaults to `5m`; production should use a long value
(e.g. `8760h`).

## Consequences

- Safe default for local development.
- Non-browser clients are unaffected.
