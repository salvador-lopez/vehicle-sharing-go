# Generate the OpenAPI 3 docs

## Goa (design-first)

```bash
go install goa.design/goa/v3/cmd/goa@latest
export PATH="$PATH:$(go env GOPATH)/bin"
goa version
```

From the project root (or `make goa-gen-vehicle` from `app/inventory`):

```bash
make goa-gen
```

It generates `app/inventory/internal/vehicle/handler/goa/gen` (gitignored), including the
OpenAPI files, from the design in `internal/vehicle/handler/goa/design`. The unit and
integration test targets run it automatically.

## net/http and Gin (swag annotations)

We need swag v2: the latest stable 1.x doesn't generate OpenAPI 3.

```bash
go install github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc4
export PATH="$PATH:$(go env GOPATH)/bin"
swag --version
```

From the project root (or `make swaggo-gen-vehicle PKG_DIR=...` from `app/inventory`):

```bash
make swaggo-gen
```

It generates `app/inventory/internal/vehicle/handler/swago-annotations/docs`
(gitignored) from the annotations in `internal/vehicle/handler/swago-annotations`.
