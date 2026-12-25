// Package server builds and runs the console's HTTP servers.
package server

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"github.com/misterkafkagod/Kafka3O-UI/internal/config"
)

// Limits shared by every listener (TECH-SPEC "Go console", security design item 8).
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	maxHeaderBytes    = 16 << 10
)

// NewServer returns a server for listener with the console's timeouts. A listener with certificate files gets
// TLS 1.2 or later with that key pair, loaded now so a bad file fails before any socket opens.
func NewServer(listener config.Listener, handler http.Handler) (*http.Server, error) {
	server := &http.Server{
		Addr:              listener.Address,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
	if listener.CertFile == "" && listener.KeyFile == "" {
		return server, nil
	}
	pair, err := tls.LoadX509KeyPair(listener.CertFile, listener.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load the TLS certificate for %s: %w", listener.Address, err)
	}
	server.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}}
	return server, nil
}
