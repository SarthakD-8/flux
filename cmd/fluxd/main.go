
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SarthakD-8/flux/internal/daemon"
)

func main() {
	logger := slog.New(
		slog.NewTextHandler(os.Stdout, nil),
	)

	server := daemon.NewServer(
		"127.0.0.1:7331",
		logger,
	)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	done := make(chan error, 1)

	go func() {
		done <- server.Start()
	}()

	select {
	case err := <-done:
		if err != nil {
			logger.Error("Daemon failed", "error", err)
			os.Exit(1)
		}

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("Shutdown failed", "error", err)
			os.Exit(1)
		}

		if err := <-done; err != nil {
			logger.Error("Daemon stopped with error", "error", err)
			os.Exit(1)
		}
	}
}
