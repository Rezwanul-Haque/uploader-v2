package achievement

import "context"

type Repository interface {
	Insert(ctx context.Context, a *Achievement) error
	GetByExternalID(ctx context.Context, externalID string) (*Achievement, error)
}
