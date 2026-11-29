package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/TylerDurham/caisson/internal/database"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/TylerDurham/caisson/internal/server"
)

// TestAPIAgainstDatabase runs only when DB_NAME is set, against a migrated database.
func TestAPIAgainstDatabase(t *testing.T) {
	if os.Getenv("DB_NAME") == "" {
		t.Skip("DB_NAME not set; skipping database integration test")
	}
	pool, err := database.NewPool(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	h := server.New(pool, store.New(pool), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()

	for _, path := range []string{"/api/manufacturers", "/api/cartridges"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
			var rows []map[string]any
			if err := json.NewDecoder(rec.Body).Decode(&rows); err != nil {
				t.Fatal(err)
			}
			if len(rows) == 0 {
				t.Fatal("expected seeded rows")
			}
		})
	}
}
