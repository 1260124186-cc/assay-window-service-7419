package domain

import (
	"errors"
	"fmt"
)

var (
	ErrProfileNotFound = errors.New("reference profile not found")
	ErrReadingExists   = errors.New("reading already exists")
	ErrInvalidReading  = errors.New("invalid reading")
	ErrWindowInvalid   = errors.New("invalid time window")
)

type duplicateReadingError struct {
	id string
}

func (e duplicateReadingError) Error() string {
	return fmt.Sprintf("reading already exists: %s", e.id)
}

func NewDuplicateReadingError(id string) error {
	return duplicateReadingError{id: id}
}
