//go:build unit

package devcerts_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/devcerts"
)

const internalDNSName = "inventory-api.vehicle-sharing.local"

func TestParseDNSNames(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		dnsNames []string
	}{
		{
			name:     "comma-separated names",
			s:        serverDNSName + "," + internalDNSName,
			dnsNames: []string{serverDNSName, internalDNSName},
		},
		{
			name:     "empty string",
			s:        "",
			dnsNames: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.dnsNames, devcerts.ParseDNSNames(tt.s))
		})
	}
}
