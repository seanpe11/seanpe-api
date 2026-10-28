-- Poker drill packs, published by poker-drills and read by poker-trainer.
-- The pack format and the publish rules belong to poker-drills (docs/api-contract.md there).
--
-- One row is one revision: a (packId, generator version) pair. The only column you write is
-- pack_raw, the exact canonical bytes. Everything else is derived from those bytes, here in the
-- database, so a pack uploaded straight into Supabase (Studio, psql) obeys the same rules as one
-- PUT through the API:
--   pack            a BEFORE INSERT trigger parses pack_raw into JSONB (anything sent is replaced)
--   sha256          generated from pack_raw, so it always matches the bytes served back
--   metadata cols   generated from pack, so they can't disagree with the pack itself
-- Revisions are immutable: UPDATE is refused. Delete a row and insert it again to fix a mistake.
CREATE TABLE spa_poker_packs (
  id                BIGSERIAL PRIMARY KEY,
  pack_raw          BYTEA NOT NULL CHECK (octet_length(pack_raw) <= 2097152), -- 2 MiB, per the contract
  pack              JSONB NOT NULL,
  sha256            TEXT NOT NULL UNIQUE GENERATED ALWAYS AS (encode(sha256(pack_raw), 'hex')) STORED,

  pack_id           TEXT NOT NULL GENERATED ALWAYS AS (pack->>'packId') STORED,
  module            TEXT NOT NULL GENERATED ALWAYS AS (pack->>'module') STORED,
  title             TEXT NOT NULL GENERATED ALWAYS AS (pack->>'title') STORED,
  schema_version    INTEGER NOT NULL GENERATED ALWAYS AS ((pack->>'schemaVersion')::int) STORED,
  generator_version TEXT NOT NULL GENERATED ALWAYS AS (pack->'generator'->>'version') STORED,
  ruleset_id        TEXT NOT NULL GENERATED ALWAYS AS (pack->'generator'->>'rulesetId') STORED,
  ruleset_hash      TEXT NOT NULL GENERATED ALWAYS AS (pack->'generator'->>'rulesetHash') STORED,
  seed              TEXT NOT NULL GENERATED ALWAYS AS (pack->'generator'->>'seed') STORED, -- decimal string
  drill_count       INTEGER NOT NULL GENERATED ALWAYS AS (jsonb_array_length(pack->'drills')) STORED,

  -- "Latest revision" means the highest generator version by semver. The schema pins the version
  -- to X.Y.Z, so sorting on these three integers is a correct semver sort.
  gen_major         INTEGER NOT NULL GENERATED ALWAYS AS (split_part(pack->'generator'->>'version', '.', 1)::int) STORED,
  gen_minor         INTEGER NOT NULL GENERATED ALWAYS AS (split_part(pack->'generator'->>'version', '.', 2)::int) STORED,
  gen_patch         INTEGER NOT NULL GENERATED ALWAYS AS (split_part(pack->'generator'->>'version', '.', 3)::int) STORED,

  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  UNIQUE (pack_id, generator_version),
  -- Named, so a failed direct upload says which rule it broke
  CONSTRAINT spa_poker_packs_schema_version_supported CHECK (schema_version = 1),
  CONSTRAINT spa_poker_packs_pack_id_format CHECK (pack_id ~ '^[a-z0-9]+(-[a-z0-9]+)*\.s(0|[1-9][0-9]*)$' AND length(pack_id) <= 100),
  CONSTRAINT spa_poker_packs_pack_id_is_ruleset_and_seed CHECK (pack_id = ruleset_id || '.s' || seed),
  CONSTRAINT spa_poker_packs_generator_version_semver CHECK (generator_version ~ '^[0-9]+\.[0-9]+\.[0-9]+$'),
  CONSTRAINT spa_poker_packs_ruleset_hash_format CHECK (ruleset_hash ~ '^[0-9a-f]{64}$'),
  CONSTRAINT spa_poker_packs_drill_count_range CHECK (drill_count BETWEEN 1 AND 2000)
);

CREATE FUNCTION spa_poker_packs_parse_raw() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  -- Generated columns are computed after BEFORE triggers, so they see this value.
  NEW.pack := convert_from(NEW.pack_raw, 'UTF8')::jsonb;
  RETURN NEW;
END;
$$;

CREATE FUNCTION spa_poker_packs_refuse_update() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'spa_poker_packs revisions are immutable; delete the row and insert it again';
END;
$$;

CREATE TRIGGER spa_poker_packs_parse_raw
  BEFORE INSERT ON spa_poker_packs
  FOR EACH ROW EXECUTE FUNCTION spa_poker_packs_parse_raw();

CREATE TRIGGER spa_poker_packs_refuse_update
  BEFORE UPDATE ON spa_poker_packs
  FOR EACH ROW EXECUTE FUNCTION spa_poker_packs_refuse_update();

-- Same gates as the other spa_ tables on Supabase (see seanpe-homelab infrastructure/base/supabase):
-- RLS on with no policies, owned by seanpe_api (the owner bypasses RLS), nothing for anon or
-- authenticated. Packs are public through the API, not through PostgREST.
-- The role checks keep this file working on a plain local Postgres too.
ALTER TABLE spa_poker_packs ENABLE ROW LEVEL SECURITY;

DO $$
BEGIN
  IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'seanpe_api') THEN
    ALTER TABLE spa_poker_packs OWNER TO seanpe_api;
    ALTER FUNCTION spa_poker_packs_parse_raw() OWNER TO seanpe_api;
    ALTER FUNCTION spa_poker_packs_refuse_update() OWNER TO seanpe_api;
  END IF;
  IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'anon') THEN
    REVOKE ALL ON spa_poker_packs FROM anon, authenticated;
  END IF;
END
$$;
