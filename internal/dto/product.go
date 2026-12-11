package dto

import "github.com/google/uuid"

type Product struct {
	ID          uuid.UUID
	Name        string
	Description string
	TotalVotes  int64
	Likes       int64
}

type ProductScore struct {
	Product
	AverageScore float64
}
