package console

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func countingConsole(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	return server, &requests
}

func rootsOf(server *httptest.Server) *x509.CertPool {
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	return roots
}

func TestConsoleTransportTrustsOnlyTheConfiguredCA(t *testing.T) {
	console, requests := countingConsole(t)
	origin, _ := url.Parse(console.URL)

	trusted := &http.Client{Transport: NewConsoleTransport(origin, rootsOf(console))}
	response, err := trusted.Get(console.URL + "/api/session")
	if err != nil {
		t.Fatalf("trusted Console: %v", err)
	}
	_ = response.Body.Close()
	if requests.Load() != 1 {
		t.Fatalf("requests = %d", requests.Load())
	}

	// Every httptest server shares one built-in certificate, so the "other CA" must be generated independently.
	untrusted := &http.Client{Transport: NewConsoleTransport(origin, independentRoots(t))}
	if _, err := untrusted.Get(console.URL + "/api/session"); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("untrusted Console = %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("a request reached a Console whose certificate is not trusted: %d", requests.Load())
	}
}

func TestConsoleTransportIgnoresEnvironmentProxies(t *testing.T) {
	proxy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	var proxied atomic.Int32
	go func() {
		for {
			connection, err := proxy.Accept()
			if err != nil {
				return
			}
			proxied.Add(1)
			_ = connection.Close()
		}
	}()
	t.Setenv("HTTPS_PROXY", "http://"+proxy.Addr().String())
	t.Setenv("HTTP_PROXY", "http://"+proxy.Addr().String())

	console, _ := countingConsole(t)
	origin, _ := url.Parse(console.URL)
	response, err := (&http.Client{Transport: NewConsoleTransport(origin, rootsOf(console))}).Get(console.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if proxied.Load() != 0 {
		t.Fatalf("the environment proxy received %d connections", proxied.Load())
	}
}

// independentRoots returns a pool holding only a CA generated for this test, unrelated to httptest's certificate.
func independentRoots(t *testing.T) *x509.CertPool {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "other test CA"}, IsCA: true, BasicConstraintsValid: true,
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(certificate)
	return roots
}
