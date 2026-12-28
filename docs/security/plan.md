# Security learning plan — digital certificates & cryptography by example

> Goal: use `vehicle-sharing-go` as a hands-on lab to understand **why** digital
> certificates and keys are needed, **where** they apply in a real REST + event-driven
> system, and **which** libraries/infrastructure are required to operate them.
>
> Every phase follows the project's TDD workflow (Red → Green → Refactor, with review
> stops) and testing strategy defined in [`AGENTS.md`](../../AGENTS.md).

## Status

| Phase | Topic | Status | Release | Notes |
|-------|-------|--------|---------|-------|
| 1 | Crypto primitives playground (`pkg/security/pki`) | ✅ Done | `v2.0.0` | [phase-1-pki.md](phase-1-pki.md) |
| 2 | HTTPS for the REST API | 🚧 In progress | `v2.0.0` | [phase-2-https.md](phase-2-https.md) |
| 3–12 | Private CA, client auth, Kafka, signing, encryption, data stores, secrets, drills, SPIFFE, TPM | ⏳ Not started | One `v2.x.0` per phase | — |

The decisions taken while building this plan are recorded as ADRs in
[`docs/adr`](../adr/README.md).

### Versioning

Following [ADR 0017](../adr/0017-versioning-public-api-and-release-per-phase.md):
`v2.0.0` is released when Phase 2 is finished, and every later phase is a minor release.
The public API is the REST API, the event contract on Kafka and how the services are run
(flags, YAML keys, required infrastructure); the Go API of `pkg/` is not. Each phase adds
its security **opt-in**, keeping today's behaviour as the default, and its
**Compatibility** bullet says what would break and how it is avoided. Making the secure
behaviour the default is grouped into `v3.0.0`.

| Phase | Breaking if made mandatory | Opt-in in `v2.x` | Flipped in `v3.0.0` |
|-------|----------------------------|------------------|---------------------|
| 3 | `--secure` requiring the expected root | Optional root flag | — |
| 4 | Clients without a certificate or token are rejected | Client auth flags, default off | mTLS / JWT required |
| 5 | External Kafka clients lose the plaintext listener | Plaintext listener kept next to SSL | Plaintext listener removed |
| 6 | Unsigned events (backlog, third-party producers) are rejected | Verification `warn` by default | `enforce` by default |
| 7 | Consumers can't read the encrypted payload | New event version or topic next to the current one | Plain event version removed |
| 8 | Configs without TLS / X.509 users can't connect | TLS keys optional | TLS required |
| 9 | Secret keys removed from YAML | YAML secrets as deprecated fallback | YAML secrets removed |
| 10, 12 | Nothing | — | — |
| 11 | Certificates without a SPIFFE ID are rejected | Both identity formats accepted | SPIFFE ID required |

---

## 0. Current architecture & trust boundaries

```mermaid
flowchart TB
    client(["Client<br/>curl, partner"])
    api["REST API<br/>net/http · gin · goa"]
    db[("MySQL<br/>cars + outbox")]
    relay["Message Relay<br/>go-mysql + sarama"]
    redis[("Redis<br/>binlog position")]
    kafka{{"Kafka broker<br/>topic inventory-vehicles-car"}}
    zk["ZooKeeper"]
    consumer["Domain Event Consumer<br/>librdkafka"]
    proj[("MySQL<br/>projections")]

    client -- "(1) HTTP / HTTPS" --> api
    api -- "(2) TCP" --> db
    db -- "(3) binlog replication" --> relay
    relay -- "(4)" --> redis
    relay -- "(5) produce" --> kafka
    kafka -- "(6) consume" --> consumer
    zk <-- "(7)" --> kafka
    consumer -- "(8)" --> proj

    linkStyle 0 stroke:#2e7d32,stroke-width:3px
```

Hop (1) is drawn in green because it can already be served over TLS (`--secure`). Hop
(E), the event payload, travels end to end through hops (2), (3), (5) and (6).

At the start **every arrow was plaintext and unauthenticated** (`PLAINTEXT` Kafka listeners,
`mysql_native_password` without TLS, Redis without TLS/ACL, HTTP on `:8088`, passwords in
YAML files). That is the starting point we progressively harden. So far only hop 1 has
changed: the REST API serves HTTPS (server auth only) when started with `--secure`.

### Where security is needed and why

| # | Hop | Threat if left as-is | Mechanism we'll learn | Certificate role |
|---|-----|----------------------|-----------------------|------------------|
| 1 | Client → REST API | Sniffing, MITM, anyone can create cars | TLS (server auth), mTLS (client auth), signed JWT | Server cert; client certs; JWT signing key/JWKS |
| 2 | REST API → MySQL | DB credentials & VINs sniffed; rogue DB impersonation | TLS to MySQL, optionally X.509 user auth | Server cert + CA pool on client; client cert |
| 3 | Relay → MySQL binlog | Replication stream (every row change!) readable/tamperable | TLS on replication connection | Same as #2 |
| 4 | Relay → Redis | Binlog position tampering → replay or skipped events | Redis TLS + ACL users | Server cert; optional client cert |
| 5 | Relay → Kafka | Rogue producer injects fake `CarCreated` events | Kafka SSL / mTLS, SASL, ACLs | Broker cert, producer client cert |
| 6 | Kafka → Consumer | Rogue consumer reads data; consumer trusts a fake broker | Kafka SSL / mTLS, ACLs | Broker cert, consumer client cert |
| 7 | Broker ↔ ZooKeeper / inter-broker (→ KRaft controller after migration) | Cluster metadata tampering | Controller + inter-broker TLS (ZK TLS theory only) | Broker/controller certs signed by internal CA |
| 8 | Consumer → MySQL | Same as #2 | Same as #2 | Same as #2 |
| E | **Event payload itself** (end-to-end) | Transport TLS ends at each hop: a DBA editing the `outbox` row, or anyone with broker access, can alter/read events | Message **signing** (integrity + origin) and **envelope encryption** (confidentiality) | Signing cert/key of the *producer service*; encryption key of the *consumer* |
| S | Secrets at rest | Passwords/keys in `*.yaml`, `docker-compose.yml` | Secret store, KMS, key rotation | Keys protected by KMS/HSM |

