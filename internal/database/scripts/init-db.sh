#!/usr/bin/env bash
# Postgres setup, not a goose migration: creates the app role and schema, which needs
# superuser rights. Runs once, on first start with an empty data volume (docker-entrypoint-initdb.d).
# Reads credentials from the container environment so no secrets live on disk.
set -euo pipefail

APP_DB="${DB_NAME:-$POSTGRES_DB}"
APP_USER="${DB_USER:-$POSTGRES_USER}"
APP_PASSWORD="${DB_PASSWORD:-$POSTGRES_PASSWORD}"

psql -v ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname "$APP_DB" \
  -v app_db="$APP_DB" \
  -v app_user="$APP_USER" \
  -v app_password="$APP_PASSWORD" <<-'EOSQL'
	SELECT format('CREATE ROLE %I WITH LOGIN PASSWORD %L', :'app_user', :'app_password')
	WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'app_user')
	\gexec

	CREATE SCHEMA IF NOT EXISTS :"app_db";
	ALTER SCHEMA :"app_db" OWNER TO :"app_user";
	ALTER ROLE :"app_user" SET search_path TO :"app_db";
	ALTER DATABASE :"app_db" SET search_path TO :"app_db";
EOSQL
