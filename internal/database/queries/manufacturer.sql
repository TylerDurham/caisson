-- name: GetManufacturer :one
SELECT * FROM manufacturer
WHERE id = $1;

-- name: GetManufacturerBySlug :one
SELECT * FROM manufacturer
WHERE slug = $1;

-- name: ListManufacturers :many
SELECT * FROM manufacturer
ORDER BY name;

-- name: ListManufacturersByCategory :many
SELECT * FROM manufacturer
WHERE @category::manufacturer_category = ANY(category)
ORDER BY name;
