// Command kafka3o-ui serves the Kafka3O console. This file is the composition root: it wires the configuration,
// adapters, middleware and routes, and holds no other logic.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/misterkafkagod/Kafka3O-UI/internal/config"
	"github.com/misterkafkagod/Kafka3O-UI/internal/server"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.NewLoadConfig().Execute(os.Getenv)
	if err != nil {
		log.Error("console server not started: invalid configuration", "error", err.Error())
		os.Exit(1)
	}
	// Routes arrive in T136.3.
	var servers []*http.Server
	for _, listener := range settings.Listeners {
		built, err := server.NewServer(listener, http.NotFoundHandler())
		if err != nil {
			log.Error("console server not started", "error", err.Error())
			os.Exit(1)
		}
		servers = append(servers, built)
	}
	if err := server.NewListen(log).Execute(ctx, servers); err != nil {
		log.Error("console server failed", "error", err.Error())
		os.Exit(1)
	}
}
