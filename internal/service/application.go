package service

import "assay-window-service/internal/store"

type Application struct {
	repository store.Repository
}

func NewApplication(repository store.Repository) *Application {
	return &Application{repository: repository}
}
