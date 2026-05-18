-- name: InsertMediaMetadata :exec
INSERT INTO media_metadata (id, title, original_file_name, file_path, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetMediaMetadataByID :one
SELECT * FROM media_metadata WHERE id = ? AND deleted_at IS NULL;

-- name: UpdateCompressedPath :exec
UPDATE media_metadata SET compressed_path = ?, updated_at = ? WHERE id = ?;

-- name: UpdateThumbnailPath :exec
UPDATE media_metadata SET thumbnail_path = ?, updated_at = ? WHERE id = ?;

-- name: UpdateWebpPath :exec
UPDATE media_metadata SET webp_path = ?, updated_at = ? WHERE id = ?;

-- name: UpdateMediaStatus :exec
UPDATE media_metadata
SET status = ?, updated_at = ?
WHERE id = ? AND status != 'success';

-- name: FinalizeIfComplete :exec
UPDATE media_metadata
SET status = 'success', updated_at = ?
WHERE id = ?
  AND compressed_path IS NOT NULL
  AND thumbnail_path IS NOT NULL
  AND webp_path IS NOT NULL
  AND status = 'processing';

-- name: SoftDeleteMediaMetadata :exec
UPDATE media_metadata SET deleted_at = ?, updated_at = ? WHERE id = ?;
