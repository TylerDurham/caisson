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
docker:
	CAISSON_VERSION=$(git describe --tags --always --dirty) docker compose --profile app up -d --build --wait
	docker compose --profile app ps
