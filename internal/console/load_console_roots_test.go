package console

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConsoleRootsReadsAPEMBundle(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	path := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	if roots, err := LoadConsoleRoots(path); err != nil || roots == nil {
		t.Fatalf("roots = %v, %v", roots, err)
	}
}

func TestLoadConsoleRootsRefusesAFileWithoutCertificates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(path, []byte("not a certificate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConsoleRoots(path); err == nil {
		t.Fatal("a file without certificates was accepted")
	}
}

func TestLoadConsoleRootsRefusesAMissingFile(t *testing.T) {
	if _, err := LoadConsoleRoots(filepath.Join(t.TempDir(), "missing.crt")); err == nil {
		t.Fatal("a missing file was accepted")
	}
}
