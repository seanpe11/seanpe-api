CREATE TABLE spa_pkms_quotes (
  id SERIAL PRIMARY KEY,
  quote TEXT NOT NULL,
  markdown_formatted TEXT,
  author TEXT NOT NULL,
  source TEXT NOT NULL,
  category TEXT,
  tags TEXT[],
  added TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  -- sha256 of the normalised quote body. Lets the markdown->DB sync upsert instead of
  -- duplicating every row on each run. Nullable: rows created through the API have none.
  source_hash TEXT UNIQUE
);
