// Package db хранит данные приложения в SQLite; запросы сгенерированы sqlc из query.sql.
package db

//go:generate sqlc generate

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // драйвер sqlite без CGO (docs/adr/0003)
)

//go:embed schema.sql
var schema string

// Open открывает базу по пути path (каталог создаётся при необходимости) и применяет схему.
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
	return conn, nil
}
