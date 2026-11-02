package load

import (
	"errors"
	"net/url"
	"strings"
)

var errLocalDatabase = errors.New("load requires the explicit local cms PostgreSQL database")

// ValidateLocalDatabase permits only the development database and prevents query host overrides.
func ValidateLocalDatabase(address string) error {
	parsed, err := url.Parse(address)
	if err != nil {
		return errLocalDatabase
	}

	if (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") ||
		parsed.Path != "/cms" || parsed.Port() != "5432" || parsed.Fragment != "" {
		return errLocalDatabase
	}

	switch parsed.Hostname() {
	case "postgres", "127.0.0.1", "::1":
	default:
		return errLocalDatabase
	}

	return validateDatabaseQuery(parsed.RawQuery)
}

func validateDatabaseQuery(raw string) error {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return errLocalDatabase
	}

	for key := range values {
		if key != "sslmode" {
			return errLocalDatabase
		}
	}

	return nil
}

// ProbeEnvironment replaces inherited CMS configuration while retaining explicit Go runtime overrides.
func ProbeEnvironment(inherited []string, databaseURL, address string) []string {
	values := make([]string, 0, len(inherited))

	for _, value := range inherited {
		if !strings.HasPrefix(value, "CMS_") {
			values = append(values, value)
		}
	}

	return append(values, "CMS_ENV=production", "CMS_LISTEN="+address, "CMS_DATABASE_URL="+databaseURL,
		"CMS_ALLOWED_ORIGINS=https://cms.example.test",
		"CMS_PUBLIC_ORIGIN=https://cms.example.test", "CMS_ORY_PUBLIC_ORIGIN=http://127.0.0.1:1")
}

func probeEnvironmentWithOrigin(inherited []string, databaseURL, address, origin string) []string {
	values := ProbeEnvironment(inherited, databaseURL, address)
	for index, value := range values {
		if strings.HasPrefix(value, "CMS_ORY_PUBLIC_ORIGIN=") {
			values[index] = "CMS_ORY_PUBLIC_ORIGIN=" + origin
		}
	}

	return values
}
