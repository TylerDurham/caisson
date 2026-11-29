/*
Copyright © 2026 Tyler Durham
*/
package main

import (
	"errors"
	"io/fs"
	"log"

	"github.com/TylerDurham/caisson/cmd"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env if present; ignore "not found" so prod (real env vars) still works.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("loading .env: %v", err)
	}

	cmd.Execute()
}
