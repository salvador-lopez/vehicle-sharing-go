package tlsconfig

import (
	"crypto/tls"
	"fmt"
)

// Server holds the TLS configuration of a server loaded from PEM certificate and key files.
type Server struct {
	config *tls.Config
}

func NewServer(certFile, keyFile string) (*Server, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("loading server key pair: %w", err)
	}
	return &Server{config: &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
	}}, nil
}

func (s *Server) Config() *tls.Config {
	return s.config
}
