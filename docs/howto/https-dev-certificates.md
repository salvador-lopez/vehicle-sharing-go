# Serve the REST API over HTTPS with dev certificates

Background: [Phase 2 notes](../security/phase-2-https.md). Commands run from
`app/inventory`.

## 1. Generate the certificates

```bash
make dev-certs
```

It runs `inventory-devcerts` only when `certs/server.crt` is missing, so the root stays
stable for your clients. `certs/` is gitignored.

| File | Content |
|------|---------|
| `certs/ca.crt` | Dev root CA (365 days) — what clients trust |
| `certs/server.crt` | Server leaf (90 days) + intermediate (180 days), leaf first |
| `certs/server.key` | Server private key, PKCS#8, mode `0600` |

The server certificate is valid for `localhost` and `inventory-api.vehicle-sharing.local`.
To regenerate, delete `certs/` and run `make dev-certs` again. For other names:

```bash
go run ./cmd/devcerts --out certs --cn inventory-api --dns localhost,my-host.local
```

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

- Without `--cacert`, curl fails: the dev root isn't in the OS trust store.
- The response includes `Strict-Transport-Security: max-age=300` (change it with
  `--hsts-max-age`). Browsers apply it to **every port** of `localhost`, so keep it short.
- `curl --tls-max 1.2 ...` fails: the server requires TLS 1.3.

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
if the new files are invalid (e.g. only the certificate was replaced). Check the served
serial:

```bash
openssl s_client -connect localhost:8088 -CAfile certs/ca.crt </dev/null 2>/dev/null \
  | openssl x509 -noout -serial
```

`devcerts` doesn't keep the CA key, so it can't renew under the same root: a renewal
with `devcerts` also needs clients to use the new `ca.crt`.

## 5. See what an eavesdropper sees

Capturing on the Mac's loopback needs `sudo`. Instead, a `nicolaka/netshoot` container
acts as the client and captures its own traffic, which crosses the Docker network to the
host. Start the API without `--secure` (`make run-rest-api-net-http`), then:

```bash
docker run --rm nicolaka/netshoot:v0.13 sh -c '
tcpdump -i eth0 -n -s0 -A "tcp port 8088" & sleep 1
curl -s -X POST http://host.docker.internal:8088/api/inventory/vehicles/cars \
  -H "Content-Type: application/json" \
  -d "{\"id\":\"9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41\",\"vin\":\"4Y1SL65848Z411439\",\"color\":\"Spectral Blue\"}"
sleep 1; kill %1'
```

The request, the VIN and the response are printed in clear. Restart the API with
`--secure` and capture the same request over HTTPS:

```bash
docker run --rm -v "$PWD/certs/ca.crt":/ca.crt:ro nicolaka/netshoot:v0.13 sh -c '
tcpdump -i eth0 -n -s0 -w /tmp/c.pcap "tcp port 8088" 2>/dev/null & sleep 1
curl -s --cacert /ca.crt --connect-to localhost:8088:host.docker.internal:8088 \
  -X POST https://localhost:8088/api/inventory/vehicles/cars \
  -H "Content-Type: application/json" \
  -d "{\"id\":\"9a3d6c2e-3f1b-4b6e-9d8a-0f2c1e5b7a41\",\"vin\":\"4Y1SL65848Z411439\",\"color\":\"Spectral Blue\"}"
sleep 1; kill %1; sleep 1
echo "VIN occurrences: $(grep -a -c 4Y1SL65848Z411439 /tmp/c.pcap)"
tshark -r /tmp/c.pcap -d tcp.port==8088,tls -Y tls -T fields \
  -e ip.src -e tls.handshake.type -e tls.handshake.extensions_server_name -e tls.record.length'
```

- `--connect-to` keeps `localhost` as the hostname, so it matches the certificate SANs
  while connecting to the host through Docker.
- `-d tcp.port==8088,tls` tells `tshark` to decode port 8088 as TLS; by default it only
  does so for well-known ports such as 443.
