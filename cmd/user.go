/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/spf13/cobra"
)

// userCmd represents the user command
var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage caisson users",
	Long: `Add, list and remove the users who can sign in to caisson.

User 1 is the built-in system user. It owns the seed data and can't be removed.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("user called")
	},
}

func PrintUser(user store.AppUser) {

}

func init() {
	rootCmd.AddCommand(userCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// userCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// userCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
