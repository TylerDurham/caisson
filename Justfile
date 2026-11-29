ROOT_DIR     := `git rev-parse --show-toplevel`
PROJECT_NAME := file_name(ROOT_DIR)

set dotenv-load

down:
	docker compose down -v

up:
	docker compose up -d
	docker compose ps

env:
  echo "ROOT_DIR: {{ROOT_DIR}}"
  echo "DB_NAME: $DB_NAME"

# Remove caisson's containers, networks and volumes, incl. orphans (wipes local data)
prune:
	docker compose down -v --remove-orphans

psql:
	docker compose exec postgres psql -U $DB_USER -d $DB_NAME

# Run a migration command against the local database: just migrate up|down|reset|status
migrate *args:
	go run . migrate {{args}}

# Rebuild the local database from scratch (wipes local data)
fresh: down
	docker compose up -d --wait
	go run . migrate up

# Regenerate Go code from internal/database/queries with sqlc
generate:
	go tool sqlc generate

# Run all tests, incl. DB integration tests against the local database: just test -run X -v
test *args:
	go test -race -count=1 ./... {{args}}

# Format all Go code in place and list the files that changed
fmt:
	gofmt -l -w .

# Run the web server locally (applies pending migrations first)
serve *args:
	go run . serve {{args}}

# Build the caisson container image, tagged caisson:local
image:
	docker build --build-arg VERSION=$(git describe --tags --always --dirty) -t caisson:local .

# Run the full stack (Postgres + caisson) in containers, rebuilding the image
app:
	CAISSON_VERSION=$(git describe --tags --always --dirty) docker compose --profile app up -d --build --wait
	docker compose --profile app ps
