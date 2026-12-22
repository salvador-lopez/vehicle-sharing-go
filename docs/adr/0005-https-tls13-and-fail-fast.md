# 0005. HTTPS with TLS 1.3 minimum and no plain HTTP fallback

- Status: Accepted
- Date: 2026-12-20

## Context

The REST API must be able to serve HTTPS (hop 1 of the security plan). Its clients are
internal and under our control. A misconfigured deployment that silently serves plain
HTTP would go unnoticed.

## Decision

- `--secure` enables HTTPS using `pkg/security/tlsconfig` with **TLS 1.3 minimum**.
- With `--secure`, missing or invalid certificate files stop the service: it **never
  falls back** to plain HTTP.
- Development certificates are generated once by `make dev-certs` (only when missing,
  so the root stays stable for clients); services only read them.

## Consequences

- TLS 1.2-only clients are rejected (`protocol version not supported`).
- Configuration mistakes show up at start-up, not as a silent downgrade.
