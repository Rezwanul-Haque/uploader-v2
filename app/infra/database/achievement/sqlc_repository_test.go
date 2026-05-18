package achievementdb_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	feat "uploader/app/features/achievement"
	achievementdb "uploader/app/infra/database/achievement"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
		CREATE TABLE media_metadata (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL DEFAULT '',
			original_file_name TEXT NOT NULL,
			file_path TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'processing',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE achievements (
			id TEXT PRIMARY KEY,
			external_id TEXT UNIQUE NOT NULL,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			logo_media_id TEXT REFERENCES media_metadata(id),
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
	`)
	require.NoError(t, err)
	return db
}

func TestSQLCRepository_Insert_and_GetByExternalID(t *testing.T) {
	db := setupTestDB(t)
	repo := achievementdb.NewSQLCRepository(db)
	ctx := context.Background()

	id, err := uuid.NewV7()
	require.NoError(t, err)

	a := &feat.Achievement{
		ID:          id,
		ExternalID:  "001",
		Title:       "First Achievement",
		Description: "Completed 100 tasks",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	require.NoError(t, repo.Insert(ctx, a))

	got, err := repo.GetByExternalID(ctx, "001")
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "First Achievement", got.Title)
	assert.Equal(t, "Completed 100 tasks", got.Description)
	assert.Nil(t, got.LogoMediaID)
}

func TestSQLCRepository_GetByExternalID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := achievementdb.NewSQLCRepository(db)

	_, err := repo.GetByExternalID(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, feat.ErrNotFound)
}

func TestSQLCRepository_Insert_WithLogoMediaID(t *testing.T) {
	db := setupTestDB(t)
	repo := achievementdb.NewSQLCRepository(db)
	ctx := context.Background()

	mediaID, err := uuid.NewV7()
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO media_metadata (id, title, original_file_name, file_path, status, created_at, updated_at)
		 VALUES (?, '', 'logo.jpg', 'raw/logo.jpg', 'processing', ?, ?)`,
		mediaID.String(), time.Now().UTC(), time.Now().UTC(),
	)
	require.NoError(t, err)

	id, err := uuid.NewV7()
	require.NoError(t, err)

	a := &feat.Achievement{
		ID:          id,
		ExternalID:  "002",
		Title:       "Second",
		Description: "desc",
		LogoMediaID: &mediaID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	require.NoError(t, repo.Insert(ctx, a))

	got, err := repo.GetByExternalID(ctx, "002")
	require.NoError(t, err)
	require.NotNil(t, got.LogoMediaID)
	assert.Equal(t, mediaID, *got.LogoMediaID)
}

func TestSQLCRepository_Insert_DuplicateExternalID(t *testing.T) {
	db := setupTestDB(t)
	repo := achievementdb.NewSQLCRepository(db)
	ctx := context.Background()

	id1, err := uuid.NewV7()
	require.NoError(t, err)
	id2, err := uuid.NewV7()
	require.NoError(t, err)
	now := time.Now().UTC()

	a1 := &feat.Achievement{ID: id1, ExternalID: "dup", Title: "A", Description: "", CreatedAt: now, UpdatedAt: now}
	a2 := &feat.Achievement{ID: id2, ExternalID: "dup", Title: "B", Description: "", CreatedAt: now, UpdatedAt: now}

	require.NoError(t, repo.Insert(ctx, a1))
	assert.Error(t, repo.Insert(ctx, a2))
}
