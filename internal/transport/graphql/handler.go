// Package graphql adapts schema-first GraphQL requests to application use cases.
package graphql

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport/graphql/generated"
)

// Options contains explicit composition-root budgets and diagnostic policy.
type Options struct {
	Limits        config.Limits
	Introspection bool
	Logger        *slog.Logger
}

// Handler bounds requests before they reach gqlgen or application code.
type Handler struct {
	server  *handler.Server
	options Options
}

type optionsError struct{}

func (optionsError) Error() string { return "invalid GraphQL handler configuration" }

// NewHandler composes bounded POST transport without enabling multipart, GET or batching.
func NewHandler(locales *application.Locales, options Options) (*Handler, error) {
	if locales == nil || options.Logger == nil || !validLimits(options.Limits) {
		return nil, optionsError{}
	}

	var configuration generated.Config

	configuration.Resolvers = &resolver{locales: locales}
	configuration.Complexity.Query.PublicLocales = localeComplexity
	server := handler.New(generated.NewExecutableSchema(configuration))
	server.AddTransport(transport.POST{ResponseHeaders: nil, UseGrapQLResponseJsonByDefault: true})
	server.SetParserTokenLimit(parserTokenBudget)
	server.SetDisableSuggestion(!options.Introspection)
	server.SetErrorPresenter(presentError(options.Logger))
	server.SetRecoverFunc(recoverError)
	server.Use(&selectionBudgetExtension{limits: options.Limits, schema: nil})
	server.AroundOperations(operationDeadline(options.Limits))

	if options.Introspection {
		server.Use(extension.Introspection{})
	}

	return &Handler{server: server, options: options}, nil
}

// ServeHTTP validates bounded input, assigns an untrusted-input-independent request ID and executes.
func (handler *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	id := rand.Text()
	writer.Header().Set("X-Request-ID", id)
	writer.Header().Set("X-Content-Type-Options", "nosniff")

	ctx := context.WithValue(request.Context(), requestIDKey{}, id)
	request = request.WithContext(ctx)

	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		handler.reject(writer, request, "METHOD_NOT_ALLOWED", http.StatusMethodNotAllowed)

		return
	}

	code, status := transportRejection(request)
	if code != "" {
		handler.reject(writer, request, code, status)

		return
	}

	body, code := boundedBody(request, handler.options.Limits.BodyBytes)
	if code == codeBodyTooLarge {
		handler.reject(writer, request, code, http.StatusRequestEntityTooLarge)

		return
	}

	if code == "" {
		code = requestBudget(body, handler.options.Limits)
	}

	if code != "" {
		handler.reject(writer, request, code, http.StatusBadRequest)

		return
	}

	request.Body = io.NopCloser(bytes.NewReader(body))
	handler.server.ServeHTTP(writer, request)
}

func validLimits(limits config.Limits) bool {
	return limits.BodyBytes > 0 && limits.Depth > 0 && limits.Aliases > 0 && limits.RootFields > 0 &&
		limits.Complexity > 0 && limits.VariableDepth > 0 && limits.ReadTimeout > 0 && limits.WriteTimeout > 0
}

func localeComplexity(child int) int {
	const maximumLocales = 8

	return 1 + maximumLocales*child
}
