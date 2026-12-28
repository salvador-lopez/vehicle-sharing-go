# 0016. Certificate sources share one file contract and are selected with CERTS_SOURCE

- Status: Accepted
- Date: 2026-12-27

## Context

Phase 2 builds four ways of getting the rest-api's development certificates, to learn
their trade-offs by using them, not only by comparing them: a private CA chain
(`devcerts.WriteChain`), a self-signed certificate that clients pin
(`devcerts.WriteSelfSigned`), mkcert and step-ca. Services already read three PEM files
through `tlsconfig`, and the `-secure` run targets depend on them.

## Decision

- Every source writes the same files to `app/inventory/certs`:
  - `ca.crt`: what clients trust (a root CA, or the pinned certificate itself);
  - `server.crt`: the server certificate followed by its intermediates;
  - `server.key`: its private key, mode `0600`.
- A single target chooses the source: `make dev-certs CERTS_SOURCE=<source>`, with
  `chain` as the default. Today `chain`, `self-signed` and `mkcert` are supported;
  `step-ca` will be added. An unknown value stops `make` with an error.
- The files are generated only when they are missing or when `CERTS_SOURCE` changes, so
  clients keep a stable `ca.crt`. Make tracks this with a marker file,
  `certs/.source-<source>`, which is the target of `dev-certs`. Regenerating removes
  `certs/`, including the marker of the previous source.

## Consequences

- Make only checks the marker, so deleting a single certificate file doesn't trigger a
  regeneration; `certs/` has to be deleted as a whole.
- Switching sources needs no change in services or run configurations.
- Switching sources (or deleting `certs/`) replaces `ca.crt`: clients have to trust the
  new one.
- Sources that keep state outside `certs/` (mkcert's `CAROOT`, step-ca's container) must
  not lose it when `certs/` is regenerated. mkcert's `CAROOT` is `app/inventory/.mkcert/`
  (gitignored).
- The `chain` value names the shape of the PKI, not the `inventory-devcerts` command,
  which also writes the `self-signed` source (`--self-signed`).

