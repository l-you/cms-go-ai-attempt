package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/RevoTale/cms-go/internal/adapters/ory/internal/adminhttp"
)

func (directory *Directory) exchange(
	ctx context.Context, method, path, contentType string, body []byte,
) (identityReply, int, error) {
	if ctx.Err() != nil {
		return identityReply{}, 0, unavailable(ctx, ctx.Err())
	}

	select {
	case directory.admission <- struct{}{}:
		defer func() { <-directory.admission }()
	default:
		return identityReply{}, 0, unavailable(ctx, errBusy)
	}

	bounded, cancel := context.WithTimeout(ctx, directory.timeout)
	defer cancel()

	address := *directory.origin
	address.Path = path

	request, err := http.NewRequestWithContext(bounded, method, address.String(), bytes.NewReader(body))
	if err != nil {
		return identityReply{}, 0, unavailable(bounded, err)
	}

	request.Header.Set("Accept", "application/json")

	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	response, err := directory.client.Do(request)
	if err != nil {
		return identityReply{}, 0, unavailable(bounded, err)
	}

	reply, err := readReply(bounded, response)
	if err != nil {
		return identityReply{}, 0, err
	}

	if bounded.Err() != nil {
		return identityReply{}, 0, unavailable(bounded, bounded.Err())
	}

	err = responseFailure(bounded, response, method)
	if err != nil {
		return identityReply{}, 0, err
	}

	return reply, response.StatusCode, nil
}

func readReply(ctx context.Context, response *http.Response) (identityReply, error) {
	encoded, readErr := io.ReadAll(io.LimitReader(response.Body, adminhttp.MaximumResponseBytes+1))

	closeErr := response.Body.Close()
	if readErr != nil || closeErr != nil || len(encoded) > adminhttp.MaximumResponseBytes {
		return identityReply{}, unavailable(ctx, errors.Join(readErr, closeErr, errProvider))
	}

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		return identityReply{ID: "", SchemaID: "", ExternalID: "", State: "", Traits: nil}, nil
	}

	reply, err := decodeReply(response.Header.Get("Content-Type"), encoded)
	if err != nil {
		return identityReply{}, unavailable(ctx, err)
	}

	return reply, nil
}

func decodeReply(contentType string, encoded []byte) (identityReply, error) {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		return identityReply{}, errProvider
	}

	var reply identityReply

	if json.Unmarshal(encoded, &reply) != nil {
		return identityReply{}, errProvider
	}

	return reply, nil
}
