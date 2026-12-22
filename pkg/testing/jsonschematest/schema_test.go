//go:build unit

package jsonschematest_test

import (
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/testing/jsonschematest"
	"vehicle-sharing-go/pkg/testing/jsonschematest/mock"
)

const carSchema = `{
	"$schema": "https://json-schema.org/draft/2020-12/schema",
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"model": { "type": "string" },
		"createdAt": { "type": "string", "format": "date-time" }
	}
}`

func TestRequireMatchesSchema(t *testing.T) {
	fsys := fstest.MapFS{
		"car.schema.json":      {Data: []byte(carSchema)},
		"not-json.schema.json": {Data: []byte(`{`)},
		"invalid.schema.json":  {Data: []byte(`{"type": 1}`)},
		"bad%zz.schema.json":   {Data: []byte(carSchema)},
	}

	tests := []struct {
		name    string
		schema  string
		body    string
		wantErr []string
	}{
		{name: "valid body", schema: "car.schema.json", body: `{"model": "Jazz"}`},
		{
			name:    "additional property",
			schema:  "car.schema.json",
			body:    `{"datamodel": "Jazz"}`,
			wantErr: []string{"validate body against car.schema.json", "additional properties 'datamodel' not allowed"},
		},
		{
			name:    "invalid date-time format",
			schema:  "car.schema.json",
			body:    `{"createdAt": "2026-01-02 03:04:05 +0000 UTC"}`,
			wantErr: []string{"validate body against car.schema.json", "is not valid date-time"},
		},
		{
			name:    "missing schema",
			schema:  "missing.schema.json",
			body:    `{}`,
			wantErr: []string{"read schema missing.schema.json", "file does not exist"},
		},
		{
			name:    "schema that is not JSON",
			schema:  "not-json.schema.json",
			body:    `{}`,
			wantErr: []string{"parse schema not-json.schema.json", "unexpected EOF"},
		},
		{
			name:    "schema name that is not a valid URL",
			schema:  "bad%zz.schema.json",
			body:    `{}`,
			wantErr: []string{"add schema bad%zz.schema.json", "invalid URL escape"},
		},
		{
			name:    "schema that does not compile",
			schema:  "invalid.schema.json",
			body:    `{}`,
			wantErr: []string{"compile schema invalid.schema.json", "is not valid against metaschema"},
		},
		{
			name:    "body that is not JSON",
			schema:  "car.schema.json",
			body:    `{`,
			wantErr: []string{"parse body", "unexpected EOF"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := mock.NewMockTestingT(gomock.NewController(t))
			var reported string
			if tt.wantErr != nil {
				mockT.EXPECT().Errorf(gomock.Any(), gomock.Any()).Do(func(format string, args ...any) {
					reported = fmt.Sprintf(format, args...)
				})
				mockT.EXPECT().FailNow()
			}

			jsonschematest.RequireMatchesSchema(mockT, fsys, tt.schema, []byte(tt.body))

			for _, want := range tt.wantErr {
				require.Contains(t, reported, want)
			}
		})
	}
}

func TestRequireMatchesSchemaWithTestingT(t *testing.T) {
	fsys := fstest.MapFS{"car.schema.json": {Data: []byte(carSchema)}}

	jsonschematest.RequireMatchesSchema(t, fsys, "car.schema.json", []byte(`{"model": "Jazz"}`))
}
