package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/TylerDurham/caisson/internal/auth"
	"github.com/TylerDurham/caisson/internal/database"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/TylerDurham/caisson/internal/server"
)

const defaultAddr = ":8080"

var (
	fServeAddr    string
	fServeMigrate bool
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run the caisson web server",
	Long: `Run the caisson web server.

By default, pending database migrations are applied before the server starts
listening, so upgrading caisson is just restarting it with a newer version.

Settings (flags take precedence over environment variables):
  --addr      CAISSON_ADDR          address to listen on (default ":8080")
  --migrate   CAISSON_AUTO_MIGRATE  apply migrations on startup (default true)

Database connection settings come from DB_HOST, DB_PORT, DB_NAME, DB_USER,
DB_PASSWORD and DB_SSLMODE.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		log := newLogger()

		// Stop on Ctrl-C locally and on SIGTERM from `docker stop`.
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		if fServeMigrate {
			if err := migrateUp(ctx, log); err != nil {
				return err
			}
		}

		// The pool loads the custom enum types on connect, so it must be
		// created after migrating.
		pool, err := database.NewPool(ctx)
		if err != nil {
			return err
		}
		defer pool.Close()

		authSvc := auth.NewService(pool)
		go pruneSessions(ctx, authSvc, log)

		srv := &http.Server{
			Addr:              fServeAddr,
			Handler:           server.New(pool, store.New(pool), authSvc, log).Handler(),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       2 * time.Minute,
		}

		errc := make(chan error, 1)
		go func() {
			log.Info("listening", "addr", fServeAddr, "version", version)
			errc <- srv.ListenAndServe()
		}()

		select {
		case err := <-errc:
			return fmt.Errorf("server: %w", err)
		case <-ctx.Done():
		}

		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		log.Info("stopped")
		return nil
	},
}

// pruneSessions deletes expired sessions at startup and then hourly, until
// ctx is cancelled.
func pruneSessions(ctx context.Context, a *auth.Service, log *slog.Logger) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if n, err := a.PruneExpired(ctx); err != nil && ctx.Err() == nil {
			log.Warn("pruning expired sessions failed", "err", err)
		} else if n > 0 {
			log.Info("pruned expired sessions", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// migrateUp applies pending migrations using a short-lived database/sql
// connection, which works even when the database is empty.
func migrateUp(ctx context.Context, log *slog.Logger) error {
	db, err := database.Open(ctx)
	if err != nil {
		return err
	}
	defer db.Close()

	p, err := database.NewMigrator(db)
	if err != nil {
		return err
	}
	results, err := p.Up(ctx)
	for _, r := range results {
		log.Info("applied migration", "file", r.Source.Path, "duration", r.Duration.Round(time.Millisecond).String())
	}
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if len(results) == 0 {
		log.Info("database schema is up to date")
	}
	return nil
}

// newLogger logs readable text in a terminal and JSON otherwise (for
// example in a container), at debug level when CAISSON_DEBUG is set.
func newLogger() *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if v, _ := strconv.ParseBool(os.Getenv("CAISSON_DEBUG")); v {
		opts.Level = slog.LevelDebug
	}
	var h slog.Handler = slog.NewJSONHandler(os.Stderr, opts)
	if term.IsTerminal(int(os.Stderr.Fd())) {
		h = slog.NewTextHandler(os.Stderr, opts)
	}
	return slog.New(h)
}

// envBool returns the boolean value of key, or fallback when it is unset or invalid.
func envBool(key string, fallback bool) bool {
	if v, err := strconv.ParseBool(os.Getenv(key)); err == nil {
		return v
	}
	return fallback
}

func envString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func init() {
	// Environment fallbacks are resolved in PreRun, not here: init runs before
	// main loads .env.
	serveCmd.Flags().StringVar(&fServeAddr, "addr", defaultAddr, "address to listen on (env CAISSON_ADDR)")
	serveCmd.Flags().BoolVar(&fServeMigrate, "migrate", true, "apply pending migrations on startup (env CAISSON_AUTO_MIGRATE)")
	serveCmd.PreRun = func(cmd *cobra.Command, _ []string) {
		if !cmd.Flags().Changed("addr") {
			fServeAddr = envString("CAISSON_ADDR", defaultAddr)
		}
		if !cmd.Flags().Changed("migrate") {
			fServeMigrate = envBool("CAISSON_AUTO_MIGRATE", true)
		}
	}
	rootCmd.AddCommand(serveCmd)
}
