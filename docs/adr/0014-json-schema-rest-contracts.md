# 0014. Hand-written JSON Schemas for REST response contracts

- Status: Accepted
- Date: 2026-12-22

## Context

Two REST response regressions went unnoticed:

- A package rename turned the `model` field into `datamodel` in all three server libraries.
- goa's `GET /cars/{id}` returned 500 because its dates weren't RFC 3339.

The handler tests compared Go values, either decoded back into the same struct or before
goa encodes them. So they never saw the field names or formats a client receives.

Options considered:

- **Inline `JSONEq`**: checks exact values, but the contract is buried in test code.
- **Golden JSON files**: the same checks, moved to files.
- **Validating against goa's generated OpenAPI**: the spec comes from the same design that
  introduced `datamodel`, so it would have passed.
- **Hand-written JSON Schemas**: they pin field names, types, required fields and formats,
  independently of the code.

## Decision

Each REST response shape has a hand-written JSON Schema (draft 2020-12) in
`app/inventory/internal/vehicle/handler/handlertest/schema`:

- `car.schema.json`: the flat shape returned by net/http and gin.
- `goa_car.schema.json`: the nested goa shape.

The schemas use `additionalProperties: false`. The handler unit tests validate real response
bodies against them with `handlertest.RequireMatchesSchema`. It embeds the schema files and
delegates to the context-independent `pkg/testing/jsonschematest`, which is backed by
[`santhosh-tekuri/jsonschema/v6`](https://github.com/santhosh-tekuri/jsonschema) and asserts
`format` (`date-time`, `uuid`). Its only export is `RequireMatchesSchema`, which is tested through a
table of passing and failing schemas and bodies, using a gomock `require.TestingT` that
captures the reported error. goa responses are produced through the generated HTTP server,
so goa's own encoding and validation run too.

## Consequences

- Renaming a field, adding an unknown one, or breaking a date format fails the handler tests.
  This was checked by temporarily reintroducing both regressions.
- Schemas check shape, not values. Values stay covered by the existing handler tests.
- An intended contract change requires editing the schema file, which makes it visible in
  review. Breaking changes need a major version.
- The schemas can be shared with API clients as documentation.
