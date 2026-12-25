package config

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
)

// ValidateListen enforces F73-B8: plain HTTP only on a loopback address; any other address needs both TLS files.
func ValidateListen(listener Listener) error {
	host, port, err := net.SplitHostPort(listener.Address)
	if err != nil {
		return errors.New("the listen address must be host:port")
	}
	if number, err := strconv.Atoi(port); err != nil || number < 1 || number > 65535 {
		return errors.New("the listen port must be 1–65535")
	}
	if listener.CertFile != "" || listener.KeyFile != "" {
		if listener.CertFile == "" || listener.KeyFile == "" {
			return errors.New("a TLS listener needs both a certificate file and a key file")
		}
		return nil
	}
	if !isLoopback(host) {
		return errors.New("plain HTTP is allowed only on a loopback address; use TLS for " + listener.Address)
	}
	return nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && address.IsLoopback()
}
