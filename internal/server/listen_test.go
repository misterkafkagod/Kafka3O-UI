package server

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestListenStopsAllServersWhenContextEnds(t *testing.T) {
	first, second := freeAddress(t), freeAddress(t)
	servers := []*http.Server{{Addr: first, Handler: http.NotFoundHandler()}, {Addr: second, Handler: http.NotFoundHandler()}}
	var logs bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- NewListen(slog.New(slog.NewJSONHandler(&logs, nil))).Execute(ctx, servers) }()
	waitUntilServing(t, first)
	waitUntilServing(t, second)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Execute = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("servers did not stop within 5 s")
	}
	if strings.Count(logs.String(), "console server stopped") != 1 {
		t.Fatalf("log = %q", logs.String())
	}
	if _, err := net.DialTimeout("tcp", first, time.Second); err == nil {
		t.Fatal("the first server still accepts connections")
	}
}

func TestListenReturnsFirstServerError(t *testing.T) {
	healthy := freeAddress(t)
	servers := []*http.Server{{Addr: healthy, Handler: http.NotFoundHandler()}, {Addr: "not-an-address", Handler: http.NotFoundHandler()}}
	done := make(chan error, 1)
	go func() {
		done <- NewListen(slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))).Execute(context.Background(), servers)
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not-an-address") {
			t.Fatalf("Execute = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a failing server did not stop the others")
	}
	if _, err := net.DialTimeout("tcp", healthy, time.Second); err == nil {
		t.Fatal("the healthy server was not stopped")
	}
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

func waitUntilServing(t *testing.T, address string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if connection, err := net.DialTimeout("tcp", address, 100*time.Millisecond); err == nil {
			_ = connection.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s is not serving", address)
}
