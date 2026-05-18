package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	feat "uploader/app/features/achievement"
	"uploader/app/features/media"
	achievementdb "uploader/app/infra/database/achievement"
	"uploader/app/infra/database"
	mediadb "uploader/app/infra/database/media"
	"uploader/app/infra/queue"
	"uploader/app/infra/storage"
	"uploader/app/shared/config"
)

func main() {
	root := &cobra.Command{
		Use:   "importer",
		Short: "Bulk import tools",
	}
	root.AddCommand(achievementsCmd())
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func achievementsCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "achievements",
		Short: "Import achievements from a directory containing a CSV and image files",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runImport(cmd.Context(), dir)
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", "Directory with CSV and image files (required)")
	_ = cmd.MarkFlagRequired("dir")
	return cmd
}

func runImport(ctx context.Context, dir string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.NewSQLiteDB(cfg)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	stor, err := storage.NewMinIOStorage(cfg)
	if err != nil {
		return fmt.Errorf("init storage: %w", err)
	}

	qClient := queue.NewClient(cfg.RedisAddr, cfg.RedisPassword, cfg.QueueDB)
	defer qClient.Close()

	mediaSvc := media.NewService(mediadb.NewSQLCRepository(db), stor, qClient, cfg.MinIOBucket)
	achRepo := achievementdb.NewSQLCRepository(db)

	csvPath, err := findCSV(dir)
	if err != nil {
		return err
	}

	f, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("open csv: %w", err)
	}
	defer f.Close()

	rows, err := parseCSV(f)
	if err != nil {
		return fmt.Errorf("parse csv %s: %w", csvPath, err)
	}

	var imported, skipped int
	for _, row := range rows {
		if err := importRow(ctx, dir, row, mediaSvc, achRepo); err != nil {
			fmt.Fprintf(os.Stderr, "  skip [%s]: %v\n", row.ExternalID, err)
			skipped++
			continue
		}
		fmt.Printf("  imported [%s] %s\n", row.ExternalID, row.Title)
		imported++
	}

	fmt.Printf("\ndone — imported: %d  skipped: %d\n", imported, skipped)
	return nil
}

func importRow(ctx context.Context, dir string, row csvRow, mediaSvc media.Service, achRepo feat.Repository) error {
	// Idempotency: skip if already exists
	if _, err := achRepo.GetByExternalID(ctx, row.ExternalID); err == nil {
		return fmt.Errorf("already imported")
	} else if !errors.Is(err, feat.ErrNotFound) {
		return fmt.Errorf("check existing: %w", err)
	}

	// Find image by exact filename from CSV
	imgPath := filepath.Join(dir, row.Filename)
	if _, err := os.Stat(imgPath); err != nil {
		fmt.Fprintf(os.Stderr, "  [warn] image not found in photos folder: %s\n", row.Filename)
		return fmt.Errorf("image not found: %s", row.Filename)
	}

	img, err := os.Open(imgPath)
	if err != nil {
		return fmt.Errorf("open image: %w", err)
	}
	defer img.Close()

	info, err := img.Stat()
	if err != nil {
		return fmt.Errorf("stat image: %w", err)
	}

	uploadResp, err := mediaSvc.Upload(ctx, &media.UploadRequest{
		Title:            row.Title,
		OriginalFileName: row.Filename,
		Reader:           img,
		Size:             info.Size(),
	})
	if err != nil {
		return fmt.Errorf("upload image: %w", err)
	}

	mediaID := uploadResp.ID
	now := time.Now().UTC()
	if err := achRepo.Insert(ctx, &feat.Achievement{
		ID:          uuid.Must(uuid.NewV7()),
		ExternalID:  row.ExternalID,
		Title:       row.Title,
		Description: row.Description,
		LogoMediaID: &mediaID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		return fmt.Errorf("insert achievement: %w", err)
	}
	return nil
}

func findCSV(dir string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.csv"))
	if err != nil {
		return "", fmt.Errorf("glob csv: %w", err)
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no CSV file found in %s", dir)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple CSV files in %s — place exactly one", dir)
	}
	return matches[0], nil
}
