-- name: ListFoods :many
SELECT * FROM foods ORDER BY name;

-- name: GetFood :one
SELECT * FROM foods WHERE id = ?;

-- name: SearchFoods :many
SELECT * FROM foods WHERE name LIKE '%' || CAST(sqlc.arg(query) AS TEXT) || '%';

-- name: InsertFood :one
INSERT INTO foods (name, calories, protein, carbs, fat)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateFood :exec
UPDATE foods SET name = ?, calories = ?, protein = ?, carbs = ?, fat = ?
WHERE id = ?;

-- name: DeleteFood :exec
DELETE FROM foods WHERE id = ?;
