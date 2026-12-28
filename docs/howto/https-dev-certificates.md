# Serve the REST API over HTTPS with dev certificates

Background: [Phase 2 notes](../security/phase-2-https.md). Commands run from
`app/inventory`.

## 1. Generate the certificates

```bash
make dev-certs                            # CERTS_SOURCE=chain, the default
make dev-certs CERTS_SOURCE=self-signed   # a self-signed certificate that clients pin
make dev-certs CERTS_SOURCE=mkcert        # mkcert's CA (brew install mkcert)
```

Every source writes the same files, so the rest of this guide doesn't change
([ADR 0016](../adr/0016-certificate-sources-share-one-file-contract.md)). `certs/` is
gitignored.

| File | `chain` | `self-signed` | `mkcert` |
|------|---------|---------------|----------|
| `certs/ca.crt` (what clients trust) | Dev root CA (365 days) | The server certificate itself | mkcert's root CA (10 years) |
| `certs/server.crt` | Server leaf (90 days) + intermediate (180 days), leaf first | Self-signed server certificate (90 days) | Server leaf (825 days), issued by the root directly |
| `certs/server.key` | Server private key: ECDSA P-256, PKCS#8, mode `0600` | Same | RSA 2048, PKCS#8, mode `0600` |

The server certificate is valid for `localhost` and `inventory-api.vehicle-sharing.local`.
mkcert has no option for the subject's common name, so its certificate only carries the
names in the SANs, which is what clients check.

The files are generated only when they are missing or when `CERTS_SOURCE` changes, so
your clients keep a stable `ca.crt`. Make decides this with a marker file,
`certs/.source-<source>`: if the marker for the selected source exists, nothing is
regenerated. Make only checks the marker, not the certificate files, so deleting a single
file doesn't trigger a regeneration. To regenerate with the same source, delete the whole
`certs/` directory and run `make dev-certs` again. Any regeneration replaces `ca.crt`, so
clients have to trust the new one. For other names:

```bash
go run ./cmd/devcerts [--self-signed] --out certs --cn inventory-api --dns localhost,my-host.local
```

### mkcert: a CA kept outside `certs/`

mkcert creates its CA on first use in `app/inventory/.mkcert/` (`CAROOT`, gitignored),
not in your global mkcert folder, and reuses it afterwards. Deleting `certs/` therefore
issues a new server certificate from the **same** CA, so `ca.crt` doesn't change; delete
`.mkcert/` too to get a new CA.

To make curl, Postman and browsers trust it without `--cacert`, add it to the OS and
browser trust stores (it asks for your password; Firefox needs `brew install nss`):

```bash
make mkcert-install     # trust it
make mkcert-uninstall   # stop trusting it; run it before deleting .mkcert/
```

