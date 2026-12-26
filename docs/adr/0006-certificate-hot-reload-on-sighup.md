# 0006. Certificate hot reload on SIGHUP

- Status: Accepted
- Date: 2026-12-22

## Context

Short-lived certificates (Phase 3) are renewed often. Restarting the service on each
renewal drops connections and couples the renewer to the deployment.

## Decision

- `tlsconfig.Server` serves the certificate through `GetCertificate` from an
  `atomic.Pointer`; `Reload` replaces it and, if loading fails, keeps the current one.
- `Reload` also rejects an expired certificate with the `x509.CertificateInvalidError`
  (`Expired`) a client would get. It doesn't check the issuer: the server would need the
  expected roots (a `--tls-ca` flag), and `devcerts` creates a new root on every run. That
  check is deferred to Phase 3, where step-ca keeps a stable root.
- `Server.ReloadOn(ctx, signals, onReload)` reloads on every value received and doesn't
  filter signals: the caller chooses them with `signal.Notify`.
- The rest-api subscribes only `SIGHUP`, and only with `--secure`.

## Consequences

- Renewers (e.g. `step ca renew --daemon`) write the files atomically and send `SIGHUP`.
- A half-renewal or an expired certificate is logged and the previous certificate keeps
  being served, instead of every client failing at once. Since `NewServer` uses `Reload`,
  the service also refuses to start with an expired certificate.
- A certificate from an unexpected root is still accepted; only clients reject it.
- Without `--secure`, `SIGHUP` keeps its default action and terminates the process.
