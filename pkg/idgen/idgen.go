package idgen

import "github.com/google/uuid"

type Generator interface {
	New() uuid.UUID
}

type UUIDv7 struct{}

func (UUIDv7) New() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}