Once installed, anyone who gets `.mkcert/rootCA-key.pem` can issue a certificate for **any**
site (the CA has no name constraints and lasts 10 years) that this machine will trust.
Uninstall it when you no longer need it. Why `chain` needs no such folder: see
[Who keeps the CA key](../security/phase-2-https.md#who-keeps-the-ca-key-renewal-vs-blast-radius).

## 2. Run with `--secure`

```bash
make run-rest-api-gin-secure        # or -net-http-secure / -goa-secure
# or: go run ./cmd/vehicle/rest-api gin --secure [--tls-cert ... --tls-key ...]
```

Missing or invalid files stop the service; it never falls back to plain HTTP.

## 3. Call it

```bash
curl --cacert certs/ca.crt -i https://localhost:8088/api/inventory/vehicles/cars/9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41
```

- Without `--cacert`, curl fails (exit code 60): `ca.crt` isn't in the OS trust store,
  unless you ran `make mkcert-install` with the `mkcert` source.
- The response includes `Strict-Transport-Security: max-age=300` (change it with
  `--hsts-max-age`). Browsers apply it to **every port** of `localhost`, so keep it short.
- `curl --tls-max 1.2 ...` fails: the server requires TLS 1.3.
- The server logs every handshake that doesn't complete. `http: TLS handshake error ...
  EOF` means the client closed a connection before TLS started. Postman and browsers do
  this with connections they open in advance and then don't use, so it's harmless if
  the request itself succeeds (`curl` doesn't trigger it). `remote error: tls: unknown
  certificate authority` means the client doesn't trust `ca.crt`.

Inspect what the server sends:

```bash
openssl s_client -connect localhost:8088 -CAfile certs/ca.crt -showcerts </dev/null
```

## 4. Reload the certificate without restarting

Replace `certs/server.crt` and `certs/server.key` (write both, then rename them into
place), then send `SIGHUP`:

```bash
kill -HUP <rest-api pid>
```

The log shows `reloaded TLS certificate`, or `keeping the current TLS certificate: ...`
if the new files are invalid (e.g. only the certificate was replaced, or it has expired).
The server doesn't check who issued the new certificate: one from another root reloads
fine, and only clients that don't trust that root fail. Check the served
serial:

```bash
openssl s_client -connect localhost:8088 -CAfile certs/ca.crt </dev/null 2>/dev/null \
  | openssl x509 -noout -serial
```

Neither `chain` nor `self-signed` can renew without changing what clients trust: `chain`
doesn't keep the CA key, so a renewal needs a new root, and a new self-signed certificate
is a new pin. In both cases clients that keep the old `ca.crt` fail (curl exits with 60)
until they get the new one. `mkcert` keeps its CA, so deleting `certs/` and running
`make dev-certs CERTS_SOURCE=mkcert` again renews the server certificate while clients
keep the same `ca.crt`.

## 5. See what an eavesdropper sees

The sniffer container plays the attacker who can watch the network between a client and the
API. Capturing on the Mac's loopback would need `sudo`; the container captures its own
traffic to the host instead. Its image (`alpine` with `curl`, `socat`, `tcpdump` and
`tshark`, see `tools/sniffer/Dockerfile`) is built from the repository root:

```bash
make sniffer
```

### Start the sniffer

From `app/inventory`, after `make dev-certs` (if `certs/ca.crt` is missing, Docker mounts an
empty directory in its place):

```bash
docker run --rm -it --name sniffer -p 8089:8089 \
  -v "$PWD/certs/ca.crt":/ca.crt:ro vehicle-sharing-go/sniffer
```

This opens a shell in the container: use it for the capture. Open a second shell in the
same container for the client:

```bash
docker exec -it sniffer sh
```

`-p 8089:8089` is only needed to [capture Postman requests](#capture-requests-from-postman).

### Over HTTP

Start the API without `--secure` (`make run-rest-api-net-http`). In the capture shell,
print every packet on port 8088 as text:

```bash
tcpdump -i eth0 -n -s0 -A 'tcp port 8088'
```

In the client shell:

```bash
curl -X POST http://host.docker.internal:8088/api/inventory/vehicles/cars \
  -H 'Content-Type: application/json' \
  -d '{"id":"9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41","vin":"4Y1SL65848Z411439","color":"Spectral Blue"}'
```

The request line, the headers, the VIN and the response appear in clear in the capture
shell. Stop `tcpdump` with `Ctrl+C`.

### Over HTTPS

Restart the API with `--secure` (`make run-rest-api-net-http-secure`). In the capture
shell, write the packets to a file so `tshark` can analyse them afterwards:

```bash
tcpdump -i eth0 -n -s0 -w /tmp/c.pcap 'tcp port 8088'
```

In the client shell, send the same request over HTTPS:

```bash
curl --cacert /ca.crt --connect-to localhost:8088:host.docker.internal:8088 \
  -X POST https://localhost:8088/api/inventory/vehicles/cars \
  -H 'Content-Type: application/json' \
  -d '{"id":"9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41","vin":"4Y1SL65848Z411439","color":"Spectral Blue"}'
```

`--connect-to` keeps `localhost` as the hostname, so it matches the certificate SANs, while
connecting to the host through Docker.

Stop `tcpdump` with `Ctrl+C` and inspect the capture:

```bash
tcpdump -n -A -r /tmp/c.pcap                    # raw bytes: no readable request
grep -a -c 4Y1SL65848Z411439 /tmp/c.pcap        # VIN occurrences: 0
tshark -r /tmp/c.pcap -d tcp.port==8088,tls -Y tls -T fields \
  -e ip.src -e tls.handshake.type -e tls.handshake.extensions_server_name -e tls.record.length
```

Only the handshake is readable: the ClientHello (type `1`) with the SNI `localhost` and
the ServerHello (type `2`). `-d tcp.port==8088,tls` tells `tshark` to decode port 8088 as
TLS; by default it only does so for well-known ports such as 443.

### Capture requests from Postman

The container can't see requests that Postman (or any client) sends from the Mac to
`localhost:8088`. Docker Desktop runs containers in a Linux VM, and that traffic stays on
the Mac's loopback without entering the VM. `--network host` doesn't help either: it
shares the VM's network, not the Mac's.

Route the requests through the container instead. In the client shell, relay port 8089 to
the API:

```bash
socat TCP-LISTEN:8089,fork,reuseaddr TCP:host.docker.internal:8088
```

```mermaid
flowchart LR
    Postman["Postman (Mac)"] -->|"localhost:8089"| Socat["socat (sniffer container)"]
    Socat -->|"host.docker.internal:8088"| API["REST API (Mac)"]
    Tcpdump["tcpdump"] -. "captures port 8088" .- Socat
```

Start a capture in the capture shell as in the previous sections, and send the requests
from Postman to `http://localhost:8089/...` or `https://localhost:8089/...`.

- `socat` copies raw TCP bytes and doesn't decrypt anything. The TLS session is still
  between Postman and the API, so the capture shows what any router on the path would see.
- For HTTPS, add `app/inventory/certs/ca.crt` in Postman under *Settings → Certificates →
  CA Certificates*. The certificate is valid for the hostname `localhost`; the port doesn't
  matter. Turning off SSL certificate verification also works, but then Postman would
  accept an attacker's certificate too.
- If Postman uses a proxy, make sure `localhost` bypasses it.
- Without the container, Wireshark on the Mac can capture the loopback interface `lo0`
  directly.

## 6. Compare with a public certificate

```bash
openssl s_client -connect github.com:443 -servername github.com -showcerts </dev/null
```

The `Certificate chain` section lists each certificate's subject (`s:`), issuer (`i:`), key
(`a:`) and validity (`v:`); `Verify return code: 0 (ok)` means the OS trust store has the
root. Inspect the leaf's extensions:

```bash
openssl s_client -connect github.com:443 -servername github.com </dev/null 2>/dev/null \
  | openssl x509 -noout -subject -issuer -dates \
    -ext subjectAltName,authorityInfoAccess,ct_precert_scts,certificatePolicies
```

Compare them with ours (`openssl x509 -in certs/server.crt -noout -text`). To find the
certificate in the Certificate Transparency logs, search for its SHA-256 fingerprint
(`openssl x509 -noout -fingerprint -sha256`, without the colons) on
`https://crt.sh/?sha256=<fingerprint>`.
