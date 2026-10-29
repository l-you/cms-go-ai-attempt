package authproxy

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

func (gateway *Handler) providerRequest(ctx context.Context, incoming *http.Request) (*http.Request, int) {
	body, status := gatewayBody(incoming)
	if status != 0 {
		return nil, status
	}

	contentType, valid := gatewayContentType(incoming)
	if !valid {
		return nil, http.StatusBadRequest
	}

	destination := *gateway.upstream
	destination.Path = strings.TrimPrefix(incoming.URL.Path, "/auth")
	destination.RawPath = ""
	destination.RawQuery = incoming.URL.RawQuery

	outgoing, err := http.NewRequestWithContext(ctx, incoming.Method, destination.String(), bytes.NewReader(body))
	if err != nil {
		return nil, http.StatusBadRequest
	}

	outgoing.Host = gateway.public.Host
	outgoing.Header.Set("Accept", incoming.Header.Get("Accept"))
	outgoing.Header.Set("Content-Type", contentType)

	if !gateway.forwardCredentials(outgoing, incoming) {
		return nil, http.StatusBadRequest
	}

	if origin := incoming.Header.Get("Origin"); origin != "" {
		outgoing.Header.Set("Origin", origin)
	}

	return outgoing, 0
}

func gatewayBody(incoming *http.Request) ([]byte, int) {
	if incoming.ContentLength > maximumBodyBytes || len(incoming.URL.RawQuery) > maximumQueryBytes {
		return nil, http.StatusRequestEntityTooLarge
	}

	_, queryErr := url.ParseQuery(incoming.URL.RawQuery)
	if queryErr != nil {
		return nil, http.StatusBadRequest
	}

	if incoming.Method == http.MethodGet && (incoming.ContentLength != 0 || len(incoming.TransferEncoding) != 0) {
		return nil, http.StatusBadRequest
	}

	body, readErr := io.ReadAll(io.LimitReader(incoming.Body, maximumBodyBytes+1))
	if readErr != nil {
		return nil, http.StatusBadRequest
	}

	if len(body) > maximumBodyBytes {
		return nil, http.StatusRequestEntityTooLarge
	}

	return body, 0
}

func gatewayContentType(incoming *http.Request) (string, bool) {
	if incoming.Method != http.MethodPost {
		return "", true
	}

	mediaType, _, err := mime.ParseMediaType(incoming.Header.Get("Content-Type"))

	return mediaType, err == nil && (mediaType == "application/json" || mediaType == "application/x-www-form-urlencoded")
}
