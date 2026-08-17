package domain

import "errors"

var (
	ErrProfileNotFound = errors.New("reference profile not found")
	ErrReadingExists   = errors.New("reading already exists")
	ErrInvalidReading  = errors.New("invalid reading")
	ErrWindowInvalid   = errors.New("invalid time window")
)
