// Zen Drift — single-binary server: embedded game files plus the Hall of
// Legends API. `go build -o zendrift .` produces one file with no runtime
// dependencies beyond libc.
package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/kiran-mondal/zen-drift/internal/api"
)

// envInt reads a positive integer setting, falling back to def.
func envInt(key string, def int) int {
	if raw := os.Getenv(key); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil && value > 0 {
			return value
		}
	}
	return def
}

//go:embed all:public
var embedded embed.FS

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	static, err := fs.Sub(embedded, "public")
	if err != nil {
		logger.Error("embedded public files missing", "err", err)
		os.Exit(1)
	}

	handler := api.New(api.Options{
		Static:         static,
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Logger:         logger,
		WritePerMinute: envInt("WRITE_PER_MINUTE", 20),
		ReadPerMinute:  envInt("READ_PER_MINUTE", 120),
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("Zen Drift listening", "addr", "http://localhost:"+port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("shutdown", "err", err)
	}
	logger.Info("stopped")
}
