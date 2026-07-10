package httpapi

import (
	"fmt"
	"net/http"
	"strings"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error apiError `json:"error"`
}

func (app *Application) errorResponse(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	code string,
	message string,
) {
	response := errorEnvelope{
		Error: apiError{
			Code:    code,
			Message: message,
		},
	}

	if err := writeJSON(w, status, response); err != nil {
		app.Logger.Printf(
			"level=ERROR request_id=%s method=%s path=%s error=%q",
			requestIDFromContext(r.Context()),
			r.Method,
			r.URL.Path,
			fmt.Sprintf("failed to write error message: %v", err),
		)
	}
}

func (app *Application) badRequestResponse(
	w http.ResponseWriter,
	r *http.Request,
	message string,
) {
	if strings.TrimSpace(message) == "" {
		message = "The request could not be understood"
	}

	app.errorResponse(
		w,
		r,
		http.StatusBadRequest,
		"bad_request",
		message,
	)
}

func (app *Application) notFoundResponse(
	w http.ResponseWriter,
	r *http.Request,
) {
	app.errorResponse(
		w,
		r,
		http.StatusNotFound,
		"not_found",
		"The requested resource could not be found",
	)
}

func (app *Application) methodNotAllowedResponse(
	w http.ResponseWriter,
	r *http.Request,
	allowedMethods ...string,
) {
	w.Header().Set("Allow", strings.Join(allowedMethods, ", "))

	app.errorResponse(
		w,
		r,
		http.StatusMethodNotAllowed,
		"method_not_allowed",
		"The requested method is not allowed",
	)
}

func (app *Application) serverErrorResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	app.Logger.Printf(
		"level=ERROR request_id=%s method=%s path=%s error=%q",
		requestIDFromContext(r.Context()),
		r.Method,
		r.URL.Path,
		err.Error(),
	)

	app.errorResponse(
		w,
		r,
		http.StatusInternalServerError,
		"internal_server_error",
		"The server encountered a problem",
	)
}
