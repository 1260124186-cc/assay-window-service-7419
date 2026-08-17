package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"assay-window-service/internal/httpapi"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestUnknownChannelReadingReturnsNotFound(t *testing.T) {
	handler := httpapi.NewServer(service.NewApplication(store.NewMemoryRepository())).Routes()
	request := httptest.NewRequest(
		http.MethodPost,
		"/assays/run-a/readings",
		strings.NewReader(`{"id":"missing-1","channel":"missing","rawValue":4,"measuredAt":"`+time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC).Format(time.RFC3339)+`"}`),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}
