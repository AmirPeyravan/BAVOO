package id

import "github.com/google/uuid"

// NewV7 generates a time-ordered UUIDv7 identifier.
func NewV7() uuid.UUID {
	u, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}
	return u
}
