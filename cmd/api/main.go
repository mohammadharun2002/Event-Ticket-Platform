package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"event-ticket-platform/internal/config"
	"event-ticket-platform/internal/httpapi"

	"github.com/joho/godotenv"
)

func main() {
	logger := log.New(
		os.Stdout,
		"",
		log.Ldate|log.Ltime|log.LUTC,
	)
	err := godotenv.Load()
	if err != nil {
		logger.Fatalf(
			"failed to load env: %v",
			err,
		)
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf(
			"failed to load configuration: %v",
			err,
		)
	}

	app := httpapi.NewApplication(
		cfg,
		logger,
	)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      app.Routes(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
		ErrorLog:     logger,
	}

	serverErrors := make(chan error, 1)

	go func() {
		logger.Printf(
			"starting API server environment=%s address=http://localhost:%s",
			cfg.AppEnvironment,
			cfg.Server.Port,
		)

		err := server.ListenAndServe()

		if err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	shutdownSignal, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		logger.Printf(
			"server failed: %v",
			err,
		)
		return

	case <-shutdownSignal.Done():
		logger.Println(
			"shutdown signal received",
		)
	}

	shutdownContext, cancel := context.WithTimeout(
		context.Background(),
		cfg.Server.ShutdownTimeout,
	)
	defer cancel()

	if err := server.Shutdown(shutdownContext); err != nil {
		logger.Printf(
			"graceful shutdown failed: %v",
			err,
		)

		if closeErr := server.Close(); closeErr != nil {
			logger.Printf(
				"forced server shutdown failed: %v",
				closeErr,
			)
		}
	}

	logger.Println("server stopped")
}
