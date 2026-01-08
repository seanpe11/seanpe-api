-- name: GetQuote :one
-- Get a single quote by ID
-- Will also have a route that handles a random quote, but same query under the hood.
SELECT * FROM spa_pkms_quotes
WHERE id = $1;

-- name: GetRandomQuote :one
-- Get a random quote
SELECT * FROM spa_pkms_quotes
ORDER BY random()
LIMIT 1;

-- name: ListQuotes :many
-- Get all quotes, ordered by newest first
-- Optional filtering
SELECT * FROM spa_pkms_quotes
ORDER BY added DESC;

-- name: CreateQuote :one
-- Create a new quote and return it
INSERT INTO spa_pkms_quotes (quote, markdown_formatted, author, source, category, tags)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateQuote :one
-- Update an existing quote and return it
UPDATE spa_pkms_quotes
SET quote = $2, markdown_formatted = $3, author = $4, source = $5, category = $6, tags = $7
WHERE id = $1
RETURNING *;

-- name: DeleteQuote :exec
-- Delete a quote by ID
DELETE FROM spa_pkms_quotes
WHERE id = $1;

-- name: GetQuoteCount :one
-- Get total count of quotes (used for random selection)
SELECT COUNT(*) FROM spa_pkms_quotes;

-- name: GetQuoteByOffset :one
-- Get a single quote by row offset (used for random selection)
SELECT * FROM spa_pkms_quotes
LIMIT 1 OFFSET $1;
