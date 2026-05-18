package httpclient

import (
	"net/http"
	"time"

	"uploader/app/shared/config"
	"uploader/app/shared/ports"
)

func New(cfg *config.Config) ports.HTTPClient {
	return &http.Client{
		Timeout: time.Duration(cfg.HTTPClientTimeout) * time.Second,
	}
}
