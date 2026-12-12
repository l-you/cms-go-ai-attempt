// Package config parses composition-root settings without exposing secret values in diagnostics.
package config

import (
	"path/filepath"
	"time"
)

// Environment is a closed deployment mode; production is never inferred from a typo.
type Environment uint8

// Deployment modes have stable numeric values.
const (
	Production Environment = iota + 1
	Development
	Test
)

// Secret prevents accidental formatting of configuration credentials.
type Secret struct {
	text string
}

// Value reveals a secret exclusively for adapter construction; never log the result.
func (secret Secret) Value() string { return secret.text }

// String redacts normal formatting.
func (Secret) String() string { return "[redacted]" }

// GoString redacts Go-syntax formatting, including nested configuration dumps.
func (Secret) GoString() string { return "[redacted]" }

// Limits bounds GraphQL work before application use cases run.
type Limits struct {
	BodyBytes     int
	Depth         int
	Aliases       int
	RootFields    int
	Complexity    int
	VariableDepth int
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
}

// Config is parsed once and passed explicitly to composition roots.
type Config struct {
	MediaDownloadStorage MediaStorage
	MediaStorage         MediaStorage
	Authentication       Authentication
	Environment          Environment
	ListenAddress        string
	AdminExportPath      string
	DatabaseURL          Secret
	AllowedOrigins       []string
	PoolMaxConnections   int32
	Limits               Limits
}

type fieldError string

func (field fieldError) Error() string { return "invalid configuration: " + string(field) }

// Load accepts an explicit environment snapshot; unrelated process variables are ignored.
func Load(environment []string) (Config, error) {
	values, err := parseEnvironment(environment)
	if err != nil {
		return Config{}, err
	}

	mode, err := parseMode(values["CMS_ENV"])
	if err != nil {
		return Config{}, err
	}

	directory := values["CMS_ADMIN_EXPORT_PATH"]
	if directory != "" && (!filepath.IsAbs(directory) || filepath.Clean(directory) != directory || directory == "/") {
		return Config{}, fieldError("CMS_ADMIN_EXPORT_PATH")
	}

	return assemble(values, mode)
}

func parseMode(text string) (Environment, error) {
	switch text {
	case "production":
		return Production, nil
	case "development":
		return Development, nil
	case "test":
		return Test, nil
	default:
		return 0, fieldError("CMS_ENV")
	}
}

func assemble(values map[string]string, mode Environment) (Config, error) {
	if !validListen(values["CMS_LISTEN"]) {
		return Config{}, fieldError("CMS_LISTEN")
	}

	origins, err := parseOrigins(values["CMS_ALLOWED_ORIGINS"], mode)
	if err != nil {
		return Config{}, err
	}

	database, err := databaseSecret(values)
	if err != nil {
		return Config{}, err
	}

	pool, err := poolConnections(values)
	if err != nil {
		return Config{}, err
	}

	limits, err := parseLimits(values)
	if err != nil {
		return Config{}, err
	}

	authentication, err := parseAuthentication(values, mode, origins)
	if err != nil {
		return Config{}, err
	}

	storage, err := parseMediaStorage(values, mode)
	if err != nil {
		return Config{}, err
	}

	downloadStorage, err := parseMediaDownloadStorage(values, mode)
	if err != nil {
		return Config{}, err
	}

	return Config{
		MediaDownloadStorage: downloadStorage,
		AdminExportPath:      values["CMS_ADMIN_EXPORT_PATH"],
		MediaStorage:         storage,
		Authentication:       authentication,
		Environment:          mode, ListenAddress: values["CMS_LISTEN"], DatabaseURL: database,
		AllowedOrigins: origins, PoolMaxConnections: pool, Limits: limits,
	}, nil
}
