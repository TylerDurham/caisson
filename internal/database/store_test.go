package database_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/TylerDurham/caisson/internal/database"
	"github.com/TylerDurham/caisson/internal/database/store"
)

// newQueries connects to the database described by the DB_* environment
// variables. The test is skipped when DB_NAME is unset, so `go test ./...`
// still works without a database. The database must already be migrated.
func newQueries(t *testing.T) *store.Queries {
	t.Helper()
	if os.Getenv("DB_NAME") == "" {
		t.Skip("DB_NAME not set; skipping database integration test")
	}
	pool, err := database.NewPool(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return store.New(pool)
}

func TestManufacturerCategoryArray(t *testing.T) {
	q := newQueries(t)
	ctx := context.Background()

	firearm, err := q.ListManufacturersByCategory(ctx, store.ManufacturerCategoryFirearm)
	if err != nil {
		t.Fatal(err)
	}
	if len(firearm) == 0 {
		t.Fatal("expected seeded firearm manufacturers")
	}

	sig, err := q.GetManufacturerBySlug(ctx, "sig-sauer")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []store.ManufacturerCategory{
		store.ManufacturerCategoryAmmunition,
		store.ManufacturerCategoryFirearm,
		store.ManufacturerCategoryOptic,
	} {
		if !slices.Contains(sig.Category, want) {
			t.Errorf("Sig Sauer categories = %v, missing %q", sig.Category, want)
		}
	}
}

func TestListCompatibleCartridges(t *testing.T) {
	q := newQueries(t)
	ctx := context.Background()

	nato, err := q.GetCartridgeByName(ctx, "5.56x45mm NATO")
	if err != nil {
		t.Fatal(err)
	}
	if nato.Category != store.CartridgeCategoryCenterfire {
		t.Errorf("5.56 NATO category = %q, want centerfire", nato.Category)
	}

	compat, err := q.ListCompatibleCartridges(ctx, nato.ID)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(compat))
	for i, c := range compat {
		names[i] = c.Name
	}
	if !slices.Contains(names, ".223 Remington") {
		t.Errorf("5.56 NATO chamber should accept .223 Remington, got %v", names)
	}
}
