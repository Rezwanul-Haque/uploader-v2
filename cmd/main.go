// @title          Uploader API
// @version        1.0
// @description    Production-ready Go REST API boilerplate with SQLite, Redis cache, and asynq queue.
// @host           localhost:8080
// @BasePath       /
// @securityDefinitions.apikey BearerAuth
// @in             header
// @name           Authorization
// @description    Enter: Bearer <token>

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"uploader/app/bootstrap"
	"uploader/app/infra/cache"
	"uploader/app/infra/database"
	"uploader/app/infra/logger"
	"uploader/app/infra/notification"
	"uploader/app/infra/queue"
	"uploader/app/shared/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg)

	if cfg.RunMigrations {
		if err := runMigrations(cfg.DBPath); err != nil {
			log.Error("failed to run migrations", err)
			os.Exit(1)
		}
		log.Info("migrations applied")
	}

	db, err := database.NewSQLiteDB(cfg)
	if err != nil {
		log.Error("failed to connect to database", err)
		os.Exit(1)
	}
	defer db.Close()

	redisCache, err := cache.NewRedisCache(cfg)
	if err != nil {
		log.Error("failed to connect to redis", err)
		os.Exit(1)
	}

	c := bootstrap.NewContainer(db, cfg, log, redisCache)
	e := bootstrap.NewEcho(log)
	bootstrap.RegisterRoutes(e, c)

	notifier := notification.NewMockNotifier()
	queueServer := queue.NewServer(cfg.RedisAddr, cfg.RedisPassword, cfg.QueueDB, cfg.QueueConcurrency)
	queueServer.RegisterHandlers(notifier, c.Storage, c.MediaRepo)

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Info("server starting", "addr", addr)

	go func() {
		if err := e.Start(addr); err != nil {
			log.Info("server stopped")
		}
	}()

	go func() {
		if err := queueServer.Start(); err != nil {
			log.Error("queue worker stopped", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down")
	queueServer.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Error("server shutdown error", err)
	}

	if err := c.QueueClient.Close(); err != nil {
		log.Error("queue client close error", err)
	}
}

func runMigrations(dbPath string) error {
	d, err := iofs.New(database.MigrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("create migration source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", d, "sqlite://"+dbPath)
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
