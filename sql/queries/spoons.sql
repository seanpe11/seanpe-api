-- name: ListSpoonEntries :many
SELECT * FROM spa_spoons_entries
ORDER BY recorded_at DESC;

-- name: GetSpoonEntry :one
SELECT * FROM spa_spoons_entries
WHERE id = $1;

-- name: CreateSpoonEntry :one
INSERT INTO spa_spoons_entries (spoon_value, task, recorded_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateSpoonEntry :one
UPDATE spa_spoons_entries
SET spoon_value = $2, task = $3, recorded_at = $4
WHERE id = $1
RETURNING *;

-- name: DeleteSpoonEntry :exec
DELETE FROM spa_spoons_entries
WHERE id = $1;
