package service

import (
	"context"
	"fmt"

	"assay-window-service/internal/domain"
)

func (a *Application) Summarize(ctx context.Context, window domain.Window) (domain.Summary, error) {
	if !window.Valid() {
		return domain.Summary{}, domain.ErrWindowInvalid
	}

	profile, err := a.repository.Profile(ctx, window.Channel)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("load profile for window: %w", err)
	}
	readings, err := a.repository.Readings(ctx, window, profile)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("load readings: %w", err)
	}

	summary := domain.Summary{Assay: window.Assay, Channel: window.Channel}
	for _, reading := range readings {
		if summary.Count == 0 || reading.Value < summary.Minimum {
			summary.Minimum = reading.Value
		}
		if summary.Count == 0 || reading.Value > summary.Maximum {
			summary.Maximum = reading.Value
		}
		summary.Count++
		summary.Average += reading.Value
	}
	if summary.Count > 0 {
		summary.Average /= float64(summary.Count)
	}
	return summary, nil
}
