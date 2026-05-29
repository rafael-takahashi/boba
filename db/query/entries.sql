-- name: ListEntries :many
SELECT * FROM entries as e JOIN foods as f ON e.food_id = f.id
WHERE e.created_at >= ? AND e.created_at < ? 
ORDER BY e.created_at;

-- name: GetEntry :one
SELECT * FROM entries as e JOIN foods as f ON e.food_id = f.id WHERE e.id = ?;

-- name: InsertEntry :exec
INSERT INTO entries (food_id, grams) VALUES (?, ?);

-- name: UpdateEntry :exec
UPDATE entries SET grams = ? WHERE id = ?;

-- name: DeleteEntry :exec
DELETE FROM entries WHERE id = ?;
