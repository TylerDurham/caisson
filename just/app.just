# Run caisson locally or in containers. Run as `just app <recipe>`.

set dotenv-load
set working-directory := '..'

# Run the web server locally (applies pending migrations first)
serve *args:
	go run . serve {{args}}

# Build the caisson container image, tagged caisson:local
image:
	docker build --build-arg VERSION=$(git describe --tags --always --dirty) -t caisson:local .

# Run the full stack (Postgres + caisson) in containers, rebuilding the image
up:
	CAISSON_VERSION=$(git describe --tags --always --dirty) docker compose --profile app up -d --build --wait
	docker compose --profile app ps

# Stop and remove the app container, leaving Postgres and its data running
down:
	docker compose --profile app rm --stop --force caisson

# Regenerate Go code from internal/web/views/*.templ
generate:
	go tool templ generate

# Live reload: regenerate templates, restart the server on changes, and reload
# the browser. Open http://localhost:7331 (not :8080). Stop `app serve` first.
# Static files are embedded in the binary, so changes to them restart it too.
watch:
	go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run . serve" --open-browser=false \
		--watch-pattern='(.+\.go$)|(.+\.templ$)|(.+_templ\.txt$)|(internal/web/static/.+)'
