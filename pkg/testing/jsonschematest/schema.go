// Package jsonschematest validates JSON documents against JSON Schemas in tests.
package jsonschematest

import (
	"bytes"
	"fmt"
	"io/fs"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
)

// validate returns an error when body does not validate against the schema stored as
// name in fsys. Formats such as date-time and uuid are asserted.
func validate(fsys fs.FS, name string, body []byte) error {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("read schema %s: %w", name, err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("parse schema %s: %w", name, err)
	}

	c := jsonschema.NewCompiler()
	// Draft 2020-12 only annotates formats by default; contracts must enforce them.
	c.AssertFormat()
	if err := c.AddResource(name, doc); err != nil {
		return fmt.Errorf("add schema %s: %w", name, err)
	}
	sch, err := c.Compile(name)
	if err != nil {
		return fmt.Errorf("compile schema %s: %w", name, err)
	}

	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("parse body: %w", err)
	}
	if err := sch.Validate(inst); err != nil {
		return fmt.Errorf("validate body against %s: %w", name, err)
	}
	return nil
}

// RequireMatchesSchema fails the test when body does not validate against the schema
// stored as name in fsys. Formats such as date-time and uuid are asserted.
func RequireMatchesSchema(t require.TestingT, fsys fs.FS, name string, body []byte) {
	if h, ok := t.(interface{ Helper() }); ok {
		h.Helper()
	}
	require.NoError(t, validate(fsys, name, body))
}
