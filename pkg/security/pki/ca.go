package pki

import (
	"crypto"
	"crypto/x509"
	"crypto/x509/pkix"
	"time"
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

func (ca *CA) NewServerCert(commonName string, dnsNames []string, validity time.Duration) (*Leaf, error) {
	if len(dnsNames) == 0 {
		return nil, ErrNoDNSNames
	}

	return newLeaf("server", serverTemplate(commonName, dnsNames, validity), ca)
}

func (ca *CA) NewClientCert(commonName string, validity time.Duration) (*Leaf, error) {
	now := time.Now()
	template := &x509.Certificate{
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             now,
		NotAfter:              now.Add(validity),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}

	return newLeaf("client", template, ca)
}

// newCA issues a CA certificate signed by issuer, or self-signed when issuer is nil.
func newCA(kind, commonName string, validity time.Duration, issuer *CA) (*CA, error) {
	now := time.Now()
	template := &x509.Certificate{
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             now,
		NotAfter:              now.Add(validity),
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
