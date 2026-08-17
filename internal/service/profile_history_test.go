package service_test

import (
	"context"
	"testing"
	"time"

	"assay-window-service/internal/domain"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestWindowKeepsValueNormalizedAtIngestionTime(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	ctx := context.Background()
	start := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	if err := app.PutProfile(ctx, domain.Profile{Channel: "uv", Scale: 1, Minimum: 0, Maximum: 20}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Ingest(ctx, domain.Reading{
		ID: "r-1", Assay: "run-a", Channel: "uv", RawValue: 4, MeasuredAt: start,
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.PutProfile(ctx, domain.Profile{Channel: "uv", Scale: 2, Minimum: 0, Maximum: 20}); err != nil {
		t.Fatal(err)
	}

	summary, err := app.Summarize(ctx, domain.Window{
		Assay: "run-a", Channel: "uv", From: start, To: start,
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Average != 4 {
		t.Fatalf("average = %v, want normalized value saved at ingestion", summary.Average)
	}
}
