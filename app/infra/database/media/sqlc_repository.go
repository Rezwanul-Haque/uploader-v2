package mediadb

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	domain "uploader/app/features/media"
	"uploader/app/infra/database/generated"
)

type SQLCRepository struct {
	q *generated.Queries
}

func NewSQLCRepository(db *sql.DB) domain.Repository {
	return &SQLCRepository{q: generated.New(db)}
}

func (r *SQLCRepository) Insert(ctx context.Context, m *domain.MediaMetadata) error {
	return r.q.InsertMediaMetadata(ctx, generated.InsertMediaMetadataParams{
		ID:               m.ID.String(),
		Title:            m.Title,
		OriginalFileName: m.OriginalFileName,
		FilePath:         m.FilePath,
		Status:           string(m.Status),
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	})
}

func (r *SQLCRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MediaMetadata, error) {
	row, err := r.q.GetMediaMetadataByID(ctx, id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomain(row), nil
}

func (r *SQLCRepository) UpdateCompressedPath(ctx context.Context, id uuid.UUID, path string) error {
	return r.q.UpdateCompressedPath(ctx, generated.UpdateCompressedPathParams{
		CompressedPath: sql.NullString{String: path, Valid: true},
		UpdatedAt:      time.Now().UTC(),
		ID:             id.String(),
	})
}

func (r *SQLCRepository) UpdateThumbnailPath(ctx context.Context, id uuid.UUID, path string) error {
	return r.q.UpdateThumbnailPath(ctx, generated.UpdateThumbnailPathParams{
		ThumbnailPath: sql.NullString{String: path, Valid: true},
		UpdatedAt:     time.Now().UTC(),
		ID:            id.String(),
	})
}

func (r *SQLCRepository) UpdateWebpPath(ctx context.Context, id uuid.UUID, path string) error {
	return r.q.UpdateWebpPath(ctx, generated.UpdateWebpPathParams{
		WebpPath:  sql.NullString{String: path, Valid: true},
		UpdatedAt: time.Now().UTC(),
		ID:        id.String(),
	})
}

func (r *SQLCRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.Status) error {
	return r.q.UpdateMediaStatus(ctx, generated.UpdateMediaStatusParams{
		Status:    string(status),
		UpdatedAt: time.Now().UTC(),
		ID:        id.String(),
	})
}

func (r *SQLCRepository) FinalizeIfComplete(ctx context.Context, id uuid.UUID) error {
	return r.q.FinalizeIfComplete(ctx, generated.FinalizeIfCompleteParams{
		UpdatedAt: time.Now().UTC(),
		ID:        id.String(),
	})
}

func (r *SQLCRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	return r.q.SoftDeleteMediaMetadata(ctx, generated.SoftDeleteMediaMetadataParams{
		DeletedAt: sql.NullTime{Time: now, Valid: true},
		UpdatedAt: now,
		ID:        id.String(),
	})
}

func toDomain(m generated.MediaMetadata) *domain.MediaMetadata {
	result := &domain.MediaMetadata{
		ID:               uuid.MustParse(m.ID),
		Title:            m.Title,
		OriginalFileName: m.OriginalFileName,
		FilePath:         m.FilePath,
		Status:           domain.Status(m.Status),
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
	if m.CompressedPath.Valid {
		result.CompressedPath = &m.CompressedPath.String
	}
	if m.ThumbnailPath.Valid {
		result.ThumbnailPath = &m.ThumbnailPath.String
	}
	if m.WebpPath.Valid {
		result.WebpPath = &m.WebpPath.String
	}
	if m.DeletedAt.Valid {
		result.DeletedAt = &m.DeletedAt.Time
	}
	return result
}
