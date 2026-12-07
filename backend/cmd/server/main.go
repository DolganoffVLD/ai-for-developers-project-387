// Команда server запускает приложение на 0.0.0.0:$PORT (по умолчанию 8080)
// с базой SQLite в $DATABASE_PATH (по умолчанию data/app.db).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/app"
	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/db"
	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "data/app.db"
	}
	conn, err := db.Open(context.Background(), dbPath)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	handler, err := app.NewHandler(web.Dist(), conn, time.Now)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              net.JoinHostPort("0.0.0.0", port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
