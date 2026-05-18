package media

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Insert(ctx context.Context, m *MediaMetadata) error
	GetByID(ctx context.Context, id uuid.UUID) (*MediaMetadata, error)
	UpdateCompressedPath(ctx context.Context, id uuid.UUID, path string) error
	UpdateThumbnailPath(ctx context.Context, id uuid.UUID, path string) error
	UpdateWebpPath(ctx context.Context, id uuid.UUID, path string) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status Status) error
	FinalizeIfComplete(ctx context.Context, id uuid.UUID) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}
