//go:build unit

package pki_test

import (
	"crypto/x509"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
)

const (
	rootCommonName         = "Vehicle Sharing Root CA"
	intermediateCommonName = "Vehicle Sharing Intermediate CA"
	serverCommonName       = "inventory-api"
	serverDNSName          = "inventory-api.vehicle-sharing.local"
	clientCommonName       = "message-relay"
	validity               = 24 * time.Hour
)

// requireIssuedNow issues a certificate and asserts its NotBefore is the issuance time.
func requireIssuedNow[T any](t *testing.T, issue func() (T, error), certOf func(T) *x509.Certificate) T {
	t.Helper()

	before := time.Now().Truncate(time.Second) // x509 encodes times with second precision
	issued, err := issue()
	after := time.Now()
	require.NoError(t, err)

	notBefore := certOf(issued).NotBefore
	require.False(t, notBefore.Before(before) || notBefore.After(after), "NotBefore must be the issuance time")
	return issued
}

func caCert(ca *pki.CA) *x509.Certificate       { return ca.Certificate }
func leafCert(leaf *pki.Leaf) *x509.Certificate { return leaf.Certificate }

func errorIs(expected error, expectedMsg string) require.ErrorAssertionFunc {
	return func(t require.TestingT, err error, msgAndArgs ...interface{}) {
		require.ErrorIs(t, err, expected, msgAndArgs...)
		require.EqualError(t, err, expectedMsg, msgAndArgs...)
	}
}

func errorMessage(expected string) require.ErrorAssertionFunc {
	return func(t require.TestingT, err error, msgAndArgs ...interface{}) {
		require.EqualError(t, err, expected, msgAndArgs...)
	}
}

// certFields projects the deterministic parts of a certificate; serial number, keys,
// signature and issuance time are random/time-dependent and asserted separately.
type certFields struct {
	SubjectCommonName     string
	IssuerCommonName      string
	IsCA                  bool
	BasicConstraintsValid bool
	KeyUsage              x509.KeyUsage
	ExtKeyUsage           []x509.ExtKeyUsage
	DNSNames              []string
	Validity              time.Duration
}

func fieldsOf(cert *x509.Certificate) certFields {
	return certFields{
		SubjectCommonName:     cert.Subject.CommonName,
		IssuerCommonName:      cert.Issuer.CommonName,
		IsCA:                  cert.IsCA,
		BasicConstraintsValid: cert.BasicConstraintsValid,
		KeyUsage:              cert.KeyUsage,
		ExtKeyUsage:           cert.ExtKeyUsage,
		DNSNames:              cert.DNSNames,
		Validity:              cert.NotAfter.Sub(cert.NotBefore),
	}
}
