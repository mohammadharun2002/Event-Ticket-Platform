package httpapi

import "net/http"

func (app *Application) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", app.healthHandler)

	if app.Config.AppEnvironment == "development" {
		mux.HandleFunc(
			"/debug/panic",
			app.panicHandler,
		)
	}

	// Register "/" last because it also receives unmatched routes.
	mux.HandleFunc("/", app.rootHandler)

	handler := app.recoverPanic(mux)
	handler = app.logRequest(handler)
	handler = app.requestIDMiddleware(handler)

	return handler
}
