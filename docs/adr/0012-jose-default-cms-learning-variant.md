# 0012. JOSE as the default message envelope, CMS as a learning variant

- Status: Accepted (not yet implemented)
- Date: 2026-12-14

## Context

Transport TLS ends at each hop; events need end-to-end signing (Phase 6) and
encryption (Phase 7). The two standard envelope families are JOSE (JWS/JWE) and CMS
(SignedData/EnvelopedData).

## Decision

**JOSE** is the default: JSON-native, mature Go libraries, key-centric (`kid`, JWKS).
**CMS** is implemented side by side behind the same `Signer`/`Verifier` and envelope
interfaces as a learning variant: certificate-centric, native multi-recipient, RFC 3161
timestamps.

## Consequences

- Both are compared in practice; the default fits the web/JSON ecosystem of the services.
- CMS needs third-party libraries (not in the standard library).
