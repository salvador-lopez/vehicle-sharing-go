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
	root, err := pki.NewRootCA("Vehicle Sharing Dev Root CA", rootValidity)
	if err != nil {
		return err
	}
	intermediate, err := root.NewIntermediateCA("Vehicle Sharing Dev Intermediate CA", intermediateValidity)
	if err != nil {
		return err
	}
	server, err := intermediate.NewServerCert(commonName, dnsNames, serverValidity)
	if err != nil {
		return err
	}
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	if err != nil {
		return err
	}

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
		if err := os.WriteFile(filepath.Join(outDir, f.name), f.data, f.perm); err != nil {
			return err
		}
	}
	return nil
}
