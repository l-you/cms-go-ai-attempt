// Package graphql adapts schema-first GraphQL requests to application use cases.
package graphql

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"slices"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
	"github.com/RevoTale/cms-go/internal/transport/graphql/generated"
	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

// Options contains explicit composition-root budgets and diagnostic policy.
type Options struct {
	PublicAuthors     *application.PublicAuthors
	PublicTags        *application.PublicTags
	AdminAuthors      *application.AdminAuthors
	AdminTags         *application.AdminTags
	Auth              *application.Auth
	Provisioning      *application.Provisioning
	Authority         *application.AuthorityManagement
	AuthorCreation    *application.AuthorCreationService
	AuthorTranslation *application.AuthorTranslationService
	AuthorShared      *application.AuthorSharedService
	TagCreation       *application.TagCreationService
	TagWrites         *application.TagWriteService
	AllowedOrigins    []string
	JobBudget         JobBudget
	SessionBudget     authentication.SessionBudget
	Limits            config.Limits
	Introspection     bool
	Logger            *slog.Logger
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
	if locales == nil || options.Logger == nil || !validLimits(options.Limits) || !validAuthenticationOptions(options) {
		return nil, optionsError{}
	}

	options.AllowedOrigins = slices.Clone(options.AllowedOrigins)

	var configuration generated.Config

	configuration.Resolvers = &resolver{
		locales: locales, provisioning: options.Provisioning, authority: options.Authority,
		authorCreation: options.AuthorCreation, authors: options.PublicAuthors, tags: options.PublicTags,
		adminAuthors: options.AdminAuthors, adminTags: options.AdminTags,
		authorTranslation: options.AuthorTranslation, authorShared: options.AuthorShared,
		tagCreation: options.TagCreation, tagWrites: options.TagWrites,
	}
	configuration.Complexity.Query.PublicLocales = localeComplexity
	configuration.Complexity.Query.AdminAuthorHistory = authorHistoryComplexity
	configuration.Complexity.Query.AdminAuthors = authorListComplexity
	configuration.Complexity.Query.AdminTags = tagListComplexity
	configuration.Complexity.Query.AdminTagHistory = tagHistoryComplexity
	server := handler.New(generated.NewExecutableSchema(configuration))
	server.AddTransport(transport.POST{ResponseHeaders: nil, UseGrapQLResponseJsonByDefault: true})
	server.SetParserTokenLimit(parserTokenBudget)
	server.SetDisableSuggestion(!options.Introspection)
	server.SetErrorPresenter(presentError(options.Logger))
	server.SetRecoverFunc(recoverError)
	server.Use(&selectionBudgetExtension{limits: options.Limits, schema: nil})
	server.AroundOperations(operationDeadline(options))

	if options.Introspection {
		server.Use(extension.Introspection{})
	}

	return &Handler{server: server, options: options}, nil
}

// ServeHTTP validates bounded input, assigns an untrusted-input-independent request ID and executes.
func (handler *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	request = requestmeta.Begin(writer, request)
	writer.Header().Set("Cache-Control", "no-store")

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
	handler.server.ServeHTTP(writer, captureAuthentication(request))
}

func validAuthenticationOptions(options Options) bool {
	hasOwnerCommands := options.Provisioning != nil || options.Authority != nil
	if (options.Auth == nil) != (options.SessionBudget == nil) || hasOwnerCommands != (options.JobBudget != nil) {
		return false
	}

	hasMutations := hasOwnerCommands || hasEditorialMutations(options)

	if (options.AdminAuthors != nil || options.AdminTags != nil) && options.Auth == nil {
		return false
	}

	return !hasMutations || (options.Auth != nil && len(options.AllowedOrigins) > 0)
}

func hasEditorialMutations(options Options) bool {
	return options.AuthorCreation != nil || options.AuthorTranslation != nil || options.AuthorShared != nil ||
		options.TagCreation != nil || options.TagWrites != nil
}

func validLimits(limits config.Limits) bool {
	return limits.BodyBytes > 0 && limits.Depth > 0 && limits.Aliases > 0 && limits.RootFields > 0 &&
		limits.Complexity > 0 && limits.VariableDepth > 0 && limits.ReadTimeout > 0 && limits.WriteTimeout > 0
}

func localeComplexity(child int) int {
	const maximumLocales = 8

	return 1 + maximumLocales*child
}
