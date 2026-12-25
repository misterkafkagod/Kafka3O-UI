package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

const shutdownTimeout = 5 * time.Second

// Listen serves every server until the context ends or one of them fails, then stops all of them.
type Listen interface {
	Execute(ctx context.Context, servers []*http.Server) error
}

type listen struct {
	log *slog.Logger
}

// NewListen returns a Listen that reports the shutdown on log.
func NewListen(log *slog.Logger) Listen {
	return listen{log: log}
}

// Execute returns nil when the context ended, otherwise the first server's error.
func (l listen) Execute(ctx context.Context, servers []*http.Server) error {
	failed := make(chan error, len(servers))
	var running sync.WaitGroup
	for _, server := range servers {
		running.Add(1)
		go func() {
			defer running.Done()
			var err error
			if server.TLSConfig != nil {
				err = server.ListenAndServeTLS("", "")
			} else {
				err = server.ListenAndServe()
			}
			if !errors.Is(err, http.ErrServerClosed) {
				failed <- fmt.Errorf("serve %s: %w", server.Addr, err)
			}
		}()
	}
	var first error
	select {
	case <-ctx.Done():
	case first = <-failed:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	var stopErrors []error
	for _, server := range servers {
		if err := server.Shutdown(shutdown); err != nil {
			stopErrors = append(stopErrors, errors.Join(err, server.Close()))
		}
	}
	// Every server goroutine has returned before Execute does, so no socket outlives it.
	running.Wait()
	l.log.Info("console server stopped", "servers", len(servers), "failed", first != nil)
	return errors.Join(append([]error{first}, stopErrors...)...)
}
