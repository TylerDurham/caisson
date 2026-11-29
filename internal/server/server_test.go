package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/TylerDurham/caisson/internal/auth"
	"github.com/TylerDurham/caisson/internal/web"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

// fakeAuth accepts one email/password and one session token.
type fakeAuth struct {
	needsSetup bool
}

const (
	fakeEmail    = "jane@example.com"
	fakePassword = "correct horse"
	fakeToken    = "valid-token"
)

var fakeUser = auth.User{ID: 2, Name: "Jane", Email: fakeEmail}

func (f *fakeAuth) Login(_ context.Context, email, password, _ string) (string, auth.User, error) {
	if email == fakeEmail && password == fakePassword {
		return fakeToken, fakeUser, nil
	}
	return "", auth.User{}, auth.ErrInvalidCredentials
}

func (f *fakeAuth) Authenticate(_ context.Context, token string) (auth.User, error) {
	if token == fakeToken {
		return fakeUser, nil
	}
	return auth.User{}, auth.ErrNoSession
}

func (f *fakeAuth) Logout(context.Context, string) error { return nil }

func (f *fakeAuth) NeedsSetup(context.Context) (bool, error) { return f.needsSetup, nil }

func (f *fakeAuth) CreateFirstAdmin(context.Context, string, string, string, string) (string, auth.User, error) {
	if !f.needsSetup {
		return "", auth.User{}, auth.ErrAlreadySetUp
	}
	f.needsSetup = false
	return fakeToken, fakeUser, nil
}

func newTestServer(db Pinger, a Auth) http.Handler {
	return New(db, nil, a, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
}

func do(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(t *testing.T, h http.Handler, path string, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	}
	return do(t, h, req)
}

func postForm(path string, form url.Values) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	return req
}

func TestHealthz(t *testing.T) {
	// /healthz must not depend on the database.
	rec := get(t, newTestServer(fakePinger{err: errors.New("down")}, &fakeAuth{}), "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestReadyz(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"database up", nil, http.StatusOK},
		{"database down", errors.New("connection refused"), http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, newTestServer(fakePinger{err: tt.err}, &fakeAuth{}), "/readyz", "")
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			var body map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("body is not JSON: %v", err)
			}
		})
	}
}

func TestSignedOutRedirects(t *testing.T) {
	tests := []struct {
		name       string
		needsSetup bool
		path       string
		want       string
	}{
		{"home before setup", true, "/", "/setup"},
		{"login before setup", true, "/login", "/setup"},
		{"home after setup", false, "/", "/login"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, newTestServer(fakePinger{}, &fakeAuth{needsSetup: tt.needsSetup}), tt.path, "")
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != tt.want {
				t.Fatalf("got %d -> %q, want 303 -> %q", rec.Code, rec.Header().Get("Location"), tt.want)
			}
		})
	}
}

func TestSetupClosedAfterSetup(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{needsSetup: false})
	if rec := get(t, h, "/setup", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /setup status = %d, want 404", rec.Code)
	}
	form := url.Values{"name": {"Mallory"}, "email": {"m@example.com"}, "password": {"password123"}}
	if rec := do(t, h, postForm("/setup", form)); rec.Code != http.StatusNotFound {
		t.Fatalf("POST /setup status = %d, want 404", rec.Code)
	}
}

func TestPagesAndAPIWithSession(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{})
	rec := get(t, h, "/", fakeToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Welcome, Jane") {
		t.Fatalf("GET / status = %d, body = %.200s", rec.Code, rec.Body)
	}
	if rec := get(t, h, "/api/cartridges", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/cartridges without session = %d, want 401", rec.Code)
	}
	// A stale cookie is cleared and treated as signed out.
	rec = get(t, h, "/", "expired-token")
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("stale cookie: status = %d, Set-Cookie = %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
}

func TestLogin(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{})

	bad := do(t, h, postForm("/login", url.Values{"email": {fakeEmail}, "password": {"wrong"}}))
	if bad.Code != http.StatusUnauthorized || !strings.Contains(bad.Body.String(), "Incorrect email address or password") {
		t.Fatalf("bad password: status = %d", bad.Code)
	}

	ok := do(t, h, postForm("/login", url.Values{"email": {fakeEmail}, "password": {fakePassword}, "next": {"//evil.example/"}}))
	if ok.Code != http.StatusSeeOther || ok.Header().Get("Location") != "/" {
		t.Fatalf("login: got %d -> %q, want 303 -> /", ok.Code, ok.Header().Get("Location"))
	}
	c := ok.Result().Cookies()
	if len(c) != 1 || c[0].Name != sessionCookie || c[0].Value != fakeToken || !c[0].HttpOnly || c[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie = %+v", c)
	}
	if c[0].Secure {
		t.Error("cookie should not be Secure over plain HTTP")
	}
}

func TestLoginSecureCookieBehindHTTPSProxy(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{})
	req := postForm("/login", url.Values{"email": {fakeEmail}, "password": {fakePassword}})
	req.Header.Set("X-Forwarded-Proto", "https")
	c := do(t, h, req).Result().Cookies()
	if len(c) != 1 || !c[0].Secure {
		t.Fatalf("cookie behind HTTPS proxy should be Secure: %+v", c)
	}
}

func TestCrossSiteLoginRejected(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{})
	req := postForm("/login", url.Values{"email": {fakeEmail}, "password": {fakePassword}})
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if rec := do(t, h, req); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST status = %d, want 403", rec.Code)
	}
}

func TestLoginRateLimited(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{})
	var last int
	for range loginAttemptsPerMinute + 1 {
		last = do(t, h, postForm("/login", url.Values{"email": {fakeEmail}, "password": {"wrong"}})).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("attempt %d status = %d, want 429", loginAttemptsPerMinute+1, last)
	}
}

func TestSafeNext(t *testing.T) {
	tests := map[string]string{
		"":                       "/",
		"/":                      "/",
		"/firearms?page=2":       "/firearms?page=2",
		"//evil.example":         "/",
		"/\\evil.example":        "/",
		"https://evil.example/x": "/",
		"javascript:alert(1)":    "/",
		"firearms":               "/",
		"/ok\r\nSet-Cookie: x=1": "/",
	}
	for in, want := range tests {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStaticAssets(t *testing.T) {
	h := newTestServer(fakePinger{}, &fakeAuth{})
	for _, name := range []string{"htmx.min.js", "app.css"} {
		// Versioned URLs (what pages link to) are cached for good.
		rec := get(t, h, web.Asset(name), "")
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Fatalf("GET %s status = %d, %d bytes", web.Asset(name), rec.Code, rec.Body.Len())
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
			t.Errorf("%s Cache-Control = %q, want immutable", web.Asset(name), cc)
		}
		// Unversioned or outdated URLs must be revalidated.
		for _, u := range []string{"/static/" + name, "/static/" + name + "?v=old"} {
			if cc := get(t, h, u, "").Header().Get("Cache-Control"); cc != "no-cache" {
				t.Errorf("%s Cache-Control = %q, want no-cache", u, cc)
			}
		}
	}
	// Pages link to the versioned URLs.
	if body := get(t, h, "/", fakeToken).Body.String(); !strings.Contains(body, web.Asset("app.css")) {
		t.Error("page doesn't link to the versioned app.css")
	}
}
