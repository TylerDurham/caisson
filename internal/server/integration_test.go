package server_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/TylerDurham/caisson/internal/auth"
	"github.com/TylerDurham/caisson/internal/database/dbtest"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/TylerDurham/caisson/internal/server"
)

// TestAuthFlow walks through first-run setup, signing out and back in, and
// the API, against a fresh database. It runs only when DB_NAME is set.
func TestAuthFlow(t *testing.T) {
	pool := dbtest.New(t)
	h := server.New(pool, store.New(pool), auth.NewService(pool), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	ts := httptest.NewServer(h)
	defer ts.Close()

	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}

	get := func(path string) (*http.Response, string) {
		t.Helper()
		resp, err := c.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}
	post := func(path string, form url.Values) (*http.Response, string) {
		t.Helper()
		resp, err := c.PostForm(ts.URL+path, form)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}

	// A fresh install sends everyone to setup.
	if resp, _ := get("/"); resp.Request.URL.Path != "/setup" {
		t.Fatalf("fresh install: / ended at %s, want /setup", resp.Request.URL.Path)
	}
	if resp, _ := get("/api/cartridges"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("API before sign-in = %d, want 401", resp.StatusCode)
	}

	// Setup rejects a short password, then creates the admin and signs in.
	if resp, body := post("/setup", url.Values{"name": {"Jane"}, "email": {"Jane@Example.com"}, "password": {"short"}}); resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "at least 8") {
		t.Fatalf("short password: %d", resp.StatusCode)
	}
	resp, body := post("/setup", url.Values{"name": {"Jane"}, "email": {"Jane@Example.com"}, "password": {"correct horse"}})
	if resp.Request.URL.Path != "/" || !strings.Contains(body, "Welcome, Jane") {
		t.Fatalf("after setup: ended at %s (%d)", resp.Request.URL.Path, resp.StatusCode)
	}

	// Setup is closed now, and the API works with the session.
	if resp, _ := get("/setup"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("/setup after setup = %d, want 404", resp.StatusCode)
	}
	if resp, _ := get("/api/cartridges"); resp.StatusCode != http.StatusOK {
		t.Fatalf("API with session = %d, want 200", resp.StatusCode)
	}

	// Sign out ends the session.
	if resp, _ := post("/logout", nil); resp.Request.URL.Path != "/login" {
		t.Fatalf("after logout: ended at %s", resp.Request.URL.Path)
	}
	if resp, _ := get("/"); resp.Request.URL.Path != "/login" {
		t.Fatalf("after logout: / ended at %s, want /login", resp.Request.URL.Path)
	}
	var sessions int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM session").Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("sessions after logout = %d (%v), want 0", sessions, err)
	}

	// Unknown email and wrong password give the same message.
	_, unknown := post("/login", url.Values{"email": {"nobody@example.com"}, "password": {"correct horse"}})
	_, wrong := post("/login", url.Values{"email": {"jane@example.com"}, "password": {"wrong password"}})
	for _, b := range []string{unknown, wrong} {
		if !strings.Contains(b, "Incorrect email address or password.") {
			t.Fatal("failed sign-in should say 'Incorrect email address or password.'")
		}
	}

	// Signing in (email in any case) returns to the requested page.
	resp, _ = post("/login", url.Values{"email": {"JANE@example.com"}, "password": {"correct horse"}, "next": {"/api/cartridges"}})
	if resp.StatusCode != http.StatusOK || resp.Request.URL.Path != "/api/cartridges" {
		t.Fatalf("login with next: ended at %s (%d)", resp.Request.URL.Path, resp.StatusCode)
	}

	// The cookie holds a token; the database only has its hash.
	u, _ := url.Parse(ts.URL)
	var token string
	for _, ck := range jar.Cookies(u) {
		if ck.Name == "caisson_session" {
			token = ck.Value
		}
	}
	var stored int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM session WHERE token_hash = convert_to($1, 'UTF8')", token).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("raw token found in session table (%d, %v)", stored, err)
	}

	// Disabling the user ends their existing session.
	if _, err := pool.Exec(t.Context(), "UPDATE app_user SET can_login = false WHERE lower(email_address) = 'jane@example.com'"); err != nil {
		t.Fatal(err)
	}
	if resp, _ := get("/api/cartridges"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("API after disabling user = %d, want 401", resp.StatusCode)
	}
}
