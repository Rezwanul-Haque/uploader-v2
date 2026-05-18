package queue

import (
	"github.com/hibiken/asynq"

	"uploader/app/features/media"
	"uploader/app/infra/queue/handlers"
	"uploader/app/infra/queue/tasks"
	"uploader/app/shared/ports"
)

type Server struct {
	srv *asynq.Server
	mux *asynq.ServeMux
}

func NewServer(redisAddr, redisPassword string, queueDB, concurrency int) *Server {
	opt := asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       queueDB,
	}
	srv := asynq.NewServer(opt, asynq.Config{
		Concurrency: concurrency,
	})
	return &Server{
		srv: srv,
		mux: asynq.NewServeMux(),
	}
}

func (s *Server) RegisterHandlers(notifier ports.Notifier, stor ports.Storage, mediaRepo media.Repository) {
	s.mux.HandleFunc(tasks.TypeMediaCompress, handlers.NewCompressHandler(stor, mediaRepo).Process)
	s.mux.HandleFunc(tasks.TypeMediaThumbnail, handlers.NewThumbnailHandler(stor, mediaRepo).Process)
	s.mux.HandleFunc(tasks.TypeMediaWebp, handlers.NewWebpHandler(stor, mediaRepo).Process)
}

func (s *Server) Start() error {
	return s.srv.Run(s.mux)
}

func (s *Server) Stop() {
	s.srv.Shutdown()
}
