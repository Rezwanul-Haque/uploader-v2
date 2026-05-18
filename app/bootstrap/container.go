package bootstrap

import (
	"database/sql"

	"uploader/app/features/health"
	"uploader/app/features/media"
	mediadb "uploader/app/infra/database/media"
	"uploader/app/infra/httpclient"
	"uploader/app/infra/queue"
	"uploader/app/infra/storage"
	"uploader/app/shared/config"
	"uploader/app/shared/ports"
)

type Container struct {
	Cache         ports.Cache
	HTTPClient    ports.HTTPClient
	QueueClient   ports.QueueClient
	Storage       ports.Storage
	HealthHandler *health.Handler
	MediaHandler  *media.Handler
	MediaRepo     media.Repository
}

func NewContainer(db *sql.DB, cfg *config.Config, log ports.Logger, redisCache ports.Cache) *Container {
	queueClient := queue.NewClient(cfg.RedisAddr, cfg.RedisPassword, cfg.QueueDB)

	minioStorage, err := storage.NewMinIOStorage(cfg)
	if err != nil {
		panic("failed to connect to MinIO: " + err.Error())
	}

	mediaRepo := mediadb.NewSQLCRepository(db)
	mediaSvc := media.NewService(mediaRepo, minioStorage, queueClient, cfg.MinIOBucket)

	return &Container{
		Cache:         redisCache,
		HTTPClient:    httpclient.New(cfg),
		QueueClient:   queueClient,
		Storage:       minioStorage,
		HealthHandler: health.NewHandler(db, redisCache),
		MediaHandler:  media.NewHandler(mediaSvc),
		MediaRepo:     mediaRepo,
	}
}
