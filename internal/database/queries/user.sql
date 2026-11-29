-- name: GetUser :one
select id, name, email_address, can_login from app_user
WHERE id = $1;

-- name: ListUsers :many
select id, name, email_address, can_login from app_user
ORDER BY id;

-- name: InsertUser :one
INSERT INTO app_user (name, email_address, can_login, password_hash) VALUES
($1, $2, $3, $4)
RETURNING id, name, email_address, can_login;

-- name: DeleteUser :one
DELETE FROM app_user 
WHERE id = $1 and id > 1
RETURNING id, name, email_address, can_login;

