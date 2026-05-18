-- name: InsertAchievement :exec
INSERT INTO achievements (id, external_id, title, description, logo_media_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetAchievementByExternalID :one
SELECT * FROM achievements WHERE external_id = ?;
