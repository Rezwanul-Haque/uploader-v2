package achievement

import (
	"time"

	"github.com/google/uuid"
)

type Achievement struct {
	ID          uuid.UUID
	ExternalID  string
	Title       string
	Description string
	LogoMediaID *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
