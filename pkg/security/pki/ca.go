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
)

type CA struct {
	Certificate *x509.Certificate
	Signer      crypto.Signer
}

func NewRootCA(commonName string, validity time.Duration) (*CA, error) {
	if commonName == "" {
		return nil, ErrEmptyCommonName
	}
	if validity <= 0 {
		return nil, fmt.Errorf("%w, got %s", ErrNonPositiveValidity, validity)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating root CA key: %w", err)
	}

	serialNumber, err := newSerialNumber()
	if err != nil {
		return nil, fmt.Errorf("generating root CA serial number: %w", err)
	}

	notBefore := time.Now()
	template := &x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             notBefore,
		NotAfter:              notBefore.Add(validity),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}

	cert, err := createCertificate(template, template, key.Public(), key)
	if err != nil {
		return nil, fmt.Errorf("creating root CA certificate: %w", err)
	}

	return &CA{Certificate: cert, Signer: key}, nil
}

// newSerialNumber returns a random 128-bit serial, as recommended by the CA/B Forum
// Baseline Requirements (at least 64 bits of entropy).
func newSerialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}

func createCertificate(template, parent *x509.Certificate, pub crypto.PublicKey, parentSigner crypto.Signer) (*x509.Certificate, error) {
	der, err := x509.CreateCertificate(rand.Reader, template, parent, pub, parentSigner)
	if err != nil {
		return nil, err
	}
	return x509.ParseCertificate(der)
}
