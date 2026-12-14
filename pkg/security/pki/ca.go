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
	return newCA("root CA", commonName, validity, nil)
}

func (ca *CA) NewIntermediateCA(commonName string, validity time.Duration) (*CA, error) {
	return newCA("intermediate CA", commonName, validity, ca)
}

type Leaf struct {
	Certificate *x509.Certificate
	Signer      crypto.Signer
}

func (ca *CA) NewServerCert(commonName string, dnsNames []string, validity time.Duration) (*Leaf, error) {
	notBefore := time.Now()
	template := &x509.Certificate{
		Subject:               pkix.Name{CommonName: commonName},
		DNSNames:              dnsNames,
		NotBefore:             notBefore,
		NotAfter:              notBefore.Add(validity),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	cert, signer, err := issue("server", template, ca)
	if err != nil {
		return nil, err
	}
	return &Leaf{Certificate: cert, Signer: signer}, nil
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

	template := &x509.Certificate{
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}

	cert, signer, err := issue(kind, template, issuer)
	if err != nil {
		return nil, err
	}
	return &CA{Certificate: cert, Signer: signer}, nil
}

// issue generates a key pair and a serial number for template and signs it with issuer,
// or self-signs it when issuer is nil.
func issue(kind string, template *x509.Certificate, issuer *CA) (*x509.Certificate, crypto.Signer, error) {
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
