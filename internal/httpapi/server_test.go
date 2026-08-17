package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"assay-window-service/internal/httpapi"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func TestProfileAndReadingEndpoints(t *testing.T) {
	t.Parallel()
	handler := httpapi.NewServer(service.NewApplication(store.NewMemoryRepository())).Routes()

	profile := httptest.NewRequest(http.MethodPut, "/profiles/uv", bytes.NewBufferString(`{"offset":1,"scale":2,"minimum":0,"maximum":10}`))
	profileResponse := httptest.NewRecorder()
	handler.ServeHTTP(profileResponse, profile)
	if profileResponse.Code != http.StatusOK {
		t.Fatalf("profile status = %d: %s", profileResponse.Code, profileResponse.Body.String())
	}

	reading := httptest.NewRequest(http.MethodPost, "/assays/run-a/readings", bytes.NewBufferString(`{"id":"r-1","channel":"uv","rawValue":3,"measuredAt":"2026-08-17T10:00:00Z"}`))
	readingResponse := httptest.NewRecorder()
	handler.ServeHTTP(readingResponse, reading)
	if readingResponse.Code != http.StatusCreated {
		t.Fatalf("reading status = %d: %s", readingResponse.Code, readingResponse.Body.String())
	}
}
