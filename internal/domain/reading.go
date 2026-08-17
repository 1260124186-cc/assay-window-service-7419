package domain

import (
	"fmt"
	"time"
)

type Reading struct {
	ID         string
	Assay      string
	Channel    string
	RawValue   float64
	Value      float64
	MeasuredAt time.Time
}

func (r Reading) ValidateInput() error {
	if r.ID == "" || r.Assay == "" || r.Channel == "" || r.MeasuredAt.IsZero() {
		return fmt.Errorf("%w: id, assay, channel, and measurement time are required", ErrInvalidReading)
	}
	return nil
}
