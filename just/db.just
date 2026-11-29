# Local Postgres, migrations and sqlc. Run as `just db <recipe>`.

set dotenv-load
set working-directory := '..'

# Start Postgres
up:
	docker compose up -d
	docker compose ps

# Stop everything (Postgres and the app container); keeps your data
down:
	docker compose --profile '*' down

# Rebuild the database from scratch and apply all migrations (wipes local data)
fresh:
	docker compose --profile '*' down -v
	docker compose up -d --wait
	go run . migrate up

# Remove caisson's containers, networks and volumes, incl. orphans (wipes local data)
prune:
	docker compose --profile '*' down -v --remove-orphans

# Open a psql shell on the local database
psql:
	docker compose exec postgres psql -U $DB_USER -d $DB_NAME

# Run a migration command: just db migrate up|down|reset|status
migrate *args:
	go run . migrate {{args}}

# Regenerate Go code from internal/database/queries with sqlc
generate:
	go tool sqlc generate
