package load

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const protectedQuery = `{"query":"{viewer{id role}}"}`

// ExpectedViewer binds protected workload success to an actual CMS principal.
type ExpectedViewer struct {
	ID   identifier.ID
	Role identity.Role
}

func (expected ExpectedViewer) valid() bool {
	return expected.ID.IsV7() && expected.Role.Valid()
}

// ProtectedRequest mixes equal live, ready, public locale and protected viewer reads.
func ProtectedRequest(index int) Request {
	if index%probeVariants == probeVariants-1 {
		return Request{Method: http.MethodPost, Path: graphqlPath, Body: protectedQuery}
	}

	return ProbeRequest(index)
}

// ValidateProtectedResponse requires the exact mapped principal, not merely HTTP 200.
func ValidateProtectedResponse(request Request, status int, body []byte, expected ExpectedViewer) error {
	if !expected.valid() || status != http.StatusOK {
		return errProbeResponse
	}

	if request.Path != graphqlPath || request.Body != protectedQuery {
		return ValidateResponse(request, status, body)
	}

	return validateViewerBody(body, expected)
}

func validateViewerBody(body []byte, expected ExpectedViewer) error {
	var response struct {
		Data struct {
			Viewer *struct {
				ID   string `json:"id"`
				Role string `json:"role"`
			} `json:"viewer"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}

	err := json.Unmarshal(body, &response)
	if err != nil || len(response.Errors) != 0 || response.Data.Viewer == nil {
		return errProbeResponse
	}

	role := "EDITOR"
	if expected.Role == identity.Owner {
		role = "OWNER"
	}

	if response.Data.Viewer.ID != expected.ID.String() || response.Data.Viewer.Role != role {
		return errProbeResponse
	}

	return nil
}

// RunProtectedWorkload uses real HTTP; the caller owns the credential-bearing client.
func RunProtectedWorkload(
	ctx context.Context, client *http.Client, address string, seconds int, expected ExpectedViewer,
) (Workload, error) {
	if !expected.valid() || client == nil {
		return Workload{}, errProbeResponse
	}

	return runWorkload(ctx, client, address, seconds, workloadPlan{
		request: ProtectedRequest,
		validate: func(request Request, status int, body []byte) error {
			return ValidateProtectedResponse(request, status, body, expected)
		},
	})
}
