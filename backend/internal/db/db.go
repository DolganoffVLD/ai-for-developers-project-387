// Package db хранит данные приложения в SQLite; запросы сгенерированы sqlc из query.sql.
package db

//go:generate sqlc generate

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // драйвер sqlite без CGO (docs/adr/0003)
)

var (
	//go:embed schema.sql
	schema string
	//go:embed seed.sql
	seed string
)

// Open открывает базу по пути path (каталог создаётся при необходимости), применяет схему
// и на пустой базе создаёт демо-типы встреч.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create database dir: %w", err)
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// Одно соединение: SQLite всё равно пишет последовательно, а так не бывает SQLITE_BUSY.
	conn.SetMaxOpenConns(1)
	if _, err := conn.ExecContext(ctx, schema); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	if err := ensureGuestComment(ctx, conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if _, err := conn.ExecContext(ctx, seed); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("seed demo data: %w", err)
	}
	return conn, nil
}

// ensureGuestComment добавляет колонку комментария в базу старой схемы:
// CREATE TABLE IF NOT EXISTS не меняет уже существующую таблицу. Идемпотентно —
// на свежей базе колонка уже есть, и повторное открытие ничего не делает.
func ensureGuestComment(ctx context.Context, conn *sql.DB) error {
	var found int
	err := conn.QueryRowContext(ctx,
		"SELECT 1 FROM pragma_table_info('bookings') WHERE name = 'guest_comment'").Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = conn.ExecContext(ctx, "ALTER TABLE bookings ADD COLUMN guest_comment TEXT NOT NULL DEFAULT ''")
	}
	if err != nil {
		return fmt.Errorf("add guest_comment column: %w", err)
	}
	return nil
}
