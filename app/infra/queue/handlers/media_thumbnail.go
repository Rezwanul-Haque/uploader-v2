package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"

	"uploader/app/features/media"
	"uploader/app/infra/queue/tasks"
	"uploader/app/shared/ports"
)

const (
	thumbnailJPEGQuality = 85
	thumbnailWidth       = 150
	thumbnailHeight      = 150
	thumbnailPrefix      = "thumbnails/"
)

type ThumbnailHandler struct {
	storage ports.Storage
	repo    media.Repository
}

func NewThumbnailHandler(storage ports.Storage, repo media.Repository) *ThumbnailHandler {
	return &ThumbnailHandler{storage: storage, repo: repo}
}

func (h *ThumbnailHandler) Process(ctx context.Context, t *asynq.Task) (err error) {
	var p tasks.MediaProcessPayload
	if unmarshalErr := json.Unmarshal(t.Payload(), &p); unmarshalErr != nil {
		return fmt.Errorf("%w: unmarshal thumbnail payload: %s", asynq.SkipRetry, unmarshalErr)
	}

	id, parseErr := uuid.Parse(p.MediaID)
	if parseErr != nil {
		return fmt.Errorf("%w: invalid media id: %s", asynq.SkipRetry, parseErr)
	}

	defer func() {
		if err != nil {
			retried, retryOK := asynq.GetRetryCount(ctx)
			maxRetry, maxOK := asynq.GetMaxRetry(ctx)
			if retryOK && maxOK && retried >= maxRetry {
				_ = h.repo.UpdateStatus(ctx, id, media.StatusFailed)
			}
		}
	}()

	rc, err := h.storage.Download(ctx, p.Bucket, p.RawPath)
	if err != nil {
		return fmt.Errorf("download raw: %w", err)
	}
	defer rc.Close()

	img, err := imaging.Decode(rc)
	if err != nil {
		return fmt.Errorf("%w: decode image: %s", asynq.SkipRetry, err)
	}

	// thumbnailWidth x thumbnailHeight, aspect ratio preserved via Fit (no crop, no distortion)
	thumb := imaging.Fit(img, thumbnailWidth, thumbnailHeight, imaging.Lanczos)

	var buf bytes.Buffer
	if err = imaging.Encode(&buf, thumb, imaging.JPEG, imaging.JPEGQuality(thumbnailJPEGQuality)); err != nil {
		return fmt.Errorf("encode thumbnail: %w", err)
	}

	thumbnailPath := thumbnailPrefix + p.MediaID + ".jpg"
	data := buf.Bytes()

	if err = h.storage.Upload(ctx, p.Bucket, thumbnailPath, bytes.NewReader(data), int64(len(data)), "image/jpeg"); err != nil {
		return fmt.Errorf("upload thumbnail: %w", err)
	}

	if err = h.repo.UpdateThumbnailPath(ctx, id, thumbnailPath); err != nil {
		return fmt.Errorf("update thumbnail path: %w", err)
	}

	if err = h.repo.FinalizeIfComplete(ctx, id); err != nil {
		return fmt.Errorf("finalize check: %w", err)
	}

	return nil
}
