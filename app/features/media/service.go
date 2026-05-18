package media

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"

	"uploader/app/shared/ports"
)

const (
	maxFileSize   = 20 * 1024 * 1024 // 20MB
	presignExpiry = time.Hour
)

type Service interface {
	Upload(ctx context.Context, req *UploadRequest) (*UploadResponse, error)
	GetURL(ctx context.Context, id uuid.UUID, variant string) (*GetURLResponse, error)
}

type service struct {
	repo    Repository
	storage ports.Storage
	queue   ports.QueueClient
	bucket  string
}

func NewService(repo Repository, storage ports.Storage, queue ports.QueueClient, bucket string) Service {
	return &service{repo: repo, storage: storage, queue: queue, bucket: bucket}
}

func (s *service) Upload(ctx context.Context, req *UploadRequest) (*UploadResponse, error) {
	// Validate size first (cheap check before reading)
	if req.Size > maxFileSize {
		return nil, ErrFileTooLarge
	}

	// Read first 512 bytes to detect MIME type
	peek := make([]byte, 512)
	n, err := req.Reader.Read(peek)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("read file header: %w", err)
	}
	mtype := mimetype.Detect(peek[:n])
	if mtype.String() != "image/jpeg" && mtype.String() != "image/png" {
		return nil, ErrUnsupportedFormat
	}

	// Rebuild full reader (re-prepend peeked bytes)
	fullReader := io.MultiReader(bytes.NewReader(peek[:n]), req.Reader)

	// Determine extension from MIME
	ext := ".jpg"
	if mtype.String() == "image/png" {
		ext = ".png"
	}

	// Generate UUIDv7
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	rawPath := filepath.Join("raw", id.String()+ext)

	// Upload raw to MinIO
	if err := s.storage.Upload(ctx, s.bucket, rawPath, fullReader, req.Size, mtype.String()); err != nil {
		return nil, fmt.Errorf("upload to storage: %w", err)
	}

	// Insert DB record
	now := time.Now().UTC()
	m := &MediaMetadata{
		ID:               id,
		Title:            req.Title,
		OriginalFileName: req.OriginalFileName,
		FilePath:         rawPath,
		Status:           StatusProcessing,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.repo.Insert(ctx, m); err != nil {
		return nil, fmt.Errorf("insert record: %w", err)
	}

	// Enqueue 3 parallel processing tasks
	if err := s.queue.EnqueueMediaCompress(ctx, id.String(), rawPath, s.bucket, mtype.String()); err != nil {
		return nil, fmt.Errorf("enqueue compress: %w", err)
	}
	if err := s.queue.EnqueueMediaThumbnail(ctx, id.String(), rawPath, s.bucket, mtype.String()); err != nil {
		return nil, fmt.Errorf("enqueue thumbnail: %w", err)
	}
	if err := s.queue.EnqueueMediaWebp(ctx, id.String(), rawPath, s.bucket, mtype.String()); err != nil {
		return nil, fmt.Errorf("enqueue webp: %w", err)
	}

	return &UploadResponse{ID: id, Status: StatusProcessing}, nil
}

func (s *service) GetURL(ctx context.Context, id uuid.UUID, variant string) (*GetURLResponse, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var objectPath string
	switch variant {
	case "", "raw":
		variant = "raw"
		objectPath = m.FilePath
	case "compressed":
		if m.CompressedPath == nil {
			return nil, ErrVariantNotReady
		}
		objectPath = *m.CompressedPath
	case "thumbnail":
		if m.ThumbnailPath == nil {
			return nil, ErrVariantNotReady
		}
		objectPath = *m.ThumbnailPath
	case "webp":
		if m.WebpPath == nil {
			return nil, ErrVariantNotReady
		}
		objectPath = *m.WebpPath
	default:
		return nil, ErrInvalidVariant
	}

	url, err := s.storage.PresignedGetURL(ctx, s.bucket, objectPath, presignExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate presigned url: %w", err)
	}

	return &GetURLResponse{ID: id, Variant: variant, URL: url, Status: m.Status}, nil
}
