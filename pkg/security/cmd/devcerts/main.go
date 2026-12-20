package main

import (
	"os"
	"path/filepath"
	"time"

	"vehicle-sharing-go/pkg/security/pki"
)

const (
	day                  = 24 * time.Hour
	rootValidity         = 365 * day
	intermediateValidity = 180 * day
	serverValidity       = 90 * day
)

func main() {}

func run(outDir, commonName string, dnsNames []string) error {
	root, _ := pki.NewRootCA("Vehicle Sharing Dev Root CA", rootValidity)
	intermediate, _ := root.NewIntermediateCA("Vehicle Sharing Dev Intermediate CA", intermediateValidity)
	server, _ := intermediate.NewServerCert(commonName, dnsNames, serverValidity)
	key, _ := pki.EncodePrivateKeyPEM(server.Signer)

	files := []struct {
		name string
		data []byte
		perm os.FileMode
	}{
		{"ca.crt", pki.EncodeCertificatesPEM(root.Certificate), 0o644},
		{"server.crt", pki.EncodeCertificatesPEM(server.Certificate, intermediate.Certificate), 0o644},
		{"server.key", key, 0o600},
	}
	for _, f := range files {
		_ = os.WriteFile(filepath.Join(outDir, f.name), f.data, f.perm)
	}
	return nil
}
