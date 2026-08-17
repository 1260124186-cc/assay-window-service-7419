package service_test

import (
	"context"
	"testing"
	"time"

	"assay-window-service/internal/domain"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestSummarizeUsesInclusiveWindow(t *testing.T) {
	t.Parallel()
	app := service.NewApplication(store.NewMemoryRepository())
	ctx := context.Background()
	if err := app.PutProfile(ctx, domain.Profile{
		Channel: "uv", Scale: 1, Minimum: 0, Maximum: 100,
	}); err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	for index, value := range []float64{2, 6, 10} {
		_, err := app.Ingest(ctx, domain.Reading{
			ID:         string(rune('a' + index)),
			Assay:      "run-a",
			Channel:    "uv",
			RawValue:   value,
			MeasuredAt: start.Add(time.Duration(index) * time.Minute),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	summary, err := app.Summarize(ctx, domain.Window{
		Assay: "run-a", Channel: "uv", From: start, To: start.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Count != 3 || summary.Minimum != 2 || summary.Maximum != 10 || summary.Average != 6 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
}
