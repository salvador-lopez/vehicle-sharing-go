# pkg/security

Reusable security building blocks for the vehicle-sharing services.

| Package | Purpose |
|---------|---------|
| [`pki`](pki) | Issue root/intermediate CAs and server/client leaf certificates (`ca.go`), self-signed server certificates for pinning (`selfsigned.go`); PEM encoding of chains and PKCS#8 keys. |
| [`devcerts`](devcerts) | Write development certificates as `ca.crt`, `server.crt` and `server.key` (`files.go`): a root CA + server chain with `WriteChain` (`chain.go`), or a self-signed server certificate that clients pin with `WriteSelfSigned` (`selfsigned.go`). Used by `app/inventory/cmd/devcerts`. |
| [`tlsconfig`](tlsconfig) | Server `*tls.Config` loaded from PEM files: TLS 1.3 minimum, hot reload (`Reload`, `ReloadOn`) (`server.go`). Client `*tls.Config` with `NewClient`: the system roots, or only the private root in `caFile` (`client.go`). |

Tests:
- Unit tests next to each package (`-tags=unit`).
- Integration tests with real TLS handshakes in [`test/integration`](test/integration) (`-tags=integration`).

These packages are built phase by phase following the
[security learning plan](../../docs/security/plan.md).
