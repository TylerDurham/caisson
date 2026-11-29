-- name: GetCartridge :one
SELECT * FROM cartridge
WHERE id = $1;

-- name: GetCartridgeByName :one
SELECT * FROM cartridge
WHERE name = $1;

-- name: ListCartridges :many
SELECT * FROM cartridge
ORDER BY category, name;

-- name: ListCompatibleCartridges :many
-- Cartridges that can be safely fired from a chamber made for the given cartridge.
SELECT round.*
FROM cartridge_compat cc
JOIN cartridge round ON round.id = cc.compatible_with_id
WHERE cc.chambered_in_id = $1
ORDER BY round.name;
