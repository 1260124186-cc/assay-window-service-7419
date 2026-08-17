package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"assay-window-service/internal/domain"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestConcurrentDuplicateSubmissionsPersistOnlyOneReading(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	if err := app.PutProfile(context.Background(), domain.Profile{
		Channel: "uv", Scale: 1, Minimum: 0, Maximum: 10,
	}); err != nil {
		t.Fatal(err)
	}

	const workers = 24
	start := make(chan struct{})
	results := make(chan error, workers)
	var group sync.WaitGroup
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			_, err := app.Ingest(context.Background(), domain.Reading{
				ID: "same-id", Assay: "run-a", Channel: "uv", RawValue: 4, MeasuredAt: time.Now(),
			})
			results <- err
		}()
	}
	close(start)
	group.Wait()
	close(results)

	successes := 0
	duplicates := 0
	for err := range results {
		if err == nil {
			successes++
		} else if errors.Is(err, domain.ErrReadingExists) {
			duplicates++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if successes != 1 || duplicates != workers-1 {
		t.Fatalf("successes = %d, duplicates = %d", successes, duplicates)
	}
}
