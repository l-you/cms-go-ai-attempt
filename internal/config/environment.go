package config

import (
	"io"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	schemeHTTP  = "http"
	schemeHTTPS = "https"
)

func parseEnvironment(environment []string) (map[string]string, error) {
	return parseKnownEnvironment(environment, knownKey)
}

func parseKnownEnvironment(environment []string, known func(string) bool) (map[string]string, error) {
	values := make(map[string]string)

	for _, entry := range environment {
		key, value, found := strings.Cut(entry, "=")
		if !strings.HasPrefix(key, "CMS_") {
			continue
		}

		if !found || !known(key) {
			return nil, fieldError("unknown CMS key")
		}

		if _, duplicate := values[key]; duplicate {
			return nil, fieldError(key)
		}

		values[key] = value
	}

	return values, nil
}

func knownKey(key string) bool {
	switch key {
	case "CMS_MEDIA_DOWNLOAD_S3_ENDPOINT", "CMS_MEDIA_DOWNLOAD_S3_BUCKET", "CMS_MEDIA_DOWNLOAD_S3_REGION",
		"CMS_MEDIA_DOWNLOAD_S3_ACCESS_KEY_ID", "CMS_MEDIA_DOWNLOAD_S3_SECRET_ACCESS_KEY":
		return true
	case "CMS_MEDIA_S3_ENDPOINT", "CMS_MEDIA_S3_BUCKET", "CMS_MEDIA_S3_REGION",
		"CMS_MEDIA_S3_ACCESS_KEY_ID", "CMS_MEDIA_S3_SECRET_ACCESS_KEY":
		return true
	case "CMS_ADMIN_EXPORT_PATH":
		return true
	case "CMS_ENV", "CMS_LISTEN", "CMS_DATABASE_URL", "CMS_DATABASE_URL_FILE", "CMS_ALLOWED_ORIGINS":
		return true
	case "CMS_DB_MAX_CONNS", "CMS_GRAPHQL_BODY_BYTES", "CMS_GRAPHQL_DEPTH", "CMS_GRAPHQL_ALIASES":
		return true
	case "CMS_GRAPHQL_ROOT_FIELDS", "CMS_GRAPHQL_COMPLEXITY", "CMS_GRAPHQL_VARIABLE_DEPTH":
		return true
	case "CMS_READ_TIMEOUT", "CMS_WRITE_TIMEOUT", "CMS_PUBLIC_ORIGIN", "CMS_ORY_PUBLIC_ORIGIN", "CMS_ORY_TIMEOUT":
		return true
	default:
		return false
	}
}

func validListen(address string) bool {
	if strings.HasPrefix(address, ":") {
		address = "0.0.0.0" + address
	}

	parsed, err := netip.ParseAddrPort(address)

	return err == nil && parsed.Port() != 0
}

func databaseSecret(values map[string]string) (Secret, error) {
	text := values["CMS_DATABASE_URL"]

	if path := values["CMS_DATABASE_URL_FILE"]; path != "" {
		if text != "" {
			return Secret{}, fieldError("CMS_DATABASE_URL_FILE")
		}

		var err error

		text, err = readSecretFile(path)
		if err != nil {
			return Secret{}, err
		}
	}

	parsed, err := url.Parse(text)
	if err != nil || !validDatabaseURL(parsed) {
		return Secret{}, fieldError("CMS_DATABASE_URL")
	}

	return Secret{text: text}, nil
}

func validDatabaseURL(value *url.URL) bool {
	return value != nil && (value.Scheme == "postgres" || value.Scheme == "postgresql") &&
		value.Hostname() != "" && value.Path != "" && value.Path != "/" && value.Fragment == ""
}

func readSecretFile(path string) (string, error) {
	const maximumBytes = 4096

	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return "", fieldError("CMS_DATABASE_URL_FILE")
	}

	data, readErr := io.ReadAll(io.LimitReader(file, maximumBytes+1))

	closeErr := file.Close()
	if readErr != nil || closeErr != nil || len(data) > maximumBytes {
		return "", fieldError("CMS_DATABASE_URL_FILE")
	}

	return strings.TrimSpace(string(data)), nil
}

func parseOrigins(text string, mode Environment) ([]string, error) {
	origins := strings.Split(text, ",")

	for _, origin := range origins {
		parsed, err := url.Parse(origin)
		if err != nil || !validOrigin(parsed, origin, mode) {
			return nil, fieldError("CMS_ALLOWED_ORIGINS")
		}
	}

	return origins, nil
}

func validOrigin(value *url.URL, text string, mode Environment) bool {
	if value == nil || value.Hostname() == "" || value.User != nil || strings.Contains(text, "*") {
		return false
	}

	if value.Scheme != schemeHTTPS && (mode == Production || value.Scheme != schemeHTTP) {
		return false
	}

	return text == value.Scheme+"://"+value.Host
}
