# 0015. Clients trust either the system roots or the private root, never both

- Status: Accepted
- Date: 2026-12-26

## Context

Internal clients (Phase 3+: HTTP, Kafka, MySQL and Redis clients) connect to services whose
certificates are issued by our private CA. Go clients can trust:

- **The system roots** (`RootCAs: nil`): the ~150 public CAs shipped with the OS.
- **Only our root** (`RootCAs` = a pool with `ca.crt`).
- **Both** (`x509.SystemCertPool()` plus `ca.crt` appended).

Trusting both means any public CA, or anyone who obtains a public certificate for the
same name, could impersonate an internal service.

## Decision

`tlsconfig.NewClient(caFile)` (TLS 1.3 minimum):

- Without `caFile`: the system roots, for public endpoints.
- With `caFile`: only the certificates in it. They **replace** the system roots.

## Consequences

- A client talking to both internal and public endpoints needs two configurations.
- Rotating the private root means shipping the new `ca.crt` to every client (Phase 3).
- With the system roots, Go delegates verification to the OS on macOS and Windows, so an
  untrusted certificate doesn't fail with `x509.UnknownAuthorityError` there; it does on
  Linux. Tests that check the error type must allow for it.
