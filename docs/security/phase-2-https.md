# Phase 2 — HTTPS for the REST API (hop 1, server auth)

Status: 🚧 in progress. Plan and remaining items:
[plan.md § Phase 2](plan.md#phase-2--https-for-the-rest-api-hop-1-server-auth).
How to run it: [howto/https-dev-certificates.md](../howto/https-dev-certificates.md).

## What we built

| Piece | Where | What it does |
|-------|-------|--------------|
| PEM encoding | `pkg/security/pki` | `EncodeCertificatesPEM` (leaf first, then intermediates), `EncodePrivateKeyPEM` (PKCS#8) |
| Dev certificates | `pkg/security/devcerts`, `app/inventory/cmd/devcerts`, `make dev-certs` | Root (365d) → intermediate (180d) → server (90d); writes `ca.crt`, `server.crt` (leaf + intermediate), `server.key` (0600) |
| TLS server config | `pkg/security/tlsconfig` | `NewServer(certFile, keyFile)`: TLS 1.3 minimum, certificate served through `GetCertificate` |
| Hot reload | `tlsconfig.Server.Reload`, `ReloadOn` | Swaps the certificate atomically; a failed reload keeps the current one |
| Graceful shutdown | `pkg/http/server.Run` | Shared by net/http, gin and goa |
| HSTS | `pkg/http/middleware.HSTS` | `Strict-Transport-Security` only over TLS |
| Wiring | `app/inventory/cmd/vehicle/rest-api/cmd/server.go` | `--secure`, `--tls-cert`, `--tls-key`, `--hsts-max-age`; `SIGHUP` reloads the certificate |

## What we learned

- **Only the chain is sent, never the root.** The server sends leaf + intermediates; the
  root is distributed out of band and is what the client trusts (`curl --cacert ca.crt`).
  A server that forgets its intermediate fails with `x509.UnknownAuthorityError`, the
  same error as an untrusted root.
- **Fail fast, never downgrade.** With `--secure` and missing or invalid files the
  service stops instead of silently serving plain HTTP.
- **TLS 1.3 minimum** is fine for internal clients we control; a TLS 1.2-only client gets
  `protocol version not supported`.
- **HSTS** tells browsers to use only HTTPS for the host during `max-age`, preventing SSL
  stripping. It only matters for browsers, it is ignored over plain HTTP, and on
  `localhost` it applies to *every port* — hence the short 5m default.
- **Hot reload** matters for short-lived certificates (Phase 3): a renewer writes the new
  files and sends `SIGHUP`; open connections keep working and new handshakes get the new
  certificate. `ReloadOn` reacts to whatever signals the caller subscribes it to (the
  rest-api uses only `SIGHUP`). Without `--secure`, `SIGHUP` keeps its default action and
  terminates the process.
- A half-renewal (only the certificate replaced) fails with "private key does not match
  public key" and keeps serving the previous certificate. Renewers should write both
  files with an atomic rename.

## Failure modes covered by tests

Integration tests in `pkg/security/test/integration/tlsconfig` run real handshakes:

| Scenario | Error |
|----------|-------|
| Client trusts another root | `x509.UnknownAuthorityError` |
| Server chain misses the intermediate | `x509.UnknownAuthorityError` |
| Server certificate expired | `x509.CertificateInvalidError` (`Expired`) |
| Hostname not in the SANs | `x509.HostnameError` |
| Client only supports TLS 1.2 | `remote error: tls: protocol version not supported` |
| Reload with only the certificate renewed | Keeps the current certificate |

## Still to do

See the progress checklist in the [plan](plan.md#phase-2--https-for-the-rest-api-hop-1-server-auth):
`tcpdump` attack demo, public certificate inspection, `SystemCertPool` vs custom pool,
self-signed vs mkcert vs step-ca.
