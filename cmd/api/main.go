package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gitgotgon/go-shorter/internal/config"
	apphttp "github.com/gitgotgon/go-shorter/internal/http"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)

	// Errors in run() propogate to here to be logged
	// wrap errors as they travel up the call stack, and log them once at the appropriate boundary.
	if err := run(logger); err != nil {
		logger.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	logger.Info("application starting")

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	router := apphttp.NewRouter()

	server := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.HTTPPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Cancel this context when the process receives SIGINT or SIGTERM
	ctx, stop := signal.NotifyContext(
		context.Background(),
		// Ctrl-c, interactive interruption by a user
		os.Interrupt,
		// kill <pid>, tells the process to shut down gracefully, commonly send by OS, service manager, or kill <pid>
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("HTTP server starting", "addr", server.Addr)
		// ListenAndServe Always return an error.
		serverErrors <- server.ListenAndServe()
	}()

	// select on stop signal in [ctx] or serverErrors (which inlcude both normal shutdown and server errors).
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}
		return nil

	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	// Shutdown phase: the begginning of the end.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close() // forcefully close all remaining connections.
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	logger.Info("HTTP server stopped gracefully")
	return nil
}
