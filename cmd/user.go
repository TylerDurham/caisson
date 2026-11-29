package cmd

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/TylerDurham/caisson/internal/auth"
	"github.com/TylerDurham/caisson/internal/database"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/jackc/pgx/v5"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Cmd Flag variable references
var (
	fUserCanLogin    bool
	fUserIsAdmin     bool
	fUserID          int16
	fUserDisplayName string
)

// userCmd represents the user command
var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage caisson users",
	Long: `Add, list and remove the users who can sign in to caisson.

User 1 is the built-in system user. It owns the seed data and can't be removed.`,
}

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <email>",
	Short: "Add a user",
	Args:  cobra.ExactArgs(1),
	Long: `Add a user with the given email address. You are prompted for the
password, which is stored only as a bcrypt hash.

Use --admin to let the user manage other users from the web interface.

Example:
  caisson user add jane@example.com --name "Jane Doe" --admin`,
	Run: func(cmd *cobra.Command, args []string) {
		emailAddress := auth.NormalizeEmail(args[0])

		ctx := context.Background()

		pool, err := database.NewPool(ctx)

		if err != nil {
			log.Fatal(err)
		}

		defer pool.Close()

		if fUserDisplayName == "" {
			fUserDisplayName = emailAddress
		}

		password, err := promptPassword(fmt.Sprintf("enter password for '%s':", fUserDisplayName))
		if err != nil {
			log.Fatalf("could not get password: %v", err)
		}

		// Never store the password itself, only its bcrypt hash.
		hash, err := auth.HashPassword(password)
		if err != nil {
			log.Fatalf("could not use that password: %v", err)
		}

		q := store.New(pool)
		user, err := q.InsertUser(ctx, store.InsertUserParams{
			EmailAddress: emailAddress,
			Name:         fUserDisplayName,
			CanLogin:     fUserCanLogin,
			IsAdmin:      fUserIsAdmin,
			PasswordHash: hash,
		})

		if err != nil {
			log.Fatalf("could not create user: %v", err)
		}

		log.Printf("%+v", user)

	},
}

// promptPassword shows prompt on stderr and reads a password from stdin
// without echoing it. It returns an error if stdin is not a terminal.
func promptPassword(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", fmt.Errorf("stdin is not a terminal")
	}

	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr) // ReadPassword doesn't print the newline the user typed
	if err != nil {
		return "", fmt.Errorf("reading password: %w", err)
	}
	return string(b), nil
}

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all users",
	Long:  `List every user's ID, name, email address, whether they can sign in and whether they're an administrator.`,
	Run: func(cmd *cobra.Command, args []string) {

		ctx := context.Background()

		pool, err := database.NewPool(ctx)
		if err != nil {
			log.Fatal(err)
		}

		defer pool.Close()

		q := store.New(pool)

		users, err := q.ListUsers(ctx)
		if err != nil {
			log.Fatal(err)
		}

		for _, user := range users {
			fmt.Printf("%+v\n", user)
		}

	},
}

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a user",
	Long: `Remove the user with the given ID and print the removed user.

The system user (ID 1) can't be removed, and neither can a user who has
created any records.

Example:
  caisson user remove --id 5`,
	Run: func(cmd *cobra.Command, args []string) {

		ctx := context.Background()

		pool, err := database.NewPool(ctx)

		if err != nil {
			log.Fatal(err)
		}
		defer pool.Close()

		q := store.New(pool)

		user, err := q.DeleteUser(ctx, fUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			log.Fatalf("no user with id %d (the system user can't be deleted)", fUserID)
		} else if err != nil {
			log.Fatalf("could not delete user %d: %v", fUserID, err)
		}

		log.Printf("deleted user %d: %s <%s>", user.ID, user.Name, user.EmailAddress)
	},
}

func init() {
	rootCmd.AddCommand(userCmd)

	addCmd.Flags().StringVarP(&fUserDisplayName, "name", "n", "", "display name (defaults to the email address)")
	addCmd.Flags().BoolVarP(&fUserCanLogin, "login", "l", true, "allow the user to sign in (use --login=false to disable)")
	addCmd.Flags().BoolVar(&fUserIsAdmin, "admin", false, "make the user an administrator")

	removeCmd.Flags().Int16Var(&fUserID, "id", -1, "ID of the user to delete")
	removeCmd.MarkFlagRequired("id")

	userCmd.AddCommand(addCmd, listCmd, removeCmd)

}
