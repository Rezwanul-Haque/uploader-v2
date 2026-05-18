CREATE TABLE IF NOT EXISTS media_metadata (
    id                 TEXT PRIMARY KEY,
    title              TEXT NOT NULL DEFAULT '',
    original_file_name TEXT NOT NULL,
    file_path          TEXT NOT NULL,
    compressed_path    TEXT,
    thumbnail_path     TEXT,
    webp_path          TEXT,
    status             TEXT NOT NULL DEFAULT 'processing',
    created_at         DATETIME NOT NULL,
    updated_at         DATETIME NOT NULL,
    deleted_at         DATETIME
);
