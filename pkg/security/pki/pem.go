package pki

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"fmt"
)

// EncodeCertificatesPEM encodes certs as consecutive CERTIFICATE blocks, in the given order.
func EncodeCertificatesPEM(certs ...*x509.Certificate) []byte {
	var encoded []byte
	for _, cert := range certs {
		encoded = append(encoded, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})...)
	}
	return encoded
}

// EncodePrivateKeyPEM encodes signer's private key as a PKCS#8 PRIVATE KEY block.
func EncodePrivateKeyPEM(signer crypto.Signer) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(signer)
	if err != nil {
		return nil, fmt.Errorf("marshaling private key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}
