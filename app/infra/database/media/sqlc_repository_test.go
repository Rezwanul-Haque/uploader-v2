package mediadb_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"uploader/app/features/media"
	mediadb "uploader/app/infra/database/media"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:?_journal=WAL")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE media_metadata (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL DEFAULT '',
		original_file_name TEXT NOT NULL,
		file_path TEXT NOT NULL,
		compressed_path TEXT,
		thumbnail_path TEXT,
		webp_path TEXT,
		status TEXT NOT NULL DEFAULT 'processing',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		deleted_at DATETIME
	)`)
	require.NoError(t, err)
	return db
}

func seedMedia(t *testing.T, repo media.Repository) *media.MediaMetadata {
	t.Helper()
	id, err := uuid.NewV7()
	require.NoError(t, err)
	now := time.Now().UTC().Truncate(time.Second)
	m := &media.MediaMetadata{
		ID:               id,
		Title:            "Test Image",
		OriginalFileName: "photo.jpg",
		FilePath:         "raw/" + id.String() + ".jpg",
		Status:           media.StatusProcessing,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	require.NoError(t, repo.Insert(context.Background(), m))
	return m
}

func TestSQLCRepository_Insert_GetByID(t *testing.T) {
	repo := mediadb.NewSQLCRepository(newTestDB(t))
	m := seedMedia(t, repo)

	got, err := repo.GetByID(context.Background(), m.ID)
	require.NoError(t, err)
	assert.Equal(t, m.ID, got.ID)
	assert.Equal(t, "Test Image", got.Title)
	assert.Equal(t, media.StatusProcessing, got.Status)
	assert.Nil(t, got.CompressedPath)
}

func TestSQLCRepository_UpdateCompressedPath(t *testing.T) {
	repo := mediadb.NewSQLCRepository(newTestDB(t))
	m := seedMedia(t, repo)

	require.NoError(t, repo.UpdateCompressedPath(context.Background(), m.ID, "compressed/"+m.ID.String()+".jpg"))

	got, err := repo.GetByID(context.Background(), m.ID)
	require.NoError(t, err)
	require.NotNil(t, got.CompressedPath)
	assert.Equal(t, "compressed/"+m.ID.String()+".jpg", *got.CompressedPath)
}

func TestSQLCRepository_FinalizeIfComplete_AllPathsSet(t *testing.T) {
	repo := mediadb.NewSQLCRepository(newTestDB(t))
	m := seedMedia(t, repo)
	ctx := context.Background()

	require.NoError(t, repo.UpdateCompressedPath(ctx, m.ID, "compressed/x.jpg"))
	require.NoError(t, repo.UpdateThumbnailPath(ctx, m.ID, "thumbnails/x.jpg"))
	require.NoError(t, repo.UpdateWebpPath(ctx, m.ID, "webp/x.webp"))
	require.NoError(t, repo.FinalizeIfComplete(ctx, m.ID))

	got, err := repo.GetByID(ctx, m.ID)
	require.NoError(t, err)
	assert.Equal(t, media.StatusSuccess, got.Status)
}

func TestSQLCRepository_FinalizeIfComplete_PartialPaths(t *testing.T) {
	repo := mediadb.NewSQLCRepository(newTestDB(t))
	m := seedMedia(t, repo)
	ctx := context.Background()

	require.NoError(t, repo.UpdateCompressedPath(ctx, m.ID, "compressed/x.jpg"))
	// thumbnail and webp not set yet
	require.NoError(t, repo.FinalizeIfComplete(ctx, m.ID))

	got, err := repo.GetByID(ctx, m.ID)
	require.NoError(t, err)
	assert.Equal(t, media.StatusProcessing, got.Status) // must still be processing
}

func TestSQLCRepository_SoftDelete(t *testing.T) {
	repo := mediadb.NewSQLCRepository(newTestDB(t))
	m := seedMedia(t, repo)

	require.NoError(t, repo.SoftDelete(context.Background(), m.ID))

	_, err := repo.GetByID(context.Background(), m.ID)
	assert.ErrorIs(t, err, media.ErrNotFound)
}
