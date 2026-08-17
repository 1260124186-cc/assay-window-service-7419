package service_test

import (
	"context"
	"testing"
	"time"

	"assay-window-service/internal/domain"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestInvalidProfileDoesNotBlockLaterProfileUpdate(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	if err := app.PutProfile(context.Background(), domain.Profile{
		Channel: "uv", Scale: 0, Minimum: 0, Maximum: 10,
	}); err == nil {
		t.Fatal("invalid profile unexpectedly succeeded")
	}

	done := make(chan error, 1)
	go func() {
		done <- app.PutProfile(context.Background(), domain.Profile{
			Channel: "uv", Scale: 1, Minimum: 0, Maximum: 10,
		})
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("valid profile failed: %v", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("valid profile update remained blocked after invalid input")
	}
}
