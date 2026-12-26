//go:build unit

package tlsconfig_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
)

const serverDNSName = "inventory-api.vehicle-sharing.local"

func newRootCA(t *testing.T, commonName string) *pki.CA {
	t.Helper()
	root, err := pki.NewRootCA(commonName, 2*time.Hour)
	require.NoError(t, err)
	return root
}

func newServerCert(t *testing.T, issuer *pki.CA) *pki.Leaf {
	t.Helper()
	server, err := issuer.NewServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	return server
}
