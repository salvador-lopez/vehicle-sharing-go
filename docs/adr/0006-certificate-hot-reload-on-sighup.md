# 0006. Certificate hot reload on SIGHUP

- Status: Accepted
- Date: 2026-12-22

## Context

Short-lived certificates (Phase 3) are renewed often. Restarting the service on each
renewal drops connections and couples the renewer to the deployment.

## Decision

- `tlsconfig.Server` serves the certificate through `GetCertificate` from an
  `atomic.Pointer`; `Reload` replaces it and, if loading fails, keeps the current one.
- `Server.ReloadOn(ctx, signals, onReload)` reloads on every value received and doesn't
  filter signals: the caller chooses them with `signal.Notify`.
- The rest-api subscribes only `SIGHUP`, and only with `--secure`.

## Consequences

- Renewers (e.g. `step ca renew --daemon`) write the files atomically and send `SIGHUP`.
- A half-renewal is logged and the previous certificate keeps being served.
- Without `--secure`, `SIGHUP` keeps its default action and terminates the process.
