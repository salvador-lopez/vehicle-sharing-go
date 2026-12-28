# Phase 2 — HTTPS for the REST API (hop 1, server auth)

Status: 🚧 in progress. Plan and remaining items:
[plan.md § Phase 2](plan.md#phase-2--https-for-the-rest-api-hop-1-server-auth).
How to run it: [howto/https-dev-certificates.md](../howto/https-dev-certificates.md).

## What we built

| Piece | Where | What it does |
|-------|-------|--------------|
| PEM encoding | `pkg/security/pki` | `EncodeCertificatesPEM` (leaf first, then intermediates), `EncodePrivateKeyPEM` (PKCS#8) |
| Self-signed server certificate | `pki.NewSelfSignedServerCert` | Signed with its own key, for clients that pin it; `CA:FALSE`, so its key can't issue certificates for other names |
| Dev certificates | `pkg/security/devcerts`, `app/inventory/cmd/devcerts`, `make dev-certs` | Writes `ca.crt`, `server.crt`, `server.key` (0600). `WriteChain`: root (365d) → intermediate (180d) → server (90d). `WriteSelfSigned` (`--self-signed`): a self-signed server certificate (90d), also written as `ca.crt` for clients to pin |
| Source selection | `make dev-certs CERTS_SOURCE=chain\|self-signed\|mkcert` | Same files whatever the source; regenerated only when missing or when the source changes ([ADR 0016](../adr/0016-certificate-sources-share-one-file-contract.md)) |
| mkcert source | `app/inventory/Makefile` (`CERTS_SOURCE=mkcert`, `mkcert-install`, `mkcert-uninstall`) | mkcert's CA in `app/inventory/.mkcert/` (kept when `certs/` is regenerated) issues the server certificate; optionally trusted by the OS and browsers |
| TLS server config | `pkg/security/tlsconfig` | `NewServer(certFile, keyFile)`: TLS 1.3 minimum, certificate served through `GetCertificate`; the key may be PKCS#8 (`pki`) or SEC1 `EC PRIVATE KEY` (step-ca) |
| TLS client config | `tlsconfig.NewClient(caFile)` | TLS 1.3 minimum; system roots without `caFile`, only the private root with it ([ADR 0015](../adr/0015-private-root-replaces-system-roots.md)) |
| Hot reload | `tlsconfig.Server.Reload`, `ReloadOn` | Swaps the certificate atomically; a failed reload (key mismatch, expired certificate) keeps the current one |
| Graceful shutdown | `pkg/http/server.Run` | Shared by net/http, gin and goa |
| HSTS | `pkg/http/middleware.HSTS` | `Strict-Transport-Security` only over TLS |
| Wiring | `app/inventory/cmd/vehicle/rest-api/cmd/server.go` | `--secure`, `--tls-cert`, `--tls-key`, `--hsts-max-age`; `SIGHUP` reloads the certificate |

### What `pki` and `devcerts` build: a private PKI, not a self-signed certificate

`devcerts.WriteChain` uses `pki` to build a small private PKI in memory, in one shot:

```mermaid
flowchart LR
    root["Root CA<br/>self-signed · CA:TRUE<br/>365 days"]
    inter["Intermediate CA<br/>CA:TRUE · 180 days"]
    leaf["Server leaf<br/>CA:FALSE · serverAuth<br/>90 days"]
    root -- signs --> inter -- signs --> leaf
```

- Only the **root** is self-signed, as every root is. Clients trust the root (`ca.crt`),
  and the server sends its leaf plus the intermediate (`server.crt`).
- With a **self-signed server certificate** the leaf is its own issuer and clients trust
  that exact certificate (pinning). `pki.NewSelfSignedServerCert` builds it and
  `devcerts.WriteSelfSigned` writes it (see below).
- The keys of both CAs live only in memory and are discarded after writing the files:
  nothing can issue another certificate under the same root, so a renewal needs a new
  root and every client has to trust the new `ca.crt`.
- All keys are ECDSA P-256 with random 128-bit serials; `pki` rejects an empty common
  name, a non-positive validity and a certificate that would outlive its issuer.

### Pinning a self-signed certificate: every renewal reaches every client

With `make dev-certs CERTS_SOURCE=self-signed`, `server.crt` and `ca.crt` are the same
certificate: `CN=inventory-api`, issuer itself, `CA:FALSE`, only `digitalSignature`. The
server sends just that one certificate, and `openssl verify -CAfile certs/ca.crt` accepts
it because the client trusts that exact certificate, not an issuer.

We ran the gin rest-api with `--secure` on it:

| Step | Result |
|------|--------|
| `curl --cacert certs/ca.crt` | Handshake OK |
| `curl` without `--cacert` | Fails, exit 60: not in the OS trust store |
| New self-signed certificate + `SIGHUP` to the running server | `reloaded TLS certificate` |
| `curl` with the **old** `ca.crt` | Fails, exit 60 |
| `curl` with the **new** `ca.crt` | Handshake OK |

Renewing a pinned certificate is the same as replacing a root: every client has to get
the new file. With `chain` that only happens when the root changes. With step-ca
(still to do), renewal keeps the root, so clients don't change at all.

### Who keeps the CA key: renewal vs blast radius

A CA has two halves. The **certificate** is public: clients use it to *verify*, and
`ca.crt` is always a certificate. The **private key** *signs* new certificates, and where
it lives is what really separates the sources.

With `mkcert`, `certs/ca.crt` is a plain copy of `.mkcert/rootCA.pem`, the same
certificate, copied so every source writes the same files
([ADR 0016](../adr/0016-certificate-sources-share-one-file-contract.md)). What `.mkcert/`
adds is `rootCA-key.pem`. mkcert is a command that runs once per certificate, so it must
keep its CA between runs; otherwise every run would create a new CA and a new `ca.crt`.
`devcerts.WriteChain` builds the CAs, issues the server certificate and writes the files
in one process, then discards the CA keys, so there is nothing left to keep.

| | `chain` (`pki`) | `mkcert` | step-ca (still to do) |
|---|---|---|---|
| CA private key | Discarded after writing the files | Kept in `.mkcert/rootCA-key.pem` | Kept inside the running CA service |
| New server certificate | Needs a new root: every client trusts a new `ca.crt` | Same root: clients keep `ca.crt` | Same root, renewed automatically |
| What a stolen copy allows | Impersonating our server until its certificate expires (`server.key`) | Issuing a certificate for **any** name with `rootCA-key.pem`, trusted by this machine after `mkcert-install` (10 years, no name constraints) | Asking the CA for certificates, as far as its provisioners allow |

Discarding the key is the safest option but makes renewal visible to every client.
Keeping it makes renewal invisible, at the cost of a file that is worth more than any
certificate it issues. step-ca keeps the key behind a service and an API instead of in a
file next to the code.

## Attack demo: what an eavesdropper sees

We captured the same `POST /cars` from a client container (`tools/sniffer`, see the
[how-to](../howto/https-dev-certificates.md#5-see-what-an-eavesdropper-sees)), first over
HTTP, then with `--secure`.

| What | HTTP | HTTPS (TLS 1.3) |
|------|------|-----------------|
| Request line, headers, JSON body (VIN) | Readable | Encrypted |
| Response (`409 Conflict`, error message) | Readable | Encrypted |
| Server certificate chain | — | Encrypted (sent in clear in TLS 1.2) |
| Hostname | `Host` header | SNI `localhost` in the ClientHello |
| IPs, ports, timing, record sizes | Visible | Visible |

On the HTTPS capture, `grep` finds the VIN zero times. `tshark` shows a ClientHello with
SNI `localhost` and a ServerHello choosing TLS 1.3 (`0x0304`) with
`TLS_AES_128_GCM_SHA256` (`0x1301`). Everything after that is encrypted records: the
~950-byte one is the leaf plus intermediate certificate.

The key exchange depends on the client. curl with OpenSSL 3.5+ (as in `tools/sniffer`) offers
`X25519MLKEM768`, a hybrid post-quantum key exchange, and our Go server picks it without
any code change. That makes the ClientHello ~1.5 KB instead of ~500 bytes. Older clients
get plain `X25519`.


- **TLS hides content, not metadata.** An eavesdropper still learns who talks to whom,
  when, how much, and the hostname in the SNI. Hiding the SNI needs Encrypted Client
  Hello (ECH); record sizes can still hint at which endpoint was called.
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
- **The server doesn't verify its own chain.** Reloading a certificate from another root
  succeeds; only clients that don't trust that root fail. Trust is decided by whoever
  verifies. `Reload` only adds an expiry check, which needs no configuration; checking
  the issuer is deferred to Phase 3 ([ADR 0006](../adr/0006-certificate-hot-reload-on-sighup.md)).
- **Key formats need no code.** `tls.LoadX509KeyPair` already tries PKCS#1, PKCS#8 and
  SEC1, so a SEC1 `EC PRIVATE KEY` from step-ca loads as is. `TestNewServer` loads the
  PKCS#8 key from `pki` and `TestNewServerAcceptsASEC1Key` a SEC1 one, so a change to how
  keys are loaded can't break a source silently.
- **mkcert's server certificate uses an RSA 2048 key** (PKCS#8): the TLS 1.3 handshake
  signs with RSA-PSS (`rsa_pss_rsae_sha256`), and `tlsconfig` loads it with no change.
  Why it keeps a CA on disk, and what that costs, is explained in
  [Who keeps the CA key](#who-keeps-the-ca-key-renewal-vs-blast-radius).

## Failure modes covered by tests

Integration tests in `pkg/security/test/integration/tlsconfig` run real handshakes:

| Scenario | Error |
|----------|-------|
| Client trusts another root | `x509.UnknownAuthorityError` |
| Server chain misses the intermediate | `x509.UnknownAuthorityError` |
| Server certificate expired | `x509.CertificateInvalidError` (`Expired`) |
| Hostname not in the SANs | `x509.HostnameError` |
| Client only supports TLS 1.2 | `remote error: tls: protocol version not supported` |
| Client pins a self-signed certificate; the server presents a certificate for `github.com` forged with that certificate's key | `x509.UnknownAuthorityError` (a `CA:FALSE` certificate can't vouch for other names) |
| Reload with only the certificate renewed | Keeps the current certificate |
| Reload with an expired certificate | `x509.CertificateInvalidError` (`Expired`), keeps the current certificate |

## A public certificate compared with ours

`openssl s_client -connect github.com:443 -showcerts` (December 2026, see the
[how-to](../howto/https-dev-certificates.md#6-compare-with-a-public-certificate)):

| | github.com | Our dev certificate |
|---|---|---|
| Chain sent | Leaf → Sectigo DV E36 → Sectigo Root E46 cross-signed by USERTrust | Leaf → intermediate |
| Trusted because | Sectigo Root E46 ships with the OS | `--cacert certs/ca.crt` |
| Leaf validity | ~90 days | 90 days |
| Key | ECDSA P-256 | ECDSA P-256 |
| Certificate Transparency | 2 SCTs embedded | None |
| Revocation | OCSP URL in AIA, no stapled response | None |
| Issuer download (AIA) | URL of the intermediate | None |
| Policy | `2.23.140.1.2.1` (domain validated) | None |

- **Cross-signing:** the server also sends Root E46 signed by the older USERTrust root, for
  clients that don't have E46 yet. OpenSSL and Go stop at E46 because it's already trusted.
- **Certificate Transparency:** a public CA must log every certificate before issuing it,
  and browsers require the SCTs. Anyone can search the logs (crt.sh) for certificates
  issued for their domains. A private CA has no such requirement.
- **OCSP stapling:** not sent. Public CAs are moving from OCSP to CRLs and short lifetimes,
  the same direction as our short-lived certificates in Phase 3.

### System roots vs our root

`tlsconfig.NewClient` and the integration test `TestNewClientTrust` (a saved github.com
chain, verified at a fixed date):

| Client trusts | github.com chain | Our chain |
|---------------|------------------|-----------|
| System roots (`NewClient("")`) | Accepted | Rejected |
| Our root (`NewClient("ca.crt")`) | Rejected | Accepted |

The crypto is the same in both chains; only *who ships the root* changes. With the system
roots, Go on macOS delegates verification to the OS, which reports "certificate is not
trusted" instead of `x509.UnknownAuthorityError`.

## Still to do

See the progress checklist in the [plan](plan.md#phase-2--https-for-the-rest-api-hop-1-server-auth):
the step-ca certificate source, wired to the rest-api through the same files and added
to `CERTS_SOURCE`.
