package tlsconfig

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

// NewClient returns a client TLS configuration with TLS 1.3 minimum. Without caFile it
// trusts the system roots (public CAs). With caFile it trusts only the PEM certificates
// in it: they replace the system roots instead of being added to them, so a certificate
// from a public CA can't impersonate an internal service.
func NewClient(caFile string) (*tls.Config, error) {
	config := &tls.Config{MinVersion: tls.VersionTLS13}
	if caFile == "" {
		return config, nil
	}
	data, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("reading CA file: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		return nil, errors.New("no certificates found in " + caFile)
	}
	config.RootCAs = roots
	return config, nil
}
