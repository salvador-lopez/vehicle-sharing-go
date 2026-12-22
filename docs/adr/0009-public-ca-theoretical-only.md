# 0009. Public CA issuance is theoretical only

- Status: Accepted
- Date: 2026-12-14

## Context

Public CAs (Let's Encrypt, DigiCert, ...) only issue for domains whose control can be
proven. The project has no public domain.

## Decision

Public CA issuance is studied in theory and practised locally with **Pebble**
(Let's Encrypt's ACME test server), the **step-ca ACME provisioner**, and by inspecting
real public certificates (`openssl s_client`, Certificate Transparency logs,
`x509.SystemCertPool`).

## Consequences

- The ACME flow is learned without a domain.
- The lesson "public vs private trust is about who ships the root" is shown by having to
  trust Pebble's random root explicitly.
