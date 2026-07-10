package httpapi

import (
	"event-ticket-platform/internal/config"
	"log"
)

type Application struct {
	Config config.Config
	Logger *log.Logger
}

func NewApplication(cfg config.Config, logger *log.Logger) *Application {
	return &Application{
		Config: cfg,
		Logger: logger,
	}
}
