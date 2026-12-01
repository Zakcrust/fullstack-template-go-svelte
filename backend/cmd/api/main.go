// Command api is the composition root: it builds concrete types and wires them.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"example.com/app/backend/internal/health"
	"example.com/app/backend/internal/platform/config"
	"example.com/app/backend/internal/platform/httpx"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}
	log := httpx.NewLogger(cfg.Env)

	mux := http.NewServeMux()
	health.NewHandler().Register(mux)
	// Register new modules here, e.g. orders.NewHandler(orders.NewService(store)).Register(mux)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := httpx.Serve(ctx, log, cfg.Addr(), httpx.Chain(mux, log)); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
