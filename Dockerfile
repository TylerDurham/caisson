# syntax=docker/dockerfile:1

# ---- build ----------------------------------------------------------------
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download modules in their own layer so code changes don't redo it.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG VERSION=dev
# pgx is pure Go, so the binary is fully static (CGO_ENABLED=0). Migrations
# are embedded with go:embed, so the binary is all the runtime image needs.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X github.com/TylerDurham/caisson/cmd.version=${VERSION}" \
      -o /out/caisson .

# ---- runtime --------------------------------------------------------------
# No shell or package manager; runs as uid 65532 ("nonroot").
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/caisson /usr/local/bin/caisson

ENV CAISSON_ADDR=:8080
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=3 \
  CMD ["caisson", "healthcheck"]

ENTRYPOINT ["caisson"]
CMD ["serve"]
