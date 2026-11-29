-- name: GetUser :one
SELECT id, name, email_address, can_login, is_admin FROM app_user
WHERE id = $1;

-- name: ListUsers :many
SELECT id, name, email_address, can_login, is_admin FROM app_user
ORDER BY id;

-- name: InsertUser :one
INSERT INTO app_user (name, email_address, can_login, is_admin, password_hash) VALUES
($1, $2, $3, $4, $5)
RETURNING id, name, email_address, can_login, is_admin;

-- name: DeleteUser :one
DELETE FROM app_user
WHERE id = $1 and id > 1
RETURNING id, name, email_address, can_login, is_admin;
