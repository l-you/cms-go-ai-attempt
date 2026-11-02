package load

import (
	"encoding/json"
	"errors"
	"net/http"
)

const (
	probeVariants = 4
	graphqlPath   = "/graphql"
)

var errProbeResponse = errors.New("unexpected probe response")

// Request is a fixed, read-only feasibility probe.
type Request struct {
	Method string
	Path   string
	Body   string
}

// ProbeRequest mixes liveness, database readiness and complete locale selection.
func ProbeRequest(index int) Request {
	switch index % probeVariants {
	case 0:
		return Request{Method: http.MethodGet, Path: "/health/live", Body: ""}
	case 1:
		return Request{Method: http.MethodGet, Path: "/health/ready", Body: ""}
	default:
		return Request{Method: http.MethodPost, Path: graphqlPath,
			Body: `{"query":"{ publicLocales { code displayName isDefault } }"}`}
	}
}

type responseLocale struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
	IsDefault   bool   `json:"isDefault"`
}

type probeResponse struct {
	Status string `json:"status"`
	Data   struct {
		Locales []responseLocale `json:"publicLocales"`
	} `json:"data"`
	Errors []json.RawMessage `json:"errors"`
}

// ValidateResponse checks meaningful response invariants, not only the HTTP status.
func ValidateResponse(request Request, status int, body []byte) error {
	if status != http.StatusOK {
		return errProbeResponse
	}

	var response probeResponse

	err := json.Unmarshal(body, &response)
	if err != nil {
		return errProbeResponse
	}

	if len(response.Errors) != 0 {
		return errProbeResponse
	}

	switch request.Path {
	case "/health/live":
		if response.Status == "live" {
			return nil
		}
	case "/health/ready":
		if response.Status == "ready" {
			return nil
		}
	case graphqlPath:
		return validateLocales(response.Data.Locales)
	}

	return errProbeResponse
}

func validateLocales(locales []responseLocale) error {
	expected := []string{"EN_US", "UK_UA", "DE_DE", "HI_IN", "JA_JP", "RU_RU", "FR_FR", "ES_ES"}
	if len(locales) != len(expected) {
		return errProbeResponse
	}

	for index, code := range expected {
		item := locales[index]
		if item.Code != code || item.DisplayName == "" || item.IsDefault != (index == 0) {
			return errProbeResponse
		}
	}

	return nil
}
