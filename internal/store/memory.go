package store

import (
	"context"
	"fmt"
	"sync"

	"assay-window-service/internal/domain"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	profiles map[string]domain.Profile
	readings map[string][]domain.Reading
	ids      map[string]struct{}
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		profiles: make(map[string]domain.Profile),
		readings: make(map[string][]domain.Reading),
		ids:      make(map[string]struct{}),
	}
}

func (r *MemoryRepository) SaveProfile(ctx context.Context, profile domain.Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := profile.Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.profiles[profile.Channel] = profile
	return nil
}

func (r *MemoryRepository) Profile(ctx context.Context, channel string) (domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return domain.Profile{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	profile, ok := r.profiles[channel]
	if !ok {
		return domain.Profile{}, fmt.Errorf("%w: %s", domain.ErrProfileNotFound, channel)
	}
	return profile, nil
}

func (r *MemoryRepository) HasReading(ctx context.Context, id string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.ids[id]
	return exists, nil
}

func (r *MemoryRepository) AppendReading(ctx context.Context, reading domain.Reading) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.readings[reading.Assay] = append(r.readings[reading.Assay], reading)
	r.ids[reading.ID] = struct{}{}
	return nil
}

func (r *MemoryRepository) Readings(ctx context.Context, window domain.Window) ([]domain.Reading, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	all := r.readings[window.Assay]
	result := make([]domain.Reading, 0, len(all))
	for _, reading := range all {
		if reading.Channel == window.Channel &&
			!reading.MeasuredAt.Before(window.From) &&
			!reading.MeasuredAt.After(window.To) {
			result = append(result, reading)
		}
	}
	return result, nil
}
