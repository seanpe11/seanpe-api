-- name: InsertPackRevision :one
-- Store a new revision. Only pack_raw is written; the table derives everything else.
-- Returns no row (sql.ErrNoRows) when this (pack_id, generator_version) already exists.
INSERT INTO spa_poker_packs (pack_raw)
VALUES ($1)
ON CONFLICT (pack_id, generator_version) DO NOTHING
RETURNING pack_id, generator_version, sha256;

-- name: GetPackRevisionHash :one
-- The stored hash of one revision, to tell an idempotent re-publish from a conflict.
SELECT sha256 FROM spa_poker_packs
WHERE pack_id = $1 AND generator_version = $2;

-- name: ListLatestPacks :many
-- The latest revision of each pack (highest generator version by semver), without the bytes.
SELECT DISTINCT ON (pack_id)
  pack_id, module, title, schema_version, generator_version, sha256, drill_count, created_at
FROM spa_poker_packs
ORDER BY pack_id, gen_major DESC, gen_minor DESC, gen_patch DESC;

-- name: GetLatestPack :one
-- The latest revision of one pack, as the exact stored bytes.
SELECT sha256, pack_raw FROM spa_poker_packs
WHERE pack_id = $1
ORDER BY gen_major DESC, gen_minor DESC, gen_patch DESC
LIMIT 1;

-- name: GetPackByHash :one
-- One exact revision, as the exact stored bytes.
SELECT pack_raw FROM spa_poker_packs
WHERE sha256 = $1;
