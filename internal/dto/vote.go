package dto

import "github.com/google/uuid"

type Vote struct {
	SessionID uuid.UUID
	ProductID uuid.UUID
	IsLike    bool
}

type UpsertVoteInput struct {
	SessionID uuid.UUID
	ProductID uuid.UUID
	IsLike    bool
}
