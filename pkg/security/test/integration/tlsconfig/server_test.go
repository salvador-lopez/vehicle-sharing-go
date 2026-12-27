//go:build integration

package tlsconfig

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

const (
	serverDNSName = "inventory-api.vehicle-sharing.local"
	forgedDNSName = "github.com"
)

func TestNewServer(t *testing.T) {
	issuedByIntermediate := func(t *testing.T) (string, string, *x509.Certificate) {
		root := newRootCA(t, "Root CA")
		intermediate := newIntermediateCA(t, root)
		certFile, keyFile := writeServerFiles(t, newServerCert(t, intermediate), intermediate.Certificate)
		return certFile, keyFile, root.Certificate
	}
	selfSignedAndPinned := func(t *testing.T) (string, string, *x509.Certificate) {
		server := newSelfSignedServerCert(t)
		certFile, keyFile := writeServerFiles(t, server)
		return certFile, keyFile, server.Certificate
	}

	tests := []struct {
		name  string
		serve func(t *testing.T) (certFile, keyFile string, trusted *x509.Certificate)
	}{
		{name: "server issued by the root", serve: servedByRoot},
		{name: "server issued by an intermediate sent in the chain", serve: issuedByIntermediate},
		{name: "self-signed server pinned by the client", serve: selfSignedAndPinned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			certFile, keyFile, trusted := tt.serve(t)

			url, _ := startServer(t, certFile, keyFile)

			resp, err := newClient(clientConfig(trusted)).Get(url)
			require.NoError(t, err)
			t.Cleanup(func() { _ = resp.Body.Close() })
			require.Equal(t, http.StatusOK, resp.StatusCode)
		})
	}
}

func TestNewServerRejected(t *testing.T) {
	missingIntermediate := func(t *testing.T) (string, string, *x509.Certificate) {
		root := newRootCA(t, "Root CA")
		certFile, keyFile := writeServerFiles(t, newServerCert(t, newIntermediateCA(t, root)))
		return certFile, keyFile, root.Certificate
	}
	forgedWithPinnedKey := func(t *testing.T) (string, string, *x509.Certificate) {
		pinned := newSelfSignedServerCert(t)
		certFile, keyFile := writeServerFiles(t, forgeServerCert(t, pinned, forgedDNSName))
		return certFile, keyFile, pinned.Certificate
	}

	trusting := func(_ *testing.T, trusted *x509.Certificate) *tls.Config {
		return clientConfig(trusted)
	}
	trustingOtherRoot := func(t *testing.T, _ *x509.Certificate) *tls.Config {
		return clientConfig(newRootCA(t, "Other Root CA").Certificate)
	}
	twoHoursExpired := func(_ *testing.T, trusted *x509.Certificate) *tls.Config {
		config := clientConfig(trusted)
		config.Time = func() time.Time { return time.Now().Add(2 * time.Hour) }
		return config
	}
	forOtherHostname := func(_ *testing.T, trusted *x509.Certificate) *tls.Config {
		config := clientConfig(trusted)
		config.ServerName = "fleet-api.vehicle-sharing.local"
		return config
	}
	forForgedHostname := func(_ *testing.T, trusted *x509.Certificate) *tls.Config {
		config := clientConfig(trusted)
		config.ServerName = forgedDNSName
		return config
	}
	tls12Only := func(_ *testing.T, trusted *x509.Certificate) *tls.Config {
		config := clientConfig(trusted)
		config.MaxVersion = tls.VersionTLS12
		return config
	}

	requireUnknownAuthorityErr := func(commonName string) func(t *testing.T, err error) {
		return func(t *testing.T, err error) {
			var unknownAuthority x509.UnknownAuthorityError
			require.ErrorAs(t, err, &unknownAuthority)
			require.Equal(t, commonName, unknownAuthority.Cert.Subject.CommonName)
		}
	}
	requireExpiredErr := func(t *testing.T, err error) {
		var invalid x509.CertificateInvalidError
		require.ErrorAs(t, err, &invalid)
		require.Equal(t, x509.Expired, invalid.Reason)
		require.Equal(t, "inventory-api", invalid.Cert.Subject.CommonName)
	}
	requireHostnameErr := func(t *testing.T, err error) {
		var hostname x509.HostnameError
		require.ErrorAs(t, err, &hostname)
		require.Equal(t, "fleet-api.vehicle-sharing.local", hostname.Host)
		require.Equal(t, "inventory-api", hostname.Certificate.Subject.CommonName)
	}
	requireProtocolVersionErr := func(t *testing.T, err error) {
		require.ErrorContains(t, err, "remote error: tls: protocol version not supported")
	}

	tests := []struct {
		name         string
		serve        func(t *testing.T) (certFile, keyFile string, trusted *x509.Certificate)
		clientConfig func(t *testing.T, trusted *x509.Certificate) *tls.Config
		requireErr   func(t *testing.T, err error)
	}{
		{name: "client trusts another root", serve: servedByRoot, clientConfig: trustingOtherRoot, requireErr: requireUnknownAuthorityErr("inventory-api")},
		{name: "server chain misses the intermediate", serve: missingIntermediate, clientConfig: trusting, requireErr: requireUnknownAuthorityErr("inventory-api")},
		{name: "server certificate expired", serve: servedByRoot, clientConfig: twoHoursExpired, requireErr: requireExpiredErr},
		{name: "hostname does not match", serve: servedByRoot, clientConfig: forOtherHostname, requireErr: requireHostnameErr},
		{name: "client only supports TLS 1.2", serve: servedByRoot, clientConfig: tls12Only, requireErr: requireProtocolVersionErr},
		{name: "certificate forged with a pinned self-signed key", serve: forgedWithPinnedKey, clientConfig: forForgedHostname, requireErr: requireUnknownAuthorityErr(forgedDNSName)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			certFile, keyFile, trusted := tt.serve(t)

			url, _ := startServer(t, certFile, keyFile)

			_, err := newClient(tt.clientConfig(t, trusted)).Get(url)
			tt.requireErr(t, err)
		})
	}
}

