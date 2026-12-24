package security

import "github.com/google/uuid"

// UUIDGenerator implements usecase.IDGenerator.
type UUIDGenerator struct{}

func (UUIDGenerator) NewID() string { return uuid.NewString() }
