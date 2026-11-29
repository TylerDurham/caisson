package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
)

// Open connects to Postgres using the DB_* environment variables
// (DB_HOST, DB_PORT, DB_NAME, DB_USER, DB_PASSWORD) and verifies the connection.
func Open(ctx context.Context) (*sql.DB, error) {
	name := os.Getenv("DB_NAME")
	user := os.Getenv("DB_USER")
	if name == "" || user == "" {
		return nil, fmt.Errorf("DB_NAME and DB_USER must be set")
	}

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, os.Getenv("DB_PASSWORD")),
		Host:     net.JoinHostPort(getenv("DB_HOST", "localhost"), getenv("DB_PORT", "5432")),
		Path:     name,
		RawQuery: url.Values{"sslmode": {getenv("DB_SSLMODE", "disable")}}.Encode(),
	}

	db, err := sql.Open("pgx", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return db, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
