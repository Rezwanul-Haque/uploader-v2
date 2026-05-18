package config_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"uploader/app/shared/config"
)

func TestLoad_MinIODefaults(t *testing.T) {
	os.Unsetenv("MINIO_ENDPOINT")
	os.Unsetenv("MINIO_ACCESS_KEY")
	os.Unsetenv("MINIO_SECRET_KEY")
	os.Unsetenv("MINIO_BUCKET")
	os.Unsetenv("MINIO_USE_SSL")

	cfg, err := config.Load()
	require.NoError(t, err)

	assert.Equal(t, "localhost:9000", cfg.MinIOEndpoint)
	assert.Equal(t, "minioadmin", cfg.MinIOAccessKey)
	assert.Equal(t, "minioadmin", cfg.MinIOSecretKey)
	assert.Equal(t, "media", cfg.MinIOBucket)
	assert.False(t, cfg.MinIOUseSSL)
}
