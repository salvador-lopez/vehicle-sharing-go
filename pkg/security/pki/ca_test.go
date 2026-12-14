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

func TestNewRootCA(t *testing.T) {
	root := requireIssuedNow(t, func() (*pki.CA, error) {
		return pki.NewRootCA(rootCommonName, validity)
	}, caCert)

	expected := certFields{
		SubjectCommonName:     rootCommonName,
		IssuerCommonName:      rootCommonName,
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		Validity:              validity,
	}
	require.Equal(t, expected, fieldsOf(root.Certificate))
	requireSelfSignedRoot(t, root)
}

func TestNewRootCAFails(t *testing.T) {
	tests := []struct {
		name       string
		commonName string
		validity   time.Duration
		requireErr require.ErrorAssertionFunc
	}{
		{
			name:       "empty common name",
			commonName: "",
			validity:   time.Hour,
			requireErr: errorIs(pki.ErrEmptyCommonName, "common name must not be empty"),
		},
		{
			name:       "zero validity",
			commonName: rootCommonName,
			validity:   0,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got 0s"),
		},
		{
			name:       "negative validity",
			commonName: rootCommonName,
			validity:   -time.Hour,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got -1h0m0s"),
		},
		{
			// x509/asn1 rejects it with an unexported error, so only its message can be asserted.
			name:       "certificate creation rejects a non UTF-8 common name",
			commonName: "\xff\xfe",
			validity:   time.Hour,
			requireErr: errorMessage("creating root CA certificate: asn1: string not valid UTF-8"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := pki.NewRootCA(tt.commonName, tt.validity)

			tt.requireErr(t, err)
			require.Nil(t, root)
		})
	}
}

func TestNewIntermediateCA(t *testing.T) {
	root, err := pki.NewRootCA(rootCommonName, 2*validity)
	require.NoError(t, err)

	intermediate := requireIssuedNow(t, func() (*pki.CA, error) {
		return root.NewIntermediateCA(intermediateCommonName, validity)
	}, caCert)

	expected := certFields{
		SubjectCommonName:     intermediateCommonName,
		IssuerCommonName:      rootCommonName,
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		Validity:              validity,
	}
	require.Equal(t, expected, fieldsOf(intermediate.Certificate))
	requireIssuedBy(t, intermediate, root)
}

func TestNewIntermediateCAFails(t *testing.T) {
	root, err := pki.NewRootCA(rootCommonName, 2*validity)
	require.NoError(t, err)

	tests := []struct {
		name       string
		commonName string
		validity   time.Duration
		requireErr require.ErrorAssertionFunc
	}{
		{
			name:       "empty common name",
			commonName: "",
			validity:   validity,
			requireErr: errorIs(pki.ErrEmptyCommonName, "common name must not be empty"),
		},
		{
			name:       "zero validity",
			commonName: intermediateCommonName,
			validity:   0,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got 0s"),
		},
		{
			name:       "negative validity",
			commonName: intermediateCommonName,
			validity:   -time.Hour,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got -1h0m0s"),
		},
		{
			name:       "validity outlives the issuer",
			commonName: intermediateCommonName,
			validity:   3 * validity,
			requireErr: errorIs(pki.ErrOutlivesIssuer, "validity must not outlive the issuer, which expires at "+root.Certificate.NotAfter.Format(time.RFC3339)),
		},
		{
			name:       "certificate creation rejects a non UTF-8 common name",
			commonName: "\xff\xfe",
			validity:   validity,
			requireErr: errorMessage("creating intermediate CA certificate: asn1: string not valid UTF-8"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			intermediate, err := root.NewIntermediateCA(tt.commonName, tt.validity)

			tt.requireErr(t, err)
			require.Nil(t, intermediate)
		})
	}
}

func TestNewServerCert(t *testing.T) {
	root, intermediate := newChain(t)
	dnsNames := []string{serverCommonName, serverDNSName}

	server := requireIssuedNow(t, func() (*pki.Leaf, error) {
		return intermediate.NewServerCert(serverCommonName, dnsNames, validity)
	}, leafCert)

	expected := certFields{
		SubjectCommonName:     serverCommonName,
		IssuerCommonName:      intermediateCommonName,
		IsCA:                  false,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:              dnsNames,
		Validity:              validity,
	}
	require.Equal(t, expected, fieldsOf(server.Certificate))
	require.Equal(t, server.Certificate.PublicKey, server.Signer.Public(), "signer must hold the certificate's private key")

	opts := verifyOptions(root, intermediate, server, x509.ExtKeyUsageServerAuth)
	opts.DNSName = serverDNSName
	_, err := server.Certificate.Verify(opts)
	require.NoError(t, err, "a server certificate must chain up to the root through the intermediate")
}

