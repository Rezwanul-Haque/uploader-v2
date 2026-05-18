package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"

	"uploader/app/infra/queue/tasks"
	"uploader/app/shared/ports"
)

const maxRetry = 3

type Client struct {
	client *asynq.Client
}

func NewClient(redisAddr, redisPassword string, queueDB int) ports.QueueClient {
	opt := asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       queueDB,
	}
	return &Client{client: asynq.NewClient(opt)}
}

func (c *Client) EnqueueMediaCompress(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error {
	p := tasks.MediaProcessPayload{MediaID: mediaID, RawPath: rawPath, Bucket: bucket, MimeType: mimeType}
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal media compress payload: %w", err)
	}
	_, err = c.client.EnqueueContext(ctx, asynq.NewTask(tasks.TypeMediaCompress, data), asynq.MaxRetry(maxRetry))
	return err
}

func (c *Client) EnqueueMediaThumbnail(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error {
	p := tasks.MediaProcessPayload{MediaID: mediaID, RawPath: rawPath, Bucket: bucket, MimeType: mimeType}
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal media thumbnail payload: %w", err)
	}
	_, err = c.client.EnqueueContext(ctx, asynq.NewTask(tasks.TypeMediaThumbnail, data), asynq.MaxRetry(maxRetry))
	return err
}

func (c *Client) EnqueueMediaWebp(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error {
	p := tasks.MediaProcessPayload{MediaID: mediaID, RawPath: rawPath, Bucket: bucket, MimeType: mimeType}
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal media webp payload: %w", err)
	}
	_, err = c.client.EnqueueContext(ctx, asynq.NewTask(tasks.TypeMediaWebp, data), asynq.MaxRetry(maxRetry))
	return err
}

func (c *Client) Close() error {
	return c.client.Close()
}
