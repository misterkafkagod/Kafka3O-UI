package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/misterkafkagod/Kafka3O-UI/internal/config"
)

func TestNewServerSetsTimeoutsAndHeaderLimit(t *testing.T) {
	server, err := NewServer(config.Listener{Address: "127.0.0.1:5173"}, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	if server.Addr != "127.0.0.1:5173" || server.ReadHeaderTimeout != 5*time.Second || server.ReadTimeout != 30*time.Second ||
		server.WriteTimeout != 30*time.Second || server.IdleTimeout != 60*time.Second || server.MaxHeaderBytes != 16<<10 {
		t.Fatalf("server limits = %+v", server)
	}
	if server.TLSConfig != nil {
		t.Fatal("a plain listener must not get TLS")
	}
}

func TestNewServerConfiguresTLS12MinimumForTLSListener(t *testing.T) {
	certFile, keyFile := writeTestKeyPair(t)
	server, err := NewServer(config.Listener{Address: ":5443", CertFile: certFile, KeyFile: keyFile}, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	if server.TLSConfig == nil || server.TLSConfig.MinVersion != tls.VersionTLS12 || len(server.TLSConfig.Certificates) != 1 {
		t.Fatalf("TLS config = %+v", server.TLSConfig)
	}
}

func TestNewServerRefusesAnUnreadableKeyPair(t *testing.T) {
	certFile, _ := writeTestKeyPair(t)
	if _, err := NewServer(config.Listener{Address: ":5443", CertFile: certFile, KeyFile: filepath.Join(t.TempDir(), "missing.key")}, http.NotFoundHandler()); err == nil {
		t.Fatal("a missing key file must fail")
	}
}

// writeTestKeyPair writes a throwaway self-signed certificate and key generated for this test only.
func writeTestKeyPair(t *testing.T) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"}, DNSNames: []string{"localhost"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}
