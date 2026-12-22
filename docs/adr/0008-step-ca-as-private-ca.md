# 0008. step-ca as the private CA

- Status: Accepted
- Date: 2026-12-14

## Context

Internal hops (mTLS, Kafka, MySQL, Redis, event signers) need certificates for names a
public CA won't issue (`broker`, `mysql-inventory`, `localhost`). Options were step-ca,
HashiCorp Vault PKI, cfssl and EJBCA.

## Decision

Use **step-ca** (smallstep) as the private CA from Phase 3: short-lived certificates,
automatic renewal and an ACME provisioner. Vault is still used in Phase 9 for secrets,
Transit (signing / key wrapping) and as an alternative PKI.

## Consequences

- The root of step-ca is the trust list we distribute to every component.
- ACME client code can be exercised against a private CA.
