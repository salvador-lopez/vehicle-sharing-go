//go:build unit

package devcerts_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/devcerts"
)

func TestParseDNSNames(t *testing.T) {
	dnsNames := devcerts.ParseDNSNames("localhost,inventory-api.vehicle-sharing.local")

	require.Equal(t, []string{"localhost", "inventory-api.vehicle-sharing.local"}, dnsNames)
}
