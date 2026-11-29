-- +goose Up
INSERT INTO app_user (name, email_address, password_hash) VALUES
('system', 'foo@bar.com', 'not applicable')
ON CONFLICT DO NOTHING;


-- +goose Down
DELETE FROM app_user WHERE name = 'system';
