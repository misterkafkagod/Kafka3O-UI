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
	"github.com/misterkafkagod/Kafka3O-UI/internal/console"
	"github.com/misterkafkagod/Kafka3O-UI/internal/handler"
	"github.com/misterkafkagod/Kafka3O-UI/internal/middleware"
	"github.com/misterkafkagod/Kafka3O-UI/internal/present"
	"github.com/misterkafkagod/Kafka3O-UI/internal/relay"
	"github.com/misterkafkagod/Kafka3O-UI/internal/route"
	"github.com/misterkafkagod/Kafka3O-UI/internal/server"
	"github.com/misterkafkagod/Kafka3O-UI/web"
	"github.com/misterkafkagod/Kafka3O-UI/web/pages"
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
	roots, err := console.LoadConsoleRoots(settings.ConsoleCAFile)
	if err != nil {
		log.Error("console server not started", "error", err.Error())
		os.Exit(1)
	}
	transport := console.NewConsoleTransport(settings.ConsoleOrigin, roots)
	routes := server.NewRoutes(
		relay.NewConsoleAPIRelay(settings.ConsoleOrigin, transport),
		relay.NewServeReactBuild(os.DirFS(settings.ReactDir)),
		handler.NewGetStaticFile(web.StaticFiles(), route.StaticPath),
	)
	errorPage := handler.NewRenderErrorPage(middleware.RequestIDFrom, present.PresentErrorPage, pages.ErrorPage)
	root := server.NewHandler(routes, server.HandlerDeps{Log: log, ErrorPage: errorPage, Origins: settings.PublicOrigins})
	var servers []*http.Server
	for _, listener := range settings.Listeners {
		built, err := server.NewServer(listener, root)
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
