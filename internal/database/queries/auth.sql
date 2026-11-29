-- name: GetLoginUserByEmail :one
SELECT id, name, email_address, password_hash, can_login, is_admin
FROM app_user
WHERE lower(email_address) = lower(@email);

-- name: CountLoginUsers :one
-- Users who can sign in. Zero means the first-run setup page is shown.
SELECT count(*) FROM app_user
WHERE can_login;

-- name: CreateSession :exec
INSERT INTO session (token_hash, user_id, expires_on, user_agent)
VALUES (@token_hash, @user_id, @expires_on, @user_agent);

-- name: GetSessionUser :one
-- The signed-in user for a session, if the session is unexpired and the
-- user is still allowed to sign in.
SELECT u.id, u.name, u.email_address, u.is_admin, s.last_seen_on
FROM session s
JOIN app_user u ON u.id = s.user_id
WHERE s.token_hash = @token_hash
  AND s.expires_on > now()
  AND u.can_login;

-- name: TouchSession :exec
UPDATE session
SET last_seen_on = now(), expires_on = @expires_on
WHERE token_hash = @token_hash;

-- name: DeleteSession :exec
DELETE FROM session
WHERE token_hash = @token_hash;

-- name: DeleteUserSessions :exec
DELETE FROM session
WHERE user_id = @user_id;

-- name: DeleteExpiredSessions :execrows
DELETE FROM session
WHERE expires_on <= now();

-- name: SetLastLogin :exec
UPDATE app_user
SET last_login_on = now()
WHERE id = @id;
