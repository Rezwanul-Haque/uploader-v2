package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"

	"uploader/app/features/media"
	"uploader/app/infra/queue/tasks"
	"uploader/app/shared/ports"
)

const (
	webpQuality = 80
	webpPrefix  = "webp/"
)

type WebpHandler struct {
	storage ports.Storage
	repo    media.Repository
}

func NewWebpHandler(storage ports.Storage, repo media.Repository) *WebpHandler {
	return &WebpHandler{storage: storage, repo: repo}
}

func (h *WebpHandler) Process(ctx context.Context, t *asynq.Task) (err error) {
	var p tasks.MediaProcessPayload
	if unmarshalErr := json.Unmarshal(t.Payload(), &p); unmarshalErr != nil {
		return fmt.Errorf("%w: unmarshal webp payload: %s", asynq.SkipRetry, unmarshalErr)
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

	var buf bytes.Buffer
	if err = webp.Encode(&buf, img, &webp.Options{Lossless: false, Quality: webpQuality}); err != nil {
		return fmt.Errorf("encode webp: %w", err)
	}

	webpPath := webpPrefix + p.MediaID + ".webp"
	data := buf.Bytes()

	if err = h.storage.Upload(ctx, p.Bucket, webpPath, bytes.NewReader(data), int64(len(data)), "image/webp"); err != nil {
		return fmt.Errorf("upload webp: %w", err)
	}

	if err = h.repo.UpdateWebpPath(ctx, id, webpPath); err != nil {
		return fmt.Errorf("update webp path: %w", err)
	}

	if err = h.repo.FinalizeIfComplete(ctx, id); err != nil {
		return fmt.Errorf("finalize check: %w", err)
	}

	return nil
}
