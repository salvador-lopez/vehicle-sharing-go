package pki

import (
	"crypto/x509"
	"encoding/pem"
)

// EncodeCertificatesPEM encodes certs as consecutive CERTIFICATE blocks, in the given order.
func EncodeCertificatesPEM(certs ...*x509.Certificate) []byte {
	var encoded []byte
	for _, cert := range certs {
		encoded = append(encoded, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})...)
	}
	return encoded
}
