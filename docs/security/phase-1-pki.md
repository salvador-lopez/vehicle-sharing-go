# Phase 1 — Crypto primitives playground (`pkg/security/pki`)

Status: ✅ done. Plan: [plan.md § Phase 1](plan.md#phase-1--crypto-primitives-playground-pkgsecuritypki).

## What we built

`pkg/security/pki` issues a full chain in memory with ECDSA P-256 keys:

| Function | Issues | Key points |
|----------|--------|------------|
| `NewRootCA(cn, validity)` | Self-signed root CA | `IsCA`, `KeyUsageCertSign \| KeyUsageCRLSign` |
| `(*CA).NewIntermediateCA(cn, validity)` | Intermediate CA signed by the root | Same usages as the root |
| `(*CA).NewServerCert(cn, dnsNames, validity)` | Server leaf | `ExtKeyUsageServerAuth`, at least one DNS SAN |
| `(*CA).NewClientCert(cn, validity)` | Client leaf | `ExtKeyUsageClientAuth` |

Validation errors are sentinels checked with `errors.Is`: `ErrEmptyCommonName`,
`ErrNonPositiveValidity`, `ErrOutlivesIssuer`, `ErrNoDNSNames`.

The private key is exposed as a `crypto.Signer` (field `Signer`), not as a concrete key
type, so later phases can swap the key backend (Vault, PKCS#11, TPM).

## What we learned

- A certificate is a signed statement binding a public key to a subject, with a validity
  window and usages.
- **KeyUsage vs ExtKeyUsage:** Go's `x509.Certificate.Verify` checks the EKU (and that it
  is allowed by every CA in the chain), but not the KeyUsage bits. A client certificate
  verified for `ServerAuth` fails with `x509.IncompatibleUsage`.
- No certificate (intermediate or leaf) may outlive its issuer: once the issuer expires,
  the chain can't be verified anyway.

## What we decided not to test here

Chain-verification failures (unknown root, expired leaf, missing intermediate, wrong SAN)
would only exercise the standard library's `x509.Verify`. They are reproduced through
real TLS handshakes instead (Phase 2, see [phase-2-https.md](phase-2-https.md); Phase 4a
for client certificates).

Signing and symmetric encryption were moved to Phases 6 and 7, where they get production
code (`signing`, `envelope`).
