package auth

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/TylerDurham/caisson/internal/database/dbtest"
)

// Simultaneous setup submissions: exactly one may create the first admin.
func TestCreateFirstAdminOnlyOnce(t *testing.T) {
	svc := NewService(dbtest.New(t))

	const n = 8
	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		succeeded int
	)
	for i := range n {
		wg.Go(func() {
			_, _, err := svc.CreateFirstAdmin(t.Context(), "Admin", fmt.Sprintf("admin%d@example.com", i), "correct horse", "test")
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				succeeded++
			case !errors.Is(err, ErrAlreadySetUp):
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
	wg.Wait()
	if succeeded != 1 {
		t.Fatalf("%d setups succeeded, want exactly 1", succeeded)
	}
	if needs, err := svc.NeedsSetup(t.Context()); err != nil || needs {
		t.Fatalf("NeedsSetup after setup = %v, %v", needs, err)
	}
}

func TestExpiredSessionRejected(t *testing.T) {
	pool := dbtest.New(t)
	svc := NewService(pool)
	if _, _, err := svc.CreateFirstAdmin(t.Context(), "Jane", "jane@example.com", "correct horse", ""); err != nil {
		t.Fatal(err)
	}
	token, _, err := svc.Login(t.Context(), "jane@example.com", "correct horse", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(t.Context(), token); err != nil {
		t.Fatalf("fresh session: %v", err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE session SET expires_on = now() - interval '1 minute'"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(t.Context(), token); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired session: err = %v, want ErrNoSession", err)
	}
	if n, err := svc.PruneExpired(t.Context()); err != nil || n != 2 {
		t.Fatalf("PruneExpired = %d, %v; want 2 (setup + login sessions)", n, err)
	}
}
