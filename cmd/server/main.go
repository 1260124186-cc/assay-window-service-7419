package main

import (
	"log"
	"net/http"
	"os"

	"assay-window-service/internal/httpapi"
	"assay-window-service/internal/service"
	"assay-window-service/internal/store"
)

func main() {
	repository := store.NewMemoryRepository()
	application := service.NewApplication(repository)
	server := httpapi.NewServer(application)

	address := os.Getenv("ASSAY_ADDR")
	if address == "" {
		address = ":8080"
	}

	log.Printf("assay window service listening on %s", address)
	if err := http.ListenAndServe(address, server.Routes()); err != nil {
		log.Fatal(err)
	}
}
