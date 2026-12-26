package tlsconfig

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

// Server holds the TLS configuration of a server whose certificate is loaded from PEM
// certificate and key files, and can be reloaded without restarting the server.
type Server struct {
	certFile, keyFile string
	cert              atomic.Pointer[tls.Certificate]
	config            *tls.Config
}

func NewServer(certFile, keyFile string) (*Server, error) {
	s := &Server{certFile: certFile, keyFile: keyFile}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	s.config = &tls.Config{
		MinVersion:     tls.VersionTLS13,
		GetCertificate: s.getCertificate,
	}
	return s, nil
}

func (s *Server) Config() *tls.Config {
	return s.config
}

// Reload loads the certificate and key files again so that new handshakes use them.
// Established connections keep the certificate they negotiated. On error the current
// certificate is kept, e.g. when a renewer has replaced only one of the files or the new
// certificate has already expired.
func (s *Server) Reload() error {
	cert, err := tls.LoadX509KeyPair(s.certFile, s.keyFile)
	if err != nil {
		return fmt.Errorf("loading server key pair: %w", err)
	}
	if err := checkNotExpired(cert.Leaf); err != nil {
		return fmt.Errorf("checking server certificate: %w", err)
	}
	s.cert.Store(&cert)
	return nil
}

// checkNotExpired returns the same error a client would get for an expired certificate.
func checkNotExpired(leaf *x509.Certificate) error {
	now := time.Now()
	if !now.After(leaf.NotAfter) {
		return nil
	}
	return x509.CertificateInvalidError{
		Cert:   leaf,
		Reason: x509.Expired,
		Detail: fmt.Sprintf("current time %s is after %s", now.UTC().Format(time.RFC3339), leaf.NotAfter.UTC().Format(time.RFC3339)),
	}
}

// getCertificate is called on every handshake, so it always returns the last loaded certificate.
func (s *Server) getCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return s.cert.Load(), nil
}

// ReloadOn reloads the certificate on every value received from signals and reports
// each result to onReload, until ctx is done. The caller chooses the triggering signals
// with signal.Notify (e.g. only SIGHUP, sent by a renewer); ReloadOn doesn't filter them.
func (s *Server) ReloadOn(ctx context.Context, signals <-chan os.Signal, onReload func(error)) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-signals:
			onReload(s.Reload())
		}
	}
}
