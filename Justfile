ROOT_DIR     := `git rev-parse --show-toplevel`
PROJECT_NAME := file_name(ROOT_DIR)

set dotenv-load

# Local Postgres, migrations and sqlc: just db <recipe>
mod db 'just/db.just'

# Run caisson locally or in containers: just app <recipe>
mod app 'just/app.just'

# Show the local settings loaded from .env
env:
	@echo "ROOT_DIR: {{ROOT_DIR}}"
	@echo "DB_NAME:  $DB_NAME"

# Run all tests, incl. DB integration tests against the local database: just test -run X -v
test *args:
	go test -race -count=1 ./... {{args}}

# Format all Go code in place and list the files that changed
fmt:
	gofmt -l -w .
