// Package store opens a read-only connection to beets sqlite database.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/mstcl/beetdrop/internal/db"
	_ "modernc.org/sqlite"
)

// Store wraps a read-only connection to the db.
type Store struct {
	Queries *db.Queries
	Conn    *sql.DB
}

// Open opens the beet db read-only and runs the pragmas needed to
// coexist with a live beets process.
func Open(path string) (*Store, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("open library database: path not found: %s", path)
	}

	if info.IsDir() {
		return nil, fmt.Errorf("open library database: path is a directory, not a file: %s", path)
	}

	dsn := fmt.Sprintf(
		"file:%s?mode=ro&_pragma=busy_timeout(5000)&_pragma=query_only(1)",
		url.PathEscape(path),
	)

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open library database: %w", err)
	}

	conn.SetMaxOpenConns(8)
	conn.SetMaxIdleConns(8)
	conn.SetConnMaxLifetime(0)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.PingContext(ctx); err != nil {
		conn.Close()

		return nil, fmt.Errorf("ping library database: %w", err)
	}

	return &Store{
		Queries: db.New(conn),
		Conn:    conn,
	}, nil
}

// Close closes the underlying connection.
func (s *Store) Close() error {
	if s == nil || s.Conn == nil {
		return nil
	}

	return s.Conn.Close()
}
