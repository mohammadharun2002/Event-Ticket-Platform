package httpapi

import (
	"fmt"
	"net/http"
)

type rootResponse struct {
	Message string `json:"message"`
}

type healthResponse struct {
	Status      string `json:"status"`
	Environment string `json:"environment"`
}

// rootHandler handles GET /.
//
// Because the "/" pattern in http.ServeMux also matches unknown paths,
// the URL path is checked before processing the request.
func (app *Application) rootHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/" {
		app.notFoundResponse(w, r)
		return
	}

	if r.Method != http.MethodGet {
		app.methodNotAllowedResponse(
			w,
			r,
			http.MethodGet,
		)
		return
	}

	response := rootResponse{
		Message: "Event Ticket Booking API",
	}

	if err := writeJSON(
		w,
		http.StatusOK,
		response,
	); err != nil {
		app.serverErrorResponse(
			w,
			r,
			fmt.Errorf("write root response: %w", err),
		)
	}
}

// healthHandler handles GET /health.
func (app *Application) healthHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		app.methodNotAllowedResponse(
			w,
			r,
			http.MethodGet,
		)
		return
	}

	response := healthResponse{
		Status:      "available",
		Environment: app.Config.AppEnvironment,
	}

	if err := writeJSON(
		w,
		http.StatusOK,
		response,
	); err != nil {
		app.serverErrorResponse(
			w,
			r,
			fmt.Errorf("write health response: %w", err),
		)
	}
}

// panicHandler intentionally panics.
//
// It must only be registered in the development environment.
func (app *Application) panicHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		app.methodNotAllowedResponse(
			w,
			r,
			http.MethodGet,
		)
		return
	}

	panic("intentional debug panic")
}