func TestNewServerCertFails(t *testing.T) {
	_, intermediate := newChain(t)
	dnsNames := []string{serverDNSName}

	tests := []struct {
		name       string
		commonName string
		dnsNames   []string
		validity   time.Duration
		requireErr require.ErrorAssertionFunc
	}{
		{
			name:       "empty common name",
			commonName: "",
			dnsNames:   dnsNames,
			validity:   validity,
			requireErr: errorIs(pki.ErrEmptyCommonName, "common name must not be empty"),
		},
		{
			name:       "no DNS names",
			commonName: serverCommonName,
			dnsNames:   nil,
			validity:   validity,
			requireErr: errorIs(pki.ErrNoDNSNames, "at least one DNS name is required"),
		},
		{
			name:       "zero validity",
			commonName: serverCommonName,
			dnsNames:   dnsNames,
			validity:   0,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got 0s"),
		},
		{
			name:       "negative validity",
			commonName: serverCommonName,
			dnsNames:   dnsNames,
			validity:   -time.Hour,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got -1h0m0s"),
		},
		{
			name:       "validity outlives the issuer",
			commonName: serverCommonName,
			dnsNames:   dnsNames,
			validity:   3 * validity,
			requireErr: errorIs(pki.ErrOutlivesIssuer, "validity must not outlive the issuer, which expires at "+intermediate.Certificate.NotAfter.Format(time.RFC3339)),
		},
		{
			name:       "certificate creation rejects a non UTF-8 common name",
			commonName: "\xff\xfe",
			dnsNames:   dnsNames,
			validity:   validity,
			requireErr: errorMessage("creating server certificate: asn1: string not valid UTF-8"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, err := intermediate.NewServerCert(tt.commonName, tt.dnsNames, tt.validity)

			tt.requireErr(t, err)
			require.Nil(t, server)
		})
	}
}

func TestNewClientCert(t *testing.T) {
	root, intermediate := newChain(t)

	client := requireIssuedNow(t, func() (*pki.Leaf, error) {
		return intermediate.NewClientCert(clientCommonName, validity)
	}, leafCert)

	expected := certFields{
		SubjectCommonName:     clientCommonName,
		IssuerCommonName:      intermediateCommonName,
		IsCA:                  false,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		Validity:              validity,
	}
	require.Equal(t, expected, fieldsOf(client.Certificate))
	require.Equal(t, client.Certificate.PublicKey, client.Signer.Public(), "signer must hold the certificate's private key")

	opts := verifyOptions(root, intermediate, client, x509.ExtKeyUsageClientAuth)
	_, err := client.Certificate.Verify(opts)
	require.NoError(t, err, "a client certificate must chain up to the root through the intermediate")

	opts.KeyUsages = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	_, err = client.Certificate.Verify(opts)
	var invalid x509.CertificateInvalidError
	require.ErrorAs(t, err, &invalid, "a client certificate must not be accepted as a server certificate")
	require.Equal(t, x509.IncompatibleUsage, invalid.Reason)
}

// newChain issues a root CA and an intermediate CA that outlive any leaf issued for validity.
func newChain(t *testing.T) (root, intermediate *pki.CA) {
	t.Helper()

	root, err := pki.NewRootCA(rootCommonName, 3*validity)
	require.NoError(t, err)
	intermediate, err = root.NewIntermediateCA(intermediateCommonName, 2*validity)
	require.NoError(t, err)
	return root, intermediate
}

// verifyOptions trusts only root, offers intermediate for chain building and verifies
// leaf for usage at its issuance time.
func verifyOptions(root, intermediate *pki.CA, leaf *pki.Leaf, usage x509.ExtKeyUsage) x509.VerifyOptions {
	roots := x509.NewCertPool()
	roots.AddCert(root.Certificate)
	intermediates := x509.NewCertPool()
	intermediates.AddCert(intermediate.Certificate)
	return x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		KeyUsages:     []x509.ExtKeyUsage{usage},
		CurrentTime:   leaf.Certificate.NotBefore,
	}
}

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

func requireSelfSignedRoot(t *testing.T, root *pki.CA) {
	t.Helper()

	cert := root.Certificate
	require.NoError(t, cert.CheckSignatureFrom(cert), "a root CA is self-signed")
	require.Equal(t, cert.PublicKey, root.Signer.Public(), "signer must hold the certificate's private key")

	roots := x509.NewCertPool()
	roots.AddCert(cert)
	_, err := cert.Verify(x509.VerifyOptions{Roots: roots, CurrentTime: cert.NotBefore})
	require.NoError(t, err, "a root CA must validate against a trust list containing itself")
}

func requireIssuedBy(t *testing.T, ca, issuer *pki.CA) {
	t.Helper()

	cert := ca.Certificate
	require.NoError(t, cert.CheckSignatureFrom(issuer.Certificate), "the certificate must be signed by its issuer")
	require.Equal(t, cert.PublicKey, ca.Signer.Public(), "signer must hold the certificate's private key")

	roots := x509.NewCertPool()
	roots.AddCert(issuer.Certificate)
	_, err := cert.Verify(x509.VerifyOptions{Roots: roots, CurrentTime: cert.NotBefore})
	require.NoError(t, err, "the certificate must chain up to a trust list containing its issuer")
}
