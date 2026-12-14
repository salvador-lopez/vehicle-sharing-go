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
)

type CA struct {
	Certificate *x509.Certificate
	Signer      crypto.Signer
}

func NewRootCA(commonName string, validity time.Duration) (*CA, error) {
	return newCA("root", commonName, validity, nil)
}

func (ca *CA) NewIntermediateCA(commonName string, validity time.Duration) (*CA, error) {
	return newCA("intermediate", commonName, validity, ca)
}

// newCA issues a CA certificate signed by issuer, or self-signed when issuer is nil.
func newCA(kind, commonName string, validity time.Duration, issuer *CA) (*CA, error) {
	if commonName == "" {
		return nil, ErrEmptyCommonName
	}
	if validity <= 0 {
		return nil, fmt.Errorf("%w, got %s", ErrNonPositiveValidity, validity)
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(validity)
	if issuer != nil && notAfter.After(issuer.Certificate.NotAfter) {
		return nil, fmt.Errorf("%w, which expires at %s", ErrOutlivesIssuer, issuer.Certificate.NotAfter.Format(time.RFC3339))
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating %s CA key: %w", kind, err)
	}

	serialNumber, err := newSerialNumber()
	if err != nil {
		return nil, fmt.Errorf("generating %s CA serial number: %w", kind, err)
	}

	template := &x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}

	if issuer == nil {
		issuer = &CA{Certificate: template, Signer: key}
	}

	der, err := x509.CreateCertificate(rand.Reader, template, issuer.Certificate, key.Public(), issuer.Signer)
	if err != nil {
		return nil, fmt.Errorf("creating %s CA certificate: %w", kind, err)
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parsing %s CA certificate: %w", kind, err)
	}

	return &CA{Certificate: cert, Signer: key}, nil
}

// newSerialNumber returns a random 128-bit serial, as recommended by the CA/B Forum
// Baseline Requirements (at least 64 bits of entropy).
func newSerialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}
