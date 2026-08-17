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

type profileLookupError struct {
	channel string
}

func (e profileLookupError) Error() string {
	return fmt.Sprintf("reference profile not found: %s", e.channel)
}

func NewProfileLookupError(channel string) error {
	return profileLookupError{channel: channel}
}
