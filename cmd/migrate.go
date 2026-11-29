package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"

	"github.com/TylerDurham/caisson/internal/database"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Manage database schema migrations",
	Long: `Apply or roll back the database migrations embedded in caisson.

Connection settings come from DB_HOST, DB_PORT, DB_NAME, DB_USER,
DB_PASSWORD and DB_SSLMODE.`,
}

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Apply all pending migrations",
	Args:  cobra.NoArgs,
	RunE: withMigrator(func(ctx context.Context, p *goose.Provider) error {
		results, err := p.Up(ctx)
		printResults(results...)
		if err == nil && len(results) == 0 {
			fmt.Println("no pending migrations")
		}
		return err
	}),
}

var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "Roll back the most recent migration",
	Args:  cobra.NoArgs,
	RunE: withMigrator(func(ctx context.Context, p *goose.Provider) error {
		result, err := p.Down(ctx)
		if result != nil {
			printResults(result)
		}
		return err
	}),
}

var migrateResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Roll back all migrations",
	Args:  cobra.NoArgs,
	RunE: withMigrator(func(ctx context.Context, p *goose.Provider) error {
		results, err := p.DownTo(ctx, 0)
		printResults(results...)
		return err
	}),
}

var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show which migrations have been applied",
	Args:  cobra.NoArgs,
	RunE: withMigrator(func(ctx context.Context, p *goose.Provider) error {
		statuses, err := p.Status(ctx)
		if err != nil {
			return err
		}
		for _, s := range statuses {
			applied := "pending"
			if s.State == goose.StateApplied {
				applied = s.AppliedAt.Local().Format(time.DateTime)
			}
			fmt.Printf("%-19s  %s\n", applied, s.Source.Path)
		}
		return nil
	}),
}

func withMigrator(fn func(context.Context, *goose.Provider) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, _ []string) error {
		ctx := cmd.Context()
		db, err := database.Open(ctx)
		if err != nil {
			return err
		}
		defer db.Close()

		p, err := database.NewMigrator(db)
		if err != nil {
			return err
		}
		return fn(ctx, p)
	}
}

func printResults(results ...*goose.MigrationResult) {
	for _, r := range results {
		fmt.Printf("%-4s  %s  (%s)\n", r.Direction, r.Source.Path, r.Duration.Round(time.Millisecond))
	}
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.AddCommand(migrateUpCmd, migrateDownCmd, migrateResetCmd, migrateStatusCmd)
}
