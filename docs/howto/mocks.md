# Generate mocks

Unit tests use [gomock](https://github.com/golang/mock). Mocks are generated with
`go generate` and **never committed** (`*_mock.go` is gitignored).

```bash
go install github.com/golang/mock/mockgen@v1.6.0
export PATH="$PATH:$(go env GOPATH)/bin"
```

| Command | Where | Effect |
|---------|-------|--------|
| `make mock-gen` | project root | Generates the mocks of `app/inventory` and `pkg` |
| `make mock-gen` | `app/inventory` | Inventory mocks (runs `goa-gen-vehicle` first) |
| `make mock-gen-with-pkg` | `app/inventory` | Inventory and `pkg` mocks |
| `make mock-clean` | `app/inventory` | Deletes the inventory and `pkg` mocks |

The `unit-test` and `integration-test` targets generate the mocks they need.

Conventions:
- The `//go:generate mockgen ...` directive sits next to the interface it mocks.
- Mocks of external interfaces (e.g. `crypto.Signer`) are declared in a `generate.go`
  file of the package that uses them.
