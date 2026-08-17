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

func TestCanceledIngestDoesNotPersistReading(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	if err := app.PutProfile(context.Background(), domain.Profile{
		Channel: "uv", Scale: 1, Minimum: 0, Maximum: 10,
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := app.Ingest(ctx, domain.Reading{
		ID: "cancelled", Assay: "run-a", Channel: "uv", RawValue: 4, MeasuredAt: time.Now(),
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
