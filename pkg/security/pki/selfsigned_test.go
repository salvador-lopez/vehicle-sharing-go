//go:build unit

package pki_test

import (
	"crypto/x509"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
)

func TestNewSelfSignedServerCert(t *testing.T) {
	dnsNames := []string{serverCommonName, serverDNSName}

	server := requireIssuedNow(t, func() (*pki.Leaf, error) {
		return pki.NewSelfSignedServerCert(serverCommonName, dnsNames, validity)
	}, leafCert)

	cert := server.Certificate
	expected := certFields{
		SubjectCommonName:     serverCommonName,
		IssuerCommonName:      serverCommonName,
		IsCA:                  false,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:              dnsNames,
		Validity:              validity,
	}
	require.Equal(t, expected, fieldsOf(cert))
	require.Equal(t, cert.PublicKey, server.Signer.Public(), "signer must hold the certificate's private key")
	require.NoError(t, cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature), "a self-signed certificate is signed with its own key")

	pinned := x509.NewCertPool()
	pinned.AddCert(cert)
	_, err := cert.Verify(x509.VerifyOptions{
		Roots:       pinned,
		DNSName:     serverDNSName,
		KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		CurrentTime: cert.NotBefore,
	})
	require.NoError(t, err, "a self-signed server certificate must validate when the client pins it")
}

func TestNewSelfSignedServerCertFails(t *testing.T) {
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
			dnsNames:   []string{serverDNSName},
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
			dnsNames:   []string{serverDNSName},
			validity:   0,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got 0s"),
		},
		{
			name:       "negative validity",
			commonName: serverCommonName,
			dnsNames:   []string{serverDNSName},
			validity:   -time.Hour,
			requireErr: errorIs(pki.ErrNonPositiveValidity, "validity must be positive, got -1h0m0s"),
		},
		{
			name:       "certificate creation rejects a non UTF-8 common name",
			commonName: "\xff\xfe",
			dnsNames:   []string{serverDNSName},
			validity:   validity,
			requireErr: errorMessage("creating server certificate: asn1: string not valid UTF-8"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, err := pki.NewSelfSignedServerCert(tt.commonName, tt.dnsNames, tt.validity)

			tt.requireErr(t, err)
			require.Nil(t, server)
		})
	}
}