Key insight to retain: **TLS protects the pipe, signatures/encryption protect the
message.** The outbox + binlog + Kafka pipeline has 3 intermediaries, so hop-by-hop TLS
alone does not prove that an event was really produced by the inventory command side.

---

## 1. Concepts we must master (theory checklist)

Each concept is tied to a phase where we *see* it fail and then fix it.

- **Symmetric crypto** (AES-GCM, ChaCha20-Poly1305): one shared key, fast, used for bulk
  data. Problem: *key distribution*. → Phase 7.
- **Asymmetric crypto** (RSA, ECDSA P-256, Ed25519, X25519/ECDH): key pairs; used for
  signatures and key exchange. Problem: *"whose public key is this?"* → Phases 1, 5.
- **Hashes & MACs** (SHA-256, HMAC): integrity; HMAC needs a shared secret, signatures don't.
- **Digital certificate (X.509)**: a signed statement "this public key belongs to this
  subject (DNS name / SPIFFE ID / service)", with validity period, key usage and EKU.
- **CA, intermediate CA, chain of trust**: root (offline) → intermediate (online) → leaf.
- **Trust store / trust list / CertPool**: the set of roots a verifier accepts.
- **Revocation**: CRL, OCSP, and the modern answer — *short-lived certificates*.
- **Key custody**: where a private key lives (file, Vault/KMS, HSM, TPM) and whether it
  can ever be exported. Go's `crypto.Signer` / `crypto.Decrypter` interfaces let the same
  code use any backend. → Phases 9 and 12.