func TestServerReload(t *testing.T) {
	tests := []struct {
		name          string
		replaceKey    bool
		wantErr       string
		servesRenewed bool
	}{
		{name: "renewed certificate and key", replaceKey: true, servesRenewed: true},
		{name: "only the certificate renewed keeps the current one", replaceKey: false, wantErr: "loading server key pair: tls: private key does not match public key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRootCA(t, "Root CA")
			current := newServerCert(t, root)
			certFile, keyFile := writeServerFiles(t, current)
			url, server := startServer(t, certFile, keyFile)

			// Renewers write new files aside and rename them over the served ones (atomic).
			renewed := newServerCert(t, root)
			renewedCertFile, renewedKeyFile := writeServerFiles(t, renewed)
			require.NoError(t, os.Rename(renewedCertFile, certFile))
			if tt.replaceKey {
				require.NoError(t, os.Rename(renewedKeyFile, keyFile))
			}

			err := server.Reload()
			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, tt.wantErr)
			}

			want := current
			if tt.servesRenewed {
				want = renewed
			}
			resp, err := newClient(clientConfig(root.Certificate)).Get(url)
			require.NoError(t, err)
			t.Cleanup(func() { _ = resp.Body.Close() })
			require.Equal(t, want.Certificate.SerialNumber, resp.TLS.PeerCertificates[0].SerialNumber)
		})
	}
}

// servedByRoot writes a server certificate issued directly by a new root, which the
// client trusts.
func servedByRoot(t *testing.T) (certFile, keyFile string, trusted *x509.Certificate) {
	root := newRootCA(t, "Root CA")
	certFile, keyFile = writeServerFiles(t, newServerCert(t, root))
	return certFile, keyFile, root.Certificate
}

func startServer(t *testing.T, certFile, keyFile string) (url string, server *tlsconfig.Server) {
	t.Helper()
	server, err := tlsconfig.NewServer(certFile, keyFile)
	require.NoError(t, err)

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.TLS = server.Config()
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv.URL, server
}

// clientConfig trusts only the given certificate: a root CA, or a pinned self-signed
// server certificate.
func clientConfig(trusted *x509.Certificate) *tls.Config {
	roots := x509.NewCertPool()
	roots.AddCert(trusted)
	return &tls.Config{RootCAs: roots, ServerName: serverDNSName}
}

func newClient(config *tls.Config) *http.Client {
	return &http.Client{Transport: &http.Transport{TLSClientConfig: config}}
}

func newRootCA(t *testing.T, commonName string) *pki.CA {
	t.Helper()
	root, err := pki.NewRootCA(commonName, 3*time.Hour)
	require.NoError(t, err)
	return root
}

func newIntermediateCA(t *testing.T, root *pki.CA) *pki.CA {
	t.Helper()
	intermediate, err := root.NewIntermediateCA("Intermediate CA", 2*time.Hour)
	require.NoError(t, err)
	return intermediate
}

func newServerCert(t *testing.T, issuer *pki.CA) *pki.Leaf {
	t.Helper()
	server, err := issuer.NewServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	return server
}

func newSelfSignedServerCert(t *testing.T) *pki.Leaf {
	t.Helper()
	server, err := pki.NewSelfSignedServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	return server
}

// forgeServerCert signs a server certificate for dnsName with issuer's key, as an
// attacker who stole that key would.
func forgeServerCert(t *testing.T, issuer *pki.Leaf, dnsName string) *pki.Leaf {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: dnsName},
		DNSNames:     []string{dnsName},
		NotBefore:    issuer.Certificate.NotBefore,
		NotAfter:     issuer.Certificate.NotAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, issuer.Certificate, key.Public(), issuer.Signer)
	require.NoError(t, err)
	forged, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return &pki.Leaf{Certificate: forged, Signer: key}
}

func writeServerFiles(t *testing.T, server *pki.Leaf, intermediates ...*x509.Certificate) (certFile, keyFile string) {
	t.Helper()
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	chain := append([]*x509.Certificate{server.Certificate}, intermediates...)
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(chain...), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return certFile, keyFile
}
