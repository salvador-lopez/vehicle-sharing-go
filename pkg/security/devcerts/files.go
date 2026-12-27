package devcerts

import (
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"vehicle-sharing-go/pkg/security/pki"
)

// Files every certificate source writes to the output directory. Services only read
// these, so sources are interchangeable.
const (
	CAFile         = "ca.crt"
	ServerCertFile = "server.crt"
	ServerKeyFile  = "server.key"
)

const (
	day = 24 * time.Hour

	// serverValidity applies to every server certificate this package writes.
	serverValidity = 90 * day
)

// writeFiles writes trusted as the certificate clients trust, the server certificate
// followed by its intermediates, and the server's private key (readable by the owner
// only).
func writeFiles(outDir string, trusted *x509.Certificate, server *pki.Leaf, intermediates ...*x509.Certificate) error {
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	if err != nil {
		return fmt.Errorf("encoding server key: %w", err)
	}

	chain := append([]*x509.Certificate{server.Certificate}, intermediates...)
	files := []struct {
		name string
		data []byte
		perm os.FileMode
	}{
		{CAFile, pki.EncodeCertificatesPEM(trusted), 0o644},
		{ServerCertFile, pki.EncodeCertificatesPEM(chain...), 0o644},
		{ServerKeyFile, key, 0o600},
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(outDir, f.name), f.data, f.perm); err != nil {
			return fmt.Errorf("writing %s: %w", f.name, err)
		}
	}
	return nil
}
