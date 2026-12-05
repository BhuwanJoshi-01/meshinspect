// Command server runs the MeshInspect API.
package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/config"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/db"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/httpapi"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if config.IsDevJWTSecret(cfg.JWTSecret) {
		logger.Warn("using the built-in development JWT secret; set MI_JWT_SECRET for anything real")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	dbConn, err := db.Open(ctx, cfg.DatabaseURL, cfg.MigrationsDir)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer dbConn.Close()
	logger.Info("database ready and migrated", "dir", cfg.MigrationsDir)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewServer(dbConn, cfg, []byte(cfg.JWTSecret)).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		log.Fatalf("server error: %v", err)
	case sig := <-stop:
		logger.Info("shutdown signal received", "signal", sig.String())
	}

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped cleanly")
}
