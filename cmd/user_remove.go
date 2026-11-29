/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/TylerDurham/caisson/internal/database"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/jackc/pgx/v5"
	"github.com/spf13/cobra"
)

var id int16

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("user remove called")

		ctx := context.Background()

		pool, err := database.NewPool(ctx)

		if err != nil {
			log.Fatal(err)
		}
		defer pool.Close()

		q := store.New(pool)

		user, err := q.DeleteUser(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			log.Fatalf("no user with id %d (the system user can't be deleted)", id)
		} else if err != nil {
			log.Fatalf("could not delete user %d: %v", id, err)
		}

		log.Printf("deleted user %d: %s <%s>", user.ID, user.Name, user.EmailAddress)
	},
}

func init() {
	userCmd.AddCommand(removeCmd)

	removeCmd.Flags().Int16Var(&id, "id", -1, "ID of the user to delete")
	removeCmd.MarkFlagRequired("id")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// removeCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// removeCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
