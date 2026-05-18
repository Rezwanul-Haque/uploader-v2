CREATE TABLE IF NOT EXISTS achievements (
    id              TEXT PRIMARY KEY,
    external_id     TEXT UNIQUE NOT NULL,
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    logo_media_id   TEXT REFERENCES media_metadata(id),
    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL
);
