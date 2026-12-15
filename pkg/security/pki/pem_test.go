//go:build unit

package pki_test

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
)

func TestEncodeCertificatesPEM(t *testing.T) {
	intermediate, server := newServerChain(t)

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

func TestEncodePrivateKeyPEM(t *testing.T) {
	intermediate, server := newServerChain(t)

	encoded, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	block, rest := pem.Decode(encoded)
	require.Empty(t, rest)
	require.Equal(t, "PRIVATE KEY", block.Type, "PKCS#8 is the algorithm-agnostic private key format")
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	require.NoError(t, err)
	require.Equal(t, server.Signer, key)

	_, err = tls.X509KeyPair(pki.EncodeCertificatesPEM(server.Certificate, intermediate.Certificate), encoded)
	require.NoError(t, err, "a TLS server must be able to load the encoded certificate chain and key")
}

// newServerChain issues a server certificate from the intermediate of newChain.
func newServerChain(t *testing.T) (intermediate *pki.CA, server *pki.Leaf) {
	t.Helper()

	_, intermediate = newChain(t)
	server, err := intermediate.NewServerCert(serverCommonName, []string{serverDNSName}, validity)
	require.NoError(t, err)
	return intermediate, server
}
