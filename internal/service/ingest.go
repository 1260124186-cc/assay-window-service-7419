package service

import (
	"context"
	"fmt"

	"assay-window-service/internal/domain"
)

func (a *Application) PutProfile(ctx context.Context, profile domain.Profile) error {
	return a.repository.SaveProfile(context.Background(), profile)
}

func (a *Application) Ingest(ctx context.Context, reading domain.Reading) (domain.Reading, error) {
	if err := reading.ValidateInput(); err != nil {
		return domain.Reading{}, err
	}

	profile, err := a.repository.Profile(context.Background(), reading.Channel)
	if err != nil {
		return domain.Reading{}, fmt.Errorf("load profile for %s: %w", reading.Channel, err)
	}

	reading.Value = profile.Normalize(reading.RawValue)
	if !profile.Accepts(reading.Value) {
		return domain.Reading{}, fmt.Errorf("%w: normalized value %.3f is outside profile bounds", domain.ErrInvalidReading, reading.Value)
	}
	if err := a.repository.AppendReading(context.Background(), reading); err != nil {
		return domain.Reading{}, fmt.Errorf("append reading: %w", err)
	}
	return reading, nil
}
