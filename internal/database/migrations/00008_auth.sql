-- +goose Up
ALTER TABLE app_user
    ADD COLUMN is_admin      BOOLEAN     NOT NULL DEFAULT false,
    ADD COLUMN created_on    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ADD COLUMN last_login_on TIMESTAMPTZ;

-- Email addresses are unique regardless of case.
ALTER TABLE app_user DROP CONSTRAINT app_user_email_address_key;
CREATE UNIQUE INDEX app_user_email_lower_idx ON app_user (lower(email_address));

-- Web sessions. The cookie holds a random token; only its SHA-256 hash is
-- stored, so reading this table doesn't let anyone take over a session.
CREATE TABLE session (
    token_hash   BYTEA       NOT NULL PRIMARY KEY,
    user_id      SMALLINT    NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    created_on   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_seen_on TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_on   TIMESTAMPTZ NOT NULL,
    user_agent   TEXT
);
CREATE INDEX session_user_id_idx ON session (user_id);
CREATE INDEX session_expires_on_idx ON session (expires_on);

-- +goose Down
DROP TABLE session;

DROP INDEX app_user_email_lower_idx;
ALTER TABLE app_user ADD CONSTRAINT app_user_email_address_key UNIQUE (email_address);

ALTER TABLE app_user
    DROP COLUMN last_login_on,
    DROP COLUMN created_on,
    DROP COLUMN is_admin;
