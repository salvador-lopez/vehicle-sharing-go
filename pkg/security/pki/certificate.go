package pki

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"math/big"
	"time"
)

var (
	ErrEmptyCommonName     = errors.New("common name must not be empty")
	ErrNonPositiveValidity = errors.New("validity must be positive")
	ErrOutlivesIssuer      = errors.New("validity must not outlive the issuer")
	ErrNoDNSNames          = errors.New("at least one DNS name is required")
)

type Leaf struct {
	Certificate *x509.Certificate
	Signer      crypto.Signer
}

func newLeaf(kind string, template *x509.Certificate, issuer *CA) (*Leaf, error) {
	cert, signer, err := issue(kind, template, issuer)
	if err != nil {
		return nil, err
	}
	return &Leaf{Certificate: cert, Signer: signer}, nil
}

// newServerLeaf issues a server leaf valid from now, signed by issuer or self-signed when
// issuer is nil: not a CA, digital signature only, and usable for TLS server
// authentication of dnsNames.
func newServerLeaf(commonName string, dnsNames []string, validity time.Duration, issuer *CA) (*Leaf, error) {
	if len(dnsNames) == 0 {
		return nil, ErrNoDNSNames
	}

	now := time.Now()
	template := &x509.Certificate{
		Subject:               pkix.Name{CommonName: commonName},
		DNSNames:              dnsNames,
		NotBefore:             now,
		NotAfter:              now.Add(validity),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	return newLeaf("server", template, issuer)
}

// issue validates template, generates a key pair and a serial number for it and signs it
// with issuer, or self-signs it when issuer is nil.
func issue(kind string, template *x509.Certificate, issuer *CA) (*x509.Certificate, crypto.Signer, error) {
	if template.Subject.CommonName == "" {
		return nil, nil, ErrEmptyCommonName
	}
	if validity := template.NotAfter.Sub(template.NotBefore); validity <= 0 {
		return nil, nil, fmt.Errorf("%w, got %s", ErrNonPositiveValidity, validity)
	}
	if issuer != nil && template.NotAfter.After(issuer.Certificate.NotAfter) {
		return nil, nil, fmt.Errorf("%w, which expires at %s", ErrOutlivesIssuer, issuer.Certificate.NotAfter.Format(time.RFC3339))
	}

	signer, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generating %s key: %w", kind, err)
	}

	template.SerialNumber, err = newSerialNumber()
	if err != nil {
		return nil, nil, fmt.Errorf("generating %s serial number: %w", kind, err)
	}

	if issuer == nil {
		issuer = &CA{Certificate: template, Signer: signer}
	}

	der, err := x509.CreateCertificate(rand.Reader, template, issuer.Certificate, signer.Public(), issuer.Signer)
	if err != nil {
		return nil, nil, fmt.Errorf("creating %s certificate: %w", kind, err)
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, fmt.Errorf("parsing %s certificate: %w", kind, err)
	}

	return cert, signer, nil
}

// newSerialNumber returns a random 128-bit serial, as recommended by the CA/B Forum
// Baseline Requirements (at least 64 bits of entropy).
func newSerialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}
