package dto

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	SessionID uuid.UUID
	CreatedAt time.Time
}
