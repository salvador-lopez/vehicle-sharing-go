//go:build unit

// Package handlertest holds helpers shared by the vehicle handler unit tests.
package handlertest

import (
	"embed"
	"testing"

	"vehicle-sharing-go/pkg/testing/jsonschematest"
)

// JSON Schemas of the REST responses. They are written by hand, independently of
// the goa design, so a change to the design cannot silently change the contract.
const (
	CarSchema    = "schema/car.schema.json"
	GoaCarSchema = "schema/goa_car.schema.json"
)

//go:embed schema/*.schema.json
var schemas embed.FS

// RequireMatchesSchema fails the test when body does not validate against the
// named vehicle REST response schema.
func RequireMatchesSchema(t testing.TB, schema string, body []byte) {
	t.Helper()
	jsonschematest.RequireMatchesSchema(t, schemas, schema, body)
}
