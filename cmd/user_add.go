/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TylerDurham/caisson/internal/database"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

var name string
var canLogin bool

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "A brief description of your command",
	Args:  cobra.ExactArgs(1),
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("user add called")
		emailAddress := args[0]

		ctx := context.Background()

		pool, err := database.NewPool(ctx)

		if err != nil {
			log.Fatal(err)
		}

		defer pool.Close()

		if name == "" {
			name = emailAddress
		}

		password, err := promptPassword(fmt.Sprintf("enter password for '%s':", name))
		if err != nil {
			log.Fatalf("could not get password: %v", err)
		}

		// Never store the password itself. bcrypt salts the hash and limits
		// passwords to 72 bytes (longer ones return an error here).
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("could not hash password: %v", err)
		}

		q := store.New(pool)
		user, err := q.InsertUser(ctx, store.InsertUserParams{
			EmailAddress: emailAddress,
			Name:         name,
			CanLogin:     canLogin,
			PasswordHash: string(hash),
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

func init() {
	userCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	addCmd.Flags().StringVarP(&name, "name", "n", "", "The name of the user.")
	addCmd.Flags().BoolVarP(&canLogin, "login", "l", true, "")

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
