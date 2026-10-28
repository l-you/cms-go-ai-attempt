// Package requestmeta assigns trusted server-side HTTP correlation without using client identifiers.
package requestmeta

import (
	"context"
	"crypto/rand"
	"net/http"
)

type requestIDKey struct{}

// ID returns only correlation established inside this process, never an incoming header.
func ID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)

	return id
}

// Begin reuses trusted request context or establishes fresh correlation and JSON-safe headers.
func Begin(writer http.ResponseWriter, request *http.Request) *http.Request {
	correlationID := ID(request.Context())
	if correlationID == "" {
		correlationID = rand.Text()
		request = request.WithContext(context.WithValue(request.Context(), requestIDKey{}, correlationID))
	}

	writer.Header().Set("X-Request-ID", correlationID)
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.Header().Set("X-Frame-Options", "DENY")
	writer.Header().Set("Referrer-Policy", "no-referrer")

	return request
}

// Wrap covers standard router failures as well as application routes with the same correlation.
func Wrap(next http.Handler) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		next.ServeHTTP(writer, Begin(writer, request))
	}
}
