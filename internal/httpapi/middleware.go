package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"
)

type contextKey string

const requestIDContextKey contextKey = "request-id"

var fallbackRequestCounter uint64

// responseRecorder captures the HTTP status code.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader records the status before sending it.
func (recorder *responseRecorder) WriteHeader(statusCode int) {
	if recorder.statusCode != 0 {
		return
	}

	recorder.statusCode = statusCode
	recorder.ResponseWriter.WriteHeader(statusCode)
}

// Write ensures that a default 200 status is recorded when a handler
// writes a response without explicitly calling WriteHeader.
func (recorder *responseRecorder) Write(data []byte) (int, error) {
	if recorder.statusCode == 0 {
		recorder.WriteHeader(http.StatusOK)
	}

	return recorder.ResponseWriter.Write(data)
}

// StatusCode returns the recorded response status.
func (recorder *responseRecorder) StatusCode() int {
	if recorder.statusCode == 0 {
		return http.StatusOK
	}

	return recorder.statusCode
}

// HasWrittenHeader reports whether the response has already started.
func (recorder *responseRecorder) HasWrittenHeader() bool {
	return recorder.statusCode != 0
}

// Unwrap allows Go HTTP helpers to access the original ResponseWriter.
func (recorder *responseRecorder) Unwrap() http.ResponseWriter {
	return recorder.ResponseWriter
}

// requestIDMiddleware adds a request ID to every incoming request.
func (app *Application) requestIDMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		requestID := strings.TrimSpace(
			r.Header.Get("X-Request-ID"),
		)

		if requestID == "" {
			requestID = generateRequestID()
		}

		w.Header().Set("X-Request-ID", requestID)

		ctx := context.WithValue(
			r.Context(),
			requestIDContextKey,
			requestID,
		)

		next.ServeHTTP(
			w,
			r.WithContext(ctx),
		)
	})
}

// logRequest logs the request method, path, status, duration, and request ID.
func (app *Application) logRequest(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		startedAt := time.Now()

		recorder := &responseRecorder{
			ResponseWriter: w,
		}

		defer func() {
			app.Logger.Printf(
				"level=INFO request_id=%s method=%s path=%s status=%d duration=%s",
				requestIDFromContext(r.Context()),
				r.Method,
				r.URL.Path,
				recorder.StatusCode(),
				time.Since(startedAt),
			)
		}()

		next.ServeHTTP(recorder, r)
	})
}

// recoverPanic catches unexpected panics and prevents the server from stopping.
func (app *Application) recoverPanic(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		defer func() {
			recovered := recover()

			if recovered == nil {
				return
			}

			// Preserve Go's special behavior for intentionally aborted
			// HTTP connections.
			if recovered == http.ErrAbortHandler {
				panic(http.ErrAbortHandler)
			}

			app.Logger.Printf(
				"level=ERROR request_id=%s method=%s path=%s panic=%q\nstack_trace=%s",
				requestIDFromContext(r.Context()),
				r.Method,
				r.URL.Path,
				fmt.Sprint(recovered),
				debug.Stack(),
			)

			// When the handler already started writing a response, it is too
			// late to replace it with a valid JSON 500 response. Abort the
			// current connection instead.
			if recorder, ok := w.(*responseRecorder); ok {
				if recorder.HasWrittenHeader() {
					panic(http.ErrAbortHandler)
				}
			}

			w.Header().Set("Connection", "close")

			app.errorResponse(
				w,
				r,
				http.StatusInternalServerError,
				"internal_server_error",
				"The server encountered a problem",
			)
		}()

		next.ServeHTTP(w, r)
	})
}

// requestIDFromContext returns the request ID stored in the context.
func requestIDFromContext(ctx context.Context) string {
	requestID, ok := ctx.Value(
		requestIDContextKey,
	).(string)

	if !ok || requestID == "" {
		return "unknown"
	}

	return requestID
}

// generateRequestID creates a random request ID using the standard library.
func generateRequestID() string {
	randomBytes := make([]byte, 16)

	if _, err := rand.Read(randomBytes); err == nil {
		return hex.EncodeToString(randomBytes)
	}

	// Extremely unlikely fallback when the operating system random source
	// is unavailable.
	counter := atomic.AddUint64(
		&fallbackRequestCounter,
		1,
	)

	return fmt.Sprintf(
		"%d-%d",
		time.Now().UnixNano(),
		counter,
	)
}
