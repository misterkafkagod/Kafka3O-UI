// Package console is the only package that talks to the Console: its transport here, and from M27 the adapter
// that implements the repositories.
package console

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

// LoadConsoleRoots reads the PEM bundle that is the only trust anchor for the Console's certificate; system roots
// are never used.
func LoadConsoleRoots(path string) (*x509.CertPool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the Console CA file: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		return nil, errors.New("the Console CA file has no certificates")
	}
	return roots, nil
}
