package pki

import "time"

// NewSelfSignedServerCert issues a server certificate signed with its own key, for
// clients that pin it. It is not a CA, so its key cannot issue other certificates.
func NewSelfSignedServerCert(commonName string, dnsNames []string, validity time.Duration) (*Leaf, error) {
	return newLeaf("server", serverTemplate(commonName, dnsNames, validity), nil)
}
