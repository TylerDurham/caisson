// Package dbtest gives integration tests their own freshly migrated database.
package dbtest

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TylerDurham/caisson/internal/database"
)

// New creates an empty database next to the one in DB_NAME, applies all
// migrations, points DB_NAME at it for the rest of the test and returns a
// pool for it. The database is dropped when the test ends.
//
// The test is skipped when DB_NAME is unset. The DB_USER role needs
// permission to create databases (the compose Postgres user has it).
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("DB_NAME")
	if base == "" {
		t.Skip("DB_NAME not set; skipping database integration test")
	}
	ctx := context.Background()

	admin, err := database.NewPool(ctx)
	if err != nil {
		t.Fatalf("connect to %s: %v", base, err)
	}
	defer admin.Close()

	name := fmt.Sprintf("%s_test_%s", base, rand.Text()[:10])
	ident := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+ident); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	// Cleanups run last-registered first, so by the time this one runs the
	// test pool is closed and t.Setenv has restored DB_NAME to base.
	t.Cleanup(func() {
		cleanup, err := database.NewPool(context.Background())
		if err != nil {
			t.Logf("drop test database %s: %v", name, err)
			return
		}
		defer cleanup.Close()
		if _, err := cleanup.Exec(context.Background(), "DROP DATABASE "+ident+" WITH (FORCE)"); err != nil {
			t.Logf("drop test database %s: %v", name, err)
		}
	})

	t.Setenv("DB_NAME", name)
	db, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	m, err := database.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	pool, err := database.NewPool(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}
