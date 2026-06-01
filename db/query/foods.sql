-- name: ListFoods :many
SELECT * FROM foods WHERE deleted_at IS NULL ORDER BY name;

-- name: GetFood :one
SELECT * FROM foods WHERE id = ?;

-- name: InsertFood :exec
INSERT INTO foods (name, calories, protein, carbs, fat) VALUES (?, ?, ?, ?, ?);

-- name: UpdateFood :exec
UPDATE foods SET name = ?, calories = ?, protein = ?, carbs = ?, fat = ?
WHERE id = ?;

-- name: DeleteFood :exec
UPDATE foods SET deleted_at = DATETIME('now','localtime') WHERE id = ?;
