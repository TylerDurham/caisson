package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
)

// customTypes are the Postgres enums (and their array forms) that pgx must
// know about to scan columns like manufacturer.category. "_name" is
// Postgres's name for the array type of "name".
var customTypes = []string{
	"manufacturer_category",
	"_manufacturer_category",
	"cartridge_category",
	"_cartridge_category",
}

// NewPool returns a pgx connection pool for application queries (see the
// store package). The schema must already be migrated, because every new
// connection loads the custom enum types.
func NewPool(ctx context.Context) (*pgxpool.Pool, error) {
	dsn, err := dsnFromEnv()
	if err != nil {
		return nil, err
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		types, err := conn.LoadTypes(ctx, customTypes)
		if err != nil {
			return fmt.Errorf("load custom types (has the database been migrated?): %w", err)
		}
		conn.TypeMap().RegisterTypes(types)
		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return pool, nil
}

// Open returns a database/sql connection for running migrations. Unlike
// NewPool it works against an empty database.
func Open(ctx context.Context) (*sql.DB, error) {
	dsn, err := dsnFromEnv()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return db, nil
}

// dsnFromEnv builds a connection string from DB_HOST, DB_PORT, DB_NAME,
// DB_USER, DB_PASSWORD and DB_SSLMODE.
func dsnFromEnv() (string, error) {
	name := os.Getenv("DB_NAME")
	user := os.Getenv("DB_USER")
	if name == "" || user == "" {
		return "", fmt.Errorf("DB_NAME and DB_USER must be set")
	}
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, os.Getenv("DB_PASSWORD")),
		Host:     net.JoinHostPort(getenv("DB_HOST", "localhost"), getenv("DB_PORT", "5432")),
		Path:     name,
		RawQuery: url.Values{"sslmode": {getenv("DB_SSLMODE", "disable")}}.Encode(),
	}
	return dsn.String(), nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
