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
	Short: "Remove a user",
	Long: `Remove the user with the given ID and print the removed user.

The system user (ID 1) can't be removed, and neither can a user who has
created any records.

Example:
  caisson user remove --id 5`,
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
