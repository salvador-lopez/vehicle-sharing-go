package devcerts

import (
	"fmt"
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

func Write(outDir, commonName string, dnsNames []string) error {
	root, err := pki.NewRootCA("Vehicle Sharing Dev Root CA", rootValidity)
	if err != nil {
		return fmt.Errorf("issuing root CA: %w", err)
	}
	intermediate, err := root.NewIntermediateCA("Vehicle Sharing Dev Intermediate CA", intermediateValidity)
	if err != nil {
		return fmt.Errorf("issuing intermediate CA: %w", err)
	}
	server, err := intermediate.NewServerCert(commonName, dnsNames, serverValidity)
	if err != nil {
		return fmt.Errorf("issuing server certificate: %w", err)
	}
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	if err != nil {
		return fmt.Errorf("encoding server key: %w", err)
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
			return fmt.Errorf("writing %s: %w", f.name, err)
		}
	}
	return nil
}
