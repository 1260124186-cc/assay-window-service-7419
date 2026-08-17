package domain

import "fmt"

type Profile struct {
	Channel string
	Offset  float64
	Scale   float64
	Minimum float64
	Maximum float64
}

func (p Profile) Validate() error {
	if p.Channel == "" || p.Scale == 0 || p.Minimum > p.Maximum {
		return fmt.Errorf("%w: profile fields are inconsistent", ErrInvalidReading)
	}
	return nil
}

func (p Profile) Normalize(raw float64) float64 {
	return (raw + p.Offset) * p.Scale
}

func (p Profile) Recalculate(reading Reading) Reading {
	reading.Value = p.Normalize(reading.RawValue)
	return reading
}

func (p Profile) Accepts(value float64) bool {
	return value >= p.Minimum && value <= p.Maximum
}
