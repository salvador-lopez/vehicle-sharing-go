//go:build unit

package pki_test

import (
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
)

func TestEncodeCertificatesPEM(t *testing.T) {
	_, intermediate := newChain(t)
	server, err := intermediate.NewServerCert(serverCommonName, []string{serverDNSName}, validity)
	require.NoError(t, err)

	encoded := pki.EncodeCertificatesPEM(server.Certificate, intermediate.Certificate)

	var decoded []*x509.Certificate
	for block, rest := pem.Decode(encoded); block != nil; block, rest = pem.Decode(rest) {
		require.Equal(t, "CERTIFICATE", block.Type)
		cert, err := x509.ParseCertificate(block.Bytes)
		require.NoError(t, err)
		decoded = append(decoded, cert)
	}
	require.Equal(t, []*x509.Certificate{server.Certificate, intermediate.Certificate}, decoded, "the chain must be encoded leaf first, in order")
}
