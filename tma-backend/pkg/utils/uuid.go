package utils

import "github.com/google/uuid"

func NewID() uuid.UUID {
	id, _ := uuid.NewV7()
	return id
}
