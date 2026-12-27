# Run the tests

What each kind of test covers: [architecture/testing.md](../architecture/testing.md).
Integration tests need the [infrastructure](dev-environment.md) running.

## Everything

From the project root:

```bash
make unit-test
make integration-test
```

Each target runs `pkg` first, then `app/inventory`, generating code and mocks before.

## One module

```bash
cd pkg            # or app/inventory
make unit-test
make integration-test
```

## One package, with coverage

`pkg` unit tests, from `pkg`:

```bash
CGO_ENABLED=1 go test -tags=unit -race -count=1 -cover ./security/tlsconfig
```

Integration tests measure the production package with `-coverpkg`. From `pkg`:

```bash
CGO_ENABLED=1 go test -tags=integration -race -count=1 \
  -coverpkg=./security/tlsconfig -cover ./security/test/integration/tlsconfig
```

From `app/inventory` (MySQL settings as in its `Makefile`):

```bash
export MYSQL_USER=inventory MYSQL_PASSWORD=inventory MYSQL_DATABASE=inventory_test \
       MYSQL_HOST=localhost MYSQL_PORT=3308
CGO_ENABLED=1 go test -tags=integration -race -count=1 \
  -coverpkg=./internal/vehicle/database/gorm -cover ./test/integration/vehicle/database/gorm
```

## Mutation tests

See [mutation-testing.md](mutation-testing.md): the manual check per regression case and
the Gremlins sweep (`make mutation-test`).

## GoLand

See [`.run/README.md`](../../.run/README.md) for the integration test run configurations
(per module and combined).
