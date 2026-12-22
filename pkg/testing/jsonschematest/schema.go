// Package jsonschematest validates JSON documents against JSON Schemas in tests.
package jsonschematest

import (
	"bytes"
	"io/fs"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
)

// TestingT is the subset of testing.TB used by RequireMatchesSchema.
type TestingT interface {
	Helper()
	Errorf(format string, args ...any)
	FailNow()
}

// RequireMatchesSchema fails the test when body does not validate against the schema
// stored as name in fsys. Formats such as date-time and uuid are asserted.
func RequireMatchesSchema(t TestingT, fsys fs.FS, name string, body []byte) {
	t.Helper()

	raw, err := fs.ReadFile(fsys, name)
	require.NoError(t, err)
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	require.NoError(t, err)

	c := jsonschema.NewCompiler()
	// Draft 2020-12 only annotates formats by default; contracts must enforce them.
	c.AssertFormat()
	require.NoError(t, c.AddResource(name, doc))
	sch, err := c.Compile(name)
	require.NoError(t, err)

	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	require.NoError(t, err)
	require.NoError(t, sch.Validate(inst))
}
