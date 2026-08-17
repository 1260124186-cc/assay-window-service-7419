package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"assay-window-service/internal/domain"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestIngestNormalizesReadingAndRejectsDuplicates(t *testing.T) {
	t.Parallel()
	app := service.NewApplication(store.NewMemoryRepository())
	ctx := context.Background()
	if err := app.PutProfile(ctx, domain.Profile{
		Channel: "uv",
		Offset:  1,
		Scale:   2,
		Minimum: 0,
		Maximum: 20,
	}); err != nil {
		t.Fatal(err)
	}

	input := domain.Reading{
		ID:         "r-1",
		Assay:      "run-a",
		Channel:    "uv",
		RawValue:   3,
		MeasuredAt: time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC),
	}
	saved, err := app.Ingest(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Value != 8 {
		t.Fatalf("normalized value = %v, want 8", saved.Value)
	}
	if _, err := app.Ingest(ctx, input); !errors.Is(err, domain.ErrReadingExists) {
		t.Fatalf("duplicate error = %v, want ErrReadingExists", err)
	}
}

func TestIngestPreservesMissingProfileError(t *testing.T) {
	t.Parallel()
	app := service.NewApplication(store.NewMemoryRepository())
	_, err := app.Ingest(context.Background(), domain.Reading{
		ID:         "missing-profile",
		Assay:      "run-a",
		Channel:    "uv",
		MeasuredAt: time.Now(),
	})
	if !errors.Is(err, domain.ErrProfileNotFound) {
		t.Fatalf("error = %v, want ErrProfileNotFound", err)
	}
}
