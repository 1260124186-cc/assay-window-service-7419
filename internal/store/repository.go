package store

import (
	"context"

	"assay-window-service/internal/domain"
)

type Repository interface {
	SaveProfile(context.Context, domain.Profile) error
	Profile(context.Context, string) (domain.Profile, error)
	HasReading(context.Context, string) (bool, error)
	AppendReading(context.Context, domain.Reading) error
	Readings(context.Context, domain.Window) ([]domain.Reading, error)
}
