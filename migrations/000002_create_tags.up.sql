CREATE TABLE IF NOT EXISTS tags (
    id   bigserial PRIMARY KEY,
    name text NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_name ON tags (name);
