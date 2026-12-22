//go:build unit

package jsonschematest_test

import (
	"runtime"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/testing/jsonschematest"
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

// spyT records failures. FailNow stops the calling goroutine, like testing.T does.
type spyT struct {
	failed bool
}

func (s *spyT) Helper() {}

func (s *spyT) Errorf(string, ...any) { s.failed = true }

func (s *spyT) FailNow() {
	s.failed = true
	runtime.Goexit()
}

func runRequireMatchesSchema(fsys fstest.MapFS, name string, body string) *spyT {
	spy := &spyT{}
	var wg sync.WaitGroup
	wg.Go(func() {
		jsonschematest.RequireMatchesSchema(spy, fsys, name, []byte(body))
	})
	wg.Wait()

	return spy
}

func TestRequireMatchesSchema(t *testing.T) {
	fsys := fstest.MapFS{"car.schema.json": {Data: []byte(carSchema)}}

	tests := []struct {
		name       string
		body       string
		wantFailed bool
	}{
		{name: "valid body passes", body: `{"model": "Jazz"}`},
		{name: "additional property fails", body: `{"datamodel": "Jazz"}`, wantFailed: true},
		{name: "invalid date-time format fails", body: `{"createdAt": "2026-01-02 03:04:05 +0000 UTC"}`, wantFailed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := runRequireMatchesSchema(fsys, "car.schema.json", tt.body)

			require.Equal(t, tt.wantFailed, spy.failed)
		})
	}
}
