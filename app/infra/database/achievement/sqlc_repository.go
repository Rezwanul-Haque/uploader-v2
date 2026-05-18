package achievementdb

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	feat "uploader/app/features/achievement"
	"uploader/app/infra/database/generated"
)

type SQLCRepository struct {
	q *generated.Queries
}

func NewSQLCRepository(db *sql.DB) feat.Repository {
	return &SQLCRepository{q: generated.New(db)}
}

func (r *SQLCRepository) Insert(ctx context.Context, a *feat.Achievement) error {
	var logoMediaID sql.NullString
	if a.LogoMediaID != nil {
		logoMediaID = sql.NullString{String: a.LogoMediaID.String(), Valid: true}
	}
	return r.q.InsertAchievement(ctx, generated.InsertAchievementParams{
		ID:          a.ID.String(),
		ExternalID:  a.ExternalID,
		Title:       a.Title,
		Description: a.Description,
		LogoMediaID: logoMediaID,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	})
}

func (r *SQLCRepository) GetByExternalID(ctx context.Context, externalID string) (*feat.Achievement, error) {
	row, err := r.q.GetAchievementByExternalID(ctx, externalID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, feat.ErrNotFound
		}
		return nil, err
	}
	return toDomain(row), nil
}

func toDomain(a generated.Achievement) *feat.Achievement {
	result := &feat.Achievement{
		ID:          uuid.MustParse(a.ID),
		ExternalID:  a.ExternalID,
		Title:       a.Title,
		Description: a.Description,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
	if a.LogoMediaID.Valid {
		id := uuid.MustParse(a.LogoMediaID.String)
		result.LogoMediaID = &id
	}
	return result
}