- **Rotation**: keys and CAs expire; overlapping trust is required for zero-downtime.
- **Pinning**: trusting a specific cert/public key instead of a CA (and its trade-offs).
- **Formats**: PEM, DER, PKCS#8, PKCS#12, JKS (Kafka/Java world), JWK/JWKS.
- **Message-level envelopes**: two standard families for signing/encrypting a message
  independently of the transport — **JOSE** (JWS/JWE, JSON, RFC 7515/7516) and
  **CMS** (Cryptographic Message Syntax, ASN.1/DER, RFC 5652, successor of PKCS#7).
  → Phases 6–7 implement both side by side.

### When is ONE certificate enough vs. when do we NEED a trust list?

| Scenario | One cert is OK? | Why |
|----------|-----------------|-----|
| Public REST API with a public CA cert (Let's Encrypt) | ✅ server side only | Clients already have the public roots in the OS trust store |
| Local dev, one service talking to one DB | ✅ self-signed + pin it | Only one relationship; pinning is simple |
| Many internal services (REST, relay, consumer, Kafka, MySQL, Redis) | ❌ need a **private CA** | N×N pinning explodes; a CA lets everyone trust *one root* and issue many leaves |
| mTLS with many clients (partners / services) | ❌ need a CA (trust list of client-issuing CAs) | Server cannot store every client cert; it trusts the issuer |
| CA rotation (old root expiring) | ❌ trust list with **old + new** roots | Both chains must validate during the overlap window |
| Multiple organisations / partners each with their own CA | ❌ **Certificate Trust List** with several roots, scoped per use | Federation: you accept partner A's CA only for partner A's endpoints |
| Event signing by several producer services | ❌ trust list of signer certs/CA + authorisation (which signer may emit which event type) | Verifier must know *who* may sign `CarCreated` |
| Revoking a compromised client | ❌ CA + CRL/OCSP or short-lived certs | Removing one leaf from a pin list doesn't scale |

---

## 2. Libraries & infrastructure

### Go libraries (prefer stdlib)

| Purpose | Library |
|---------|---------|
| TLS client/server, mTLS | `crypto/tls` (`tls.Config`, `ClientAuth`, `GetCertificate`, `GetConfigForClient`) |
| Certificates, CSRs, chains, CertPool | `crypto/x509`, `crypto/x509/pkix`, `encoding/pem` |
| Key pairs | `crypto/ecdsa`, `crypto/ed25519`, `crypto/rsa`, `crypto/ecdh` |
| Symmetric encryption | `crypto/aes` + `crypto/cipher` (GCM), `golang.org/x/crypto/chacha20poly1305` |
| KDF / misc | `golang.org/x/crypto/hkdf`, `crypto/hmac`, `crypto/sha256`, `crypto/rand` |
| Revocation | `golang.org/x/crypto/ocsp`, `x509.ParseRevocationList` |
| JWT / JWS / JWE / JWKS | `github.com/go-jose/go-jose/v4` or `github.com/lestrrat-go/jwx/v2`; `github.com/golang-jwt/jwt/v5` |
| CMS / PKCS#7 (SignedData, EnvelopedData) — **not in stdlib** | `github.com/smallstep/pkcs7` (maintained fork of the archived `go.mozilla.org/pkcs7`; signing + enveloping); `github.com/github/smimesign/ietf-cms` (SignedData + RFC 3161 timestamps). Verify algorithm support per library (e.g. Ed25519 in CMS = RFC 8419, AES-GCM = RFC 5084) |
| MySQL TLS | `github.com/go-sql-driver/mysql` (`mysql.RegisterTLSConfig`, `tls=custom`) — used by gorm |
| Binlog TLS | `github.com/go-mysql-org/go-mysql` (`canal.Config.TLSConfig`) |
| Redis TLS | `github.com/go-redis/redis/v8` (`Options.TLSConfig`) |
| Kafka producer TLS/SASL | `github.com/Shopify/sarama` (`config.Net.TLS.Enable/Config`, `config.Net.SASL`) |
| Kafka consumer TLS/SASL | `confluent-kafka-go` / librdkafka (`security.protocol`, `ssl.ca.location`, `ssl.certificate.location`, `ssl.key.location`, `sasl.*`) |
| Optional: workload identity | `github.com/spiffe/go-spiffe/v2` |
| Optional: Vault client | `github.com/hashicorp/vault/api` |
| Optional: TPM 2.0 | `github.com/google/go-tpm` (low-level TPM2 commands), `github.com/google/go-tpm-tools` (keys as `crypto.Signer`, sealing, attestation) |
| Optional: HSM via PKCS#11 | `github.com/ThalesGroup/crypto11` (keys as `crypto.Signer`), against SoftHSM2 locally |
| ACME client (automatic issuance/renewal) | `golang.org/x/crypto/acme/autocert` (in-process), `github.com/go-acme/lego/v4` (library + CLI, supports DNS-01) |

### Public vs private CA — which one for what

A **CA** is a role; the products below fill it differently. The key question is
*who already trusts the root?*

| Type | Examples | Root trusted by | Use in this project |
|------|----------|-----------------|---------------------|
| **Public CA** (commercial) | DigiCert, Sectigo, GlobalSign | Every browser / OS / language runtime (root programs, CA/B Forum rules) | Public-facing REST API exposed to external clients |
| **Public CA** (free, ACME-only) | Let's Encrypt, ZeroSSL, Google Trust Services | Same as above | Theoretical only (no public domain); simulated locally with **Pebble** in Phase 2 |
| **Private CA** (self-hosted) | step-ca, HashiCorp Vault PKI, cfssl, EJBCA, OpenSSL | **Only** where you distribute the root (trust stores, `CertPool`, Kafka truststore) | All internal hops: mTLS, Kafka, MySQL, Redis, event signing certs |
| **Private CA** (managed) | DigiCert ONE / Trust Lifecycle Manager, AWS Private CA, Google CAS, Azure Key Vault + CA | Only where you distribute the root | Same as self-hosted, operated by a vendor (HSM-backed keys, SLAs, compliance) |

Rules of thumb we'll verify in practice:
- Public CAs only issue for **publicly verifiable names** (domains you control); they
  will not issue for `broker`, `mysql-inventory` or `localhost`, and won't sign an
  intermediate for you to run as your own unconstrained CA.
- Public certs are **short-lived and validated by domain control** (ACME HTTP-01,
  TLS-ALPN-01, DNS-01); they prove "you control this domain", not "you are service X".
- Internal service identity, client certs for mTLS, and event signers belong to a
  **private CA**, whose root you deliberately distribute — that distribution *is* the
  trust list.
- Vault PKI ≠ DigiCert: Vault is CA *software* (private only); DigiCert is a CA
  *operator* (public, and private as a paid managed service). Vault can also act as an
  ACME server, so the same client code works against a public or private CA.

### CLI tooling

- `openssl` — inspect everything (`x509 -text`, `s_client`, `s_server`, `verify`), and
  `openssl cms -sign/-verify/-encrypt/-decrypt/-cmsout -print` to cross-check our CMS
  envelopes with an independent implementation.
- `step` CLI + **`step-ca`** (smallstep) — local private CA, short-lived certs, ACME.
- `cfssl` — alternative CA tooling, JSON driven.
- `mkcert` — quick locally-trusted dev certs (good for contrast with a real CA).
- `keytool` — Kafka/Java keystores (JKS/PKCS12).
- `tcpdump` / **Wireshark**, `mitmproxy` — to *see* the attacks before fixing them.
- `kcat` (kafkacat) — rogue producer/consumer experiments.

### Infrastructure to add to `docker-compose.yml` (progressively)

- **Private CA**: `smallstep/step-ca` container (root + intermediate).
- **Kafka** with `SSL` / `SASL_SSL` listeners, inter-broker TLS, ACL authorizer
  in **KRaft** mode (ZooKeeper removed before Phase 5 to reduce TLS surface).
- **MySQL** with `require_secure_transport=ON`, server cert/key/CA mounted, `REQUIRE X509` users.
- **Redis** with `tls-port`, `tls-auth-clients`, ACL users.
- **Keycloak** (dev mode): local IdP issuing JWTs / JWKS, supports RFC 8705
  certificate-bound tokens (Phase 4b/4c).
- **HashiCorp Vault** (dev mode): PKI engine (issue certs), Transit engine (KMS-like
  sign/encrypt), KV for secrets.
- Optional later: SPIRE server/agent for SPIFFE identities; cert-manager if moving to k8s.
- Optional: **swtpm** (software TPM 2.0 emulator, in a container) + `tpm2-tools`;
  **SoftHSM2** (software PKCS#11 HSM). Both are for learning only — they give *no real*
  hardware protection.

### Key custody — Vault vs KMS vs HSM vs TPM

They share one idea — *the private key never leaves; you ask it to sign/decrypt* — but
solve different problems:

| | Key file on disk | Vault (Transit/PKI) | Cloud KMS | HSM | TPM / vTPM |
|--|------------------|---------------------|-----------|-----|------------|
| Form | File (PEM/PKCS#8) | Network service (software) | Managed network service | Dedicated hardware appliance/card | Chip on the machine / hypervisor-emulated |
| Key exportable? | Yes (anyone who reads the file) | Configurable (non-exportable by default in Transit) | No | No | No (bound to that device) |
| Scope | One process | Many services, shared | Many services, shared | Many services, shared | **One host** |
| Root of trust | Filesystem permissions | Software + unseal key (can be sealed by KMS/HSM) | Provider's HSMs | Tamper-resistant hardware | Hardware chip (vTPM: hypervisor) |
| Unique strengths | Simplicity | Policies, audit, rotation, CA, encryption-as-a-service | Fully managed, IAM integration | Certified (FIPS 140-2/3), high throughput | Measured boot, sealing to platform state, **device attestation** |
| Typical use | Dev only | Central key management for apps | Same, in a cloud | CA root keys, payments, regulated signing | Proving *which machine* this is; protecting the host's own identity key |

Conclusion for this project: **Vault is the central key manager (Phase 9)**, while a
**TPM is complementary** — it anchors each host's identity, which a CA (step-ca, SPIRE,
Vault) can then use to issue short-lived service certs (Phase 12).
Main lab limitation: Docker on macOS has no TPM access (Macs have a Secure Enclave, not a
TPM), and a real vTPM needs a VM — hence swtpm as an emulator.

### Code layout (shared, reusable → `pkg/`)

Existing packages are marked with ✅; the rest are planned.

```
pkg/security/
  pki/           # ✅ issue root/intermediate CAs, server/client leaves and self-signed
                 #    server certificates; PEM encoding
  devcerts/      # ✅ write ca.crt, server.crt and server.key: a dev root + server chain
                 #    (WriteChain) or a self-signed certificate to pin (WriteSelfSigned)
  tlsconfig/     # ✅ server and client *tls.Config from PEM files, TLS 1.3, hot reload
                 #    planned: mTLS configs, CertPool helpers
  signing/       # Signer / Verifier interfaces (Ed25519/ECDSA, x509-chain-aware verifier)
    jose/        #   JWS implementation
    cms/         #   CMS SignedData implementation
  envelope/      # envelope encryption (DEK AES-GCM + KEK via ECDH/RSA-OAEP/KMS)
    jose/        #   JWE implementation
    cms/         #   CMS EnvelopedData / AuthEnvelopedData implementation
  jwt/           # JWT validation middleware helpers + JWKS cache
```

Related HTTP building blocks live in `pkg/http` (`server.Run`, `middleware.HSTS`).

Unit tests generate ephemeral CAs in memory (no files, no network) per `pkg/` rules;
integration tests under `pkg/security/test/integration` and
`app/inventory/test/integration/{bc}` hit real TLS-enabled MySQL / Redis / Kafka containers.

---

## 3. Phased learning plan

Each phase = **Attack demo** (see the problem) → **Fix** (TDD) → **Break it on purpose**
(expired cert, wrong CA, wrong SAN, revoked cert) → **Retrospective notes**.

### Phase 1 — Crypto primitives playground (`pkg/security/pki`)
- Ed25519 / ECDSA / RSA sign & verify and AES-GCM are deferred to Phases 6 and 7, where
  they get real production code (`signing`, `envelope`) instead of stdlib-only tests.
- Build a root CA → intermediate → leaf in Go (`x509.CreateCertificate`), verify the chain
  with `x509.Certificate.Verify` and a `CertPool`.
- Server (`ServerAuth` + DNS SANs) and client (`ClientAuth`) leaves; wrong `ExtKeyUsage`
  is asserted in the unit tests (`IncompatibleUsage`).
- Chain-verification failures (wrong root, expired leaf, missing intermediate, wrong
  DNS SAN) are **not** tested here — they would only exercise Go's `x509.Verify`. They
  are reproduced through real TLS handshakes in Phases 2 and 4a (see below).
- **Learn:** what a certificate actually contains and why chain validation fails.

### Phase 2 — HTTPS for the REST API (hop 1, server auth)
- Attack: `tcpdump` on `:8088` shows `POST /cars` body (VIN) in clear.
- Fix: `pkg/security/tlsconfig` server config, wired into the three server libraries
  (**net/http → gin → goa**). All three share one runner
  (`pkg/http/server.Run`, graceful shutdown) and one `tls.Config`, enabled with the
  `--secure` flag of the rest-api.
- Dev certificates: `app/inventory/cmd/devcerts` writes `ca.crt`, `server.crt` (leaf +
  intermediate) and `server.key` once (`make dev-certs`); services only read them. With
  `--secure` and missing files the server **fails fast** — never falls back to plain HTTP
  (silent downgrade). The secure run targets depend on the files, so they are generated
  only when missing or when the source changes, and the root stays stable for clients.
- **Certificate sources, built and wired, not just compared.** Services only read three
  PEM files through `tlsconfig`: `ca.crt` (what clients trust), `server.crt` (leaf +
  intermediates) and `server.key`. Who produces them is interchangeable, so each source
  below writes the same files to `app/inventory/certs` and is verified by running the
  rest-api with `--secure` and calling it (curl, `tlsconfig.NewClient`). No service code
  changes when switching sources.
  1. **chain (`devcerts.WriteChain`, the default)** — a private PKI built in Go with `pki`, offline and in one
     shot: self-signed root → intermediate → server leaf. Only the *root* is
     self-signed (every root is); the server certificate is not. The CA keys live only
     in memory and are discarded, so it can't renew under the same root.
  2. **Self-signed server certificate (pinning)** — the leaf is its own issuer and the
     client trusts that exact certificate (`ca.crt` = the leaf). Built in `pki` with
     `CA:FALSE` and no `keyCertSign` (OpenSSL's default `CA:TRUE` would let the server
     key sign certificates for any name), exposed as `inventory-devcerts --self-signed`.
     Learn: pinning works for one relationship, but every renewal means redistributing
     the certificate to every client.
  3. **mkcert** — a locally-trusted development CA: root + key on the developer machine
     (isolated `CAROOT` in `app/inventory/.mkcert/`, outside `certs/` so regenerating keeps
     the CA), optionally installed in the OS and browser trust
     stores with `mkcert -install`. A Makefile target writes the same files. Learn: with
     the root installed, curl, Postman and browsers work without `--cacert`, and
     `tlsconfig.NewClient("")` (system roots) accepts it; the flip side is that a leaked
     `rootCA-key.pem` (10 years, no name constraints) can impersonate any site on that
     machine.
  4. **step-ca** — an online private CA in docker-compose. `step ca certificate` writes
     the same files (its keys are SEC1 `EC PRIVATE KEY`, which `tlsconfig` must accept);
     leaves are short-lived (24 h) and `step ca renew --daemon --exec` sends `SIGHUP` to
     the rest-api, so the hot reload is used for real. Renewal keeps the root, so
     clients don't change. Learn: a CA as a running service, and short lifetimes that
     force automation. Phase 3 extends it to every component.
  - Switching: a single Makefile target selecting the source,
    `make dev-certs CERTS_SOURCE=chain|self-signed|mkcert|step-ca` (default `chain`),
    recorded in [ADR 0016](../adr/0016-certificate-sources-share-one-file-contract.md)
    together with the shared file contract. Code changes (`pki`, `devcerts`,
    `tlsconfig`) follow the TDD workflow; Makefile targets and compose services are
    verified manually.
- **Public CA certificate — theoretical only** (no public domain available):
  - *Theory:* how a real issuance would work — ACME account, order, domain-control
    challenge (HTTP-01 / TLS-ALPN-01 / DNS-01), CSR, issued chain, 90-day validity and
    automatic renewal; staging vs production; why `curl` would then work **without**
    `--cacert` (root already in the OS trust store); why a public CA refuses
    `localhost`, `broker` or private IPs.
  - *Hands-on substitutes (no domain needed):*
    1. **Pebble** (Let's Encrypt's ACME test server) in docker-compose + a local
       challenge responder: run the full ACME flow with `autocert`/`lego` against it.
       Its root is random per run and *not* trusted → observe the failure, then trust
       it explicitly — exactly the public-vs-private trust lesson.
    2. **step-ca ACME provisioner**: the same ACME client code issuing from our
       private CA (bridges into Phase 3).
    3. **Inspect real public certs** of existing sites: `openssl s_client -showcerts
       -connect github.com:443`, chain up to an OS-trusted root, SANs, validity, OCSP
       stapling, and their entries in Certificate Transparency logs (crt.sh).
    4. Compare Go's `x509.SystemCertPool()` (public roots) vs a custom `CertPool`
       (private root) when verifying those chains.
- HSTS (`pkg/http/middleware.HSTS`, only over TLS, `--hsts-max-age`), TLS 1.3 minimum
  (internal services only, no legacy clients), cert hot reload via `GetCertificate`
  triggered by `SIGHUP`.
- Handshake failure tests (exercising `tlsconfig`): client trusting another root
  (`x509.UnknownAuthorityError`), server not sending its intermediate (same error →
  always serve the full chain), expired server cert (`CertificateInvalidError{Expired}`),
  dialling a host not in the SANs (`x509.HostnameError`), TLS 1.2-only client
  (`protocol version not supported`).
- **Learn:** one server cert is enough when clients already trust its issuer; public vs
  private trust is about *who ships the root*, not about the crypto.

Progress:
- [x] PEM encoding in `pki` (certificate chain, PKCS#8 private key)
- [x] `tlsconfig.NewServer` (TLS 1.3 minimum) + handshake failure integration tests
- [x] `devcerts` library + `inventory-devcerts` command + `make dev-certs`
- [x] `--secure` on the rest-api for net/http, gin and goa, failing fast without certificates
- [x] Graceful shutdown shared by the three libraries (`pkg/http/server.Run`)
- [x] HSTS middleware (`--hsts-max-age`, default 5m)
- [x] Certificate hot reload (`Server.Reload`, `Server.ReloadOn`, `SIGHUP` in the rest-api)
- [x] Attack demo with `tcpdump` recorded in the phase notes
- [x] Inspect real public certificates; `x509.SystemCertPool()` vs custom `CertPool` (`tlsconfig.NewClient`)
- [ ] Certificate sources, all writing the same files to `app/inventory/certs`:
  - [x] Document what `pki` and `devcerts` build today (private PKI, self-signed root only)
  - [x] Self-signed server certificate in `pki` (`NewSelfSignedServerCert`, `CA:FALSE`) +
    TLS tests: pinned by the client, and a certificate forged with its key is rejected
  - [x] Self-signed output in `devcerts` (`WriteSelfSigned`) + `inventory-devcerts --self-signed`
  - [x] mkcert (Makefile target, isolated `CAROOT`, optional `mkcert -install`)
  - [ ] step-ca in docker-compose + issuance target + renewal daemon sending `SIGHUP`
  - [x] `tlsconfig` accepts SEC1 keys (step-ca) — test
  - [x] Source selection (`make dev-certs CERTS_SOURCE=chain|self-signed`) + ADR 0016 + how-to
  - [ ] Add `step-ca` to `CERTS_SOURCE` (`mkcert` added)
- [ ] Optional: Pebble ACME flow

### Phase 3 — Private CA with step-ca + short-lived certs
- Starting from the step-ca service and the rest-api renewal added in Phase 2, issue
  certs for every other component (`message-relay`, `domain-event-consumer`, `broker`,
  `mysql`, `redis`) and automate their renewal.
- Reject on reload a certificate that doesn't chain to the expected step-ca root
  (`tlsconfig` only checks expiry today, see ADR 0006).
- **Compatibility:** non-breaking if the expected root is an optional flag; requiring it
  with `--secure` would break existing run commands.
- **Learn:** why a CA replaces N×N pinning; short-lived certs as revocation strategy.

### Phase 4 — Client authentication on the REST API (hop 1): mTLS → JWT → both
- Attack: anyone can `POST /cars`.
- Built incrementally, same server-library order (net/http → gin → goa):
  - **4a — mTLS (who is the calling workload/channel):**
    `tls.RequireAndVerifyClientCert` with a **trust list** of client-issuing CAs; map
    client cert subject/SAN (or SPIFFE ID) → authorisation (e.g. only `fleet-admin`
    may create cars). Federation scenario: add a "partner" CA to the trust list,
    scoped to read-only routes via `GetConfigForClient` / per-route checks.
    Handshake failure tests: client cert from an untrusted CA, expired client cert,
    server cert presented as a client cert (`IncompatibleUsage`).
  - **4b — JWT bearer tokens (who is the caller/user and what may they do):**
    tokens signed by a local IdP (**Keycloak** in docker-compose), validated via
    JWKS (asymmetric signature, key rotation via `kid`); scopes/roles → route authz.
    Attack: replay a stolen token from another client → it works.
  - **4c — Both combined:** mTLS authenticates the client application, JWT the
    principal; then **certificate-bound access tokens** (RFC 8705, `cnf.x5t#S256`
    claim) so a stolen JWT is useless without the client's private key → replay
    attack from 4b now fails.
- **Compatibility:** requiring a client certificate or a token breaks every existing
  client, and 401/403 are new responses. Opt-in flags (client auth and token validation
  off by default); required in `v3.0.0`.
- **Learn:** when a trust list (multiple roots) is truly needed; what mTLS and JWT each
  prove; why binding tokens to certificates closes the gap between them.

### Phase 5 — Kafka transport security (hops 5, 6, 7)
- Prerequisite — **migrate the dev broker from ZooKeeper to KRaft** (infra-only step,
  before any TLS): bump the image to a KRaft-capable recent version (e.g.
  `confluentinc/cp-kafka` 7.6+ or 8.x), combined broker+controller mode with a
  `CONTROLLER` listener, `CLUSTER_ID`, remove the `zookeeper` service and its volumes,
  reset `broker-data`; verify `kafka-setup`, relay, consumer and integration tests still
  pass. ZooKeeper TLS (`zookeeper.ssl.*`, `zookeeper.set.acl`, SASL to ZK) is covered
  **only in theory** as the legacy setup.
- Attack: with `kcat` produce a fake `CarCreated` to `inventory-vehicles-car` → the
  consumer happily projects it. Consume the topic from an unauthorised client.
- Fix:
  1. Broker `SSL` listener (server auth) → sarama `Net.TLS`, librdkafka `ssl.*`.
  2. mTLS (`ssl.client.auth=required`) with per-service client certs.
  3. ACLs (KRaft `StandardAuthorizer`): only `message-relay` principal may `WRITE`;
     only the consumer group may `READ`.
  4. Controller listener + inter-broker TLS (same step-ca-issued certs).
  5. Compare with `SASL_SSL` (SCRAM / OAUTHBEARER).
- Integration tests against a TLS-enabled broker.
- **Compatibility:** the KRaft migration only changes dev infrastructure (`broker-data`
  is reset). Relay and consumer TLS settings are new, optional config keys; the
  plaintext listener stays next to the SSL one so external Kafka clients keep working,
  and is removed in `v3.0.0`.
- **Learn:** the broker is an intermediary; client certs give identity → ACLs give authz.

### Phase 6 — End-to-end event integrity: signing events (hop E)
- Attack: edit a row in `outbox` (or the binlog-relayed message) → altered event reaches
  consumer even with Phase 5 TLS in place.
- Fix: sign the canonical event (payload + event type + aggregate id + timestamp) in the
  command side **before** writing to the outbox (`pkg/domain/event` publisher); store the
  signature and signer key id/cert in the existing `KafkaHeaderKeys/KafkaHeaderValues`;
  consumer verifies against a **trust list of authorised signers** per event type.
- Variants to compare (same `Signer`/`Verifier` interfaces, swappable implementations):
  1. HMAC (shared secret) — shows why symmetric doesn't scale / no non-repudiation.
  2. Ed25519 raw key — shows the "whose key is this?" problem.
  3. **JWS** (JOSE, **default**) — signer identified by `kid` (key-centric), optional `x5c` chain;
     verifier resolves keys via a JWKS.
  4. **CMS SignedData** (detached, **learning variant**) — signer identified by its X.509 cert
     (issuer + serial / SKI), chain embedded in the envelope, signed attributes
     (content-type, message-digest, signing-time), optional RFC 3161 timestamp.
     Stored base64-encoded in the Kafka header (outbox header values are strings).
     Cross-verify with `openssl cms -verify`.
- Key rotation: JWS `kid` vs CMS new cert from the same CA (no verifier change needed
  while the CA stays in the trust list).
- Long-term validity drill (CMS only): sign, let the signer cert expire, show that a
  trusted timestamp still proves the event was signed while the cert was valid.
- **Compatibility:** adding signature headers is non-breaking; rejecting unsigned events
  would drop the backlog already in the outbox and topic and any third-party producer.
  Verification mode `off|warn|enforce`, `warn` by default; `enforce` in `v3.0.0`.
- **Learn:** TLS ≠ message integrity; asymmetric signatures give non-repudiation; why the
  verifier needs a trust list rather than a single key.

### Phase 7 — Confidentiality of sensitive fields: envelope encryption (hop E)
- Scenario: VIN considered sensitive; Kafka admins and DBAs must not read it.
- Fix: per-message random DEK (AES-256-GCM) encrypts payload; DEK wrapped with the
  consumer's public key (X25519 ECDH + HKDF or RSA-OAEP) or with Vault Transit / KMS.
  Encrypt-then-sign vs sign-then-encrypt discussion.
- Variants to compare:
  1. **Hand-rolled envelope** (AES-GCM + wrapped DEK) — to understand the mechanics.
  2. **JWE** (**default**) — `alg` (key wrapping: `ECDH-ES+A256KW`, `RSA-OAEP-256`) + `enc`
     (`A256GCM`); multiple recipients via JSON serialization.
  3. **CMS EnvelopedData / AuthEnvelopedData** (**learning variant**) — one `RecipientInfo` per recipient
     certificate (KeyTransRecipientInfo for RSA, KeyAgreeRecipientInfo for ECDH);
     add a second consumer (e.g. an audit service) as an extra recipient without
     re-encrypting the payload. Cross-check with `openssl cms -decrypt`.
- Nesting: CMS SignedData inside EnvelopedData (sign-then-encrypt, S/MIME style) vs
  JWS inside JWE.
- **Compatibility:** the only phase that can't simply be opt-in: an encrypted payload on
  the current event type breaks every consumer and changes the outbox content. Publish
  the encrypted event as a new event version or topic next to the current one (minor), or
  bring `v3.0.0` forward.
- **Learn:** symmetric for bulk data, asymmetric for key distribution; KMS as KEK holder;
  certificate-addressed recipients (CMS) vs key-addressed recipients (JOSE).

### JOSE vs CMS — what we expect to conclude

| Aspect | JOSE (JWS/JWE) | CMS (SignedData/EnvelopedData) |
|--------|----------------|--------------------------------|
| Encoding | JSON / base64url, human-inspectable | ASN.1 DER, binary (base64 for transport) |
| Identity model | Key-centric (`kid`, JWKS); certs optional (`x5c`) | Certificate-centric (issuer+serial / SKI); chain embedded |
| Go support | Mature libs (`go-jose`, `jwx`) | No stdlib; fewer libs, algorithm coverage varies |
| Multiple recipients | JWE JSON serialization | Native `RecipientInfos` |
| Long-term signatures | No standard timestamping | RFC 3161 timestamps, countersignatures |
| Typical ecosystem | Web, OAuth/OIDC, microservices, APIs | S/MIME, code signing, eIDAS/PAdES, PKI-heavy & regulated domains, Java/BouncyCastle interop |
| Best fit here when… | Consumers are web/JSON-native and keys come from an IdP/JWKS | Parties already run a PKI and need auditability / legal-grade signatures |

### Phase 8 — Data stores over TLS (hops 2, 3, 4, 8)
- MySQL: `require_secure_transport`, `mysql.RegisterTLSConfig` in `pkg/database/gorm`,
  `canal.Config.TLSConfig` in the binlog source, `REQUIRE X509` users (cert-based login).
- Redis: TLS port + ACL user for the relay state store.
- **Compatibility:** configs without TLS or with password-only users stop connecting
  once the server requires TLS / X.509. TLS keys are optional in the YAML files and the
  servers keep accepting the current connections; required in `v3.0.0`.
- **Learn:** validating server identity for infrastructure, cert-based DB auth.

### Phase 9 — Secrets & key management (S)
- Move passwords and private keys out of YAML: Vault KV / env injection; Vault PKI for
  issuance; Vault Transit for signing (Phase 6) and KEK (Phase 7) so private keys never
  leave the vault.
- Design `pkg/security/signing` around `crypto.Signer` so the key backend (file, Vault
  Transit, PKCS#11/SoftHSM, TPM) is swappable without touching callers.
- **Compatibility:** removing `dbPassword` and similar keys breaks existing config files.
  They stay as a deprecated fallback when no secret store is configured; removed in
  `v3.0.0`.
- **Learn:** key custody, least privilege, audit, rotation.

### Phase 10 — Lifecycle & failure drills
- Expire a cert in prod-like setup and observe failures across components.
- Revoke a client cert (CRL / OCSP vs waiting for short-lived expiry).
- Rotate the intermediate CA, then the root (trust list with old + new roots).
- Compromised signer key: remove from trust list, re-sign / reject backlog.
- Observability: expose cert expiry metrics, log TLS handshake failures.

### Optional Phase 11 — Workload identity (SPIFFE/SPIRE)
- Replace hand-issued service certs with SPIFFE SVIDs; authorise by SPIFFE ID.
- **Compatibility:** rejecting certificates without a SPIFFE ID breaks the Phase 4/5
  client certificates; both identity formats are accepted until `v3.0.0`.

### Optional Phase 12 — Hardware-bound keys with a (virtual) TPM
- Setup: `swtpm` container exposing a TPM 2.0 socket; `go-tpm-tools` client.
- Attack: copy the message-relay's mTLS private key file to another machine → it can
  impersonate the relay against Kafka.
- Fix: generate the relay's key **inside the TPM** (non-exportable); use it through
  `crypto.Signer` in `tls.Config.Certificates` → the copied "key" is just a handle that
  is useless elsewhere.
- Sealing: seal a secret (e.g. Vault AppRole secret-id) to the TPM so it only unseals on
  that host / platform state (PCR policy); change PCRs → unseal fails.
- Attestation: TPM quote / Endorsement Key proving the key lives in a TPM; issue the
  service cert only after attestation (step-ca ACME `device-attest-01`, or SPIRE
  `tpm` node attestor) — compare with Phase 3 where any holder of the bootstrap token
  gets a cert.
- Contrast: same signing flow against SoftHSM2 (PKCS#11) and Vault Transit — same
  `crypto.Signer` interface, different custody guarantees.
- **Learn:** device identity vs service identity; non-exportable keys; why emulators
  (swtpm/SoftHSM) teach the API but provide no real security.

---

## 4. Deliverables per phase

- Code in `pkg/security/...` (unit tests mandatory) and wiring in `app/inventory/cmd/...`.
- Integration tests (100% coverage of impacted integration scope) where real TLS
  infrastructure is involved.
- `docker-compose` changes + `Makefile` targets (e.g. `make certs`, `make certs-rotate`).
- A short `docs/security/phase-N-<topic>.md` learning note: attack, fix, failure modes observed.

## 5. Open questions to decide before Phase 2

1. ~~Which REST server library to harden first?~~ **Decided:** net/http → gin → goa.
2. ~~Private CA tool?~~ **Decided:** `step-ca` (Vault PKI/Transit still used in Phase 9).
3. ~~ZooKeeper or KRaft?~~ **Decided:** migrate to KRaft before Phase 5 (ZooKeeper is
   removed in Kafka 4.0; fewer components/config domains to secure). ZooKeeper TLS is
   theory only.
4. ~~Client auth on REST?~~ **Decided:** incremental — mTLS (4a) → JWT (4b) → both
   combined with certificate-bound tokens (4c).
5. ~~Default message envelope format?~~ **Decided:** JOSE (JWS/JWE) is the default;
   CMS is implemented as the learning variant in Phases 6–7.
6. ~~Do we have a domain available for the optional Let's Encrypt step in Phase 2?~~
   **Decided:** no domain → public CA issuance is theoretical; practised locally with
   Pebble / step-ca ACME and by inspecting existing public certificates.
7. ~~How to switch between certificate sources?~~ **Decided:** one target,
   `make dev-certs CERTS_SOURCE=chain|self-signed|mkcert|step-ca`; no more sources are
   planned ([ADR 0016](../adr/0016-certificate-sources-share-one-file-contract.md)).
8. ~~How to version the phases?~~ **Decided:** `v2.0.0` when Phase 2 is finished, one
   minor per later phase with opt-in security, secure defaults in `v3.0.0`
   ([ADR 0017](../adr/0017-versioning-public-api-and-release-per-phase.md)).
