CREATE TABLE spa_pkms_quotes (
  id SERIAL PRIMARY KEY,
  quote TEXT NOT NULL,
  markdown_formatted TEXT,
  author TEXT NOT NULL,
  source TEXT NOT NULL,
  category TEXT,
  tags TEXT[],
  added TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
