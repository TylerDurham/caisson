// Package auth handles passwords, login sessions and first-run setup.
// It knows nothing about HTTP; internal/server handles cookies and pages.
package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TylerDurham/caisson/internal/database/store"
)

const (
	// SessionLifetime is how long a session lasts without being used.
	SessionLifetime = 30 * 24 * time.Hour
	// touchInterval limits how often a session's expiry is pushed back,
	// so most requests don't write to the database.
	touchInterval = time.Hour
	// setupLockID is the Postgres advisory lock key that serializes
	// first-run setup.
	setupLockID = 0x6361697373 // "caiss"
)

var (
	ErrInvalidCredentials = errors.New("incorrect email address or password")
	ErrNoSession          = errors.New("no valid session")
	ErrAlreadySetUp       = errors.New("caisson is already set up")
	ErrEmailTaken         = errors.New("a user with that email address already exists")
)

// User is a signed-in user.
type User struct {
	ID      int16
	Name    string
	Email   string
	IsAdmin bool
}

// Service implements login, sessions and first-run setup.
type Service struct {
	pool *pgxpool.Pool
	q    *store.Queries
	now  func() time.Time
}

// NewService returns a Service backed by pool.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: store.New(pool), now: time.Now}
}

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Login checks an email address and password and starts a session. It
// returns the session token to put in the cookie. Unknown emails, wrong
// passwords and users who can't sign in all return ErrInvalidCredentials.
func (s *Service) Login(ctx context.Context, email, password, userAgent string) (string, User, error) {
	row, err := s.q.GetLoginUserByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, pgx.ErrNoRows) {
		CheckPassword(dummyHash(), password) // spend the same time as a real check
		return "", User{}, ErrInvalidCredentials
	}
	if err != nil {
		return "", User{}, err
	}
	if !CheckPassword(row.PasswordHash, password) || !row.CanLogin {
		return "", User{}, ErrInvalidCredentials
	}

	user := User{ID: row.ID, Name: row.Name, Email: row.EmailAddress, IsAdmin: row.IsAdmin}
	token, err := s.startSession(ctx, s.q, user.ID, userAgent)
	if err != nil {
		return "", User{}, err
	}
	return token, user, nil
}

func (s *Service) startSession(ctx context.Context, q *store.Queries, userID int16, userAgent string) (string, error) {
	token := newToken()
	err := q.CreateSession(ctx, store.CreateSessionParams{
		TokenHash: hashToken(token),
		UserID:    userID,
		ExpiresOn: s.now().Add(SessionLifetime),
		UserAgent: pgtype.Text{String: userAgent, Valid: userAgent != ""},
	})
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	if err := q.SetLastLogin(ctx, userID); err != nil {
		return "", fmt.Errorf("record login: %w", err)
	}
	return token, nil
}

// Authenticate returns the user for a session token, or ErrNoSession if the
// token is unknown or expired or the user can no longer sign in. Using a
// session pushes its expiry back (at most once per touchInterval).
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrNoSession
	}
	hash := hashToken(token)
	row, err := s.q.GetSessionUser(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, err
	}
	if s.now().Sub(row.LastSeenOn) > touchInterval {
		err := s.q.TouchSession(ctx, store.TouchSessionParams{
			TokenHash: hash,
			ExpiresOn: s.now().Add(SessionLifetime),
		})
		if err != nil {
			return User{}, fmt.Errorf("extend session: %w", err)
		}
	}
	return User{ID: row.ID, Name: row.Name, Email: row.EmailAddress, IsAdmin: row.IsAdmin}, nil
}

// Logout ends the session for token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.q.DeleteSession(ctx, hashToken(token))
}

// NeedsSetup reports whether no user can sign in yet, in which case the web
// interface offers first-run setup.
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.q.CountLoginUsers(ctx)
	return n == 0, err
}

// CreateFirstAdmin creates the first admin account and signs it in. It
// fails with ErrAlreadySetUp if any user can already sign in, so two
// simultaneous setup submissions can't both succeed.
func (s *Service) CreateFirstAdmin(ctx context.Context, name, email, password, userAgent string) (string, User, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return "", User{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", User{}, err
	}
	defer tx.Rollback(ctx) // no-op after Commit

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(setupLockID)); err != nil {
		return "", User{}, fmt.Errorf("lock setup: %w", err)
	}
	q := s.q.WithTx(tx)
	n, err := q.CountLoginUsers(ctx)
	if err != nil {
		return "", User{}, err
	}
	if n > 0 {
		return "", User{}, ErrAlreadySetUp
	}

	row, err := q.InsertUser(ctx, store.InsertUserParams{
		Name:         strings.TrimSpace(name),
		EmailAddress: NormalizeEmail(email),
		CanLogin:     true,
		IsAdmin:      true,
		PasswordHash: hash,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return "", User{}, ErrEmailTaken
		}
		return "", User{}, fmt.Errorf("create user: %w", err)
	}
	token, err := s.startSession(ctx, q, row.ID, userAgent)
	if err != nil {
		return "", User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", User{}, err
	}
	return token, User{ID: row.ID, Name: row.Name, Email: row.EmailAddress, IsAdmin: row.IsAdmin}, nil
}

// PruneExpired deletes expired sessions and returns how many were removed.
func (s *Service) PruneExpired(ctx context.Context) (int64, error) {
	return s.q.DeleteExpiredSessions(ctx)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
