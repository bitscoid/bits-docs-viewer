// Command bits-docs-viewer serves the BITS markdown document collections over HTTP.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bits-docs-viewer/internal/config"
	"bits-docs-viewer/internal/web"
)

// buildVersion diisi saat rilis lewat -ldflags "-X main.buildVersion=<commit>";
// "dev" berarti build lokal yang tidak dirilis.
var buildVersion = "dev"

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("konfigurasi tidak valid", "err", err)
		os.Exit(1)
	}

	app := web.New(cfg, logger)
	go app.Warm()

	server := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- server.ListenAndServe() }()
	logger.Info("server listening",
		"addr", server.Addr,
		"docs_dir", cfg.DocsDir,
		"version", buildVersion,
	)

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server berhenti", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutdown diminta")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "err", err)
	}
}
