package authproxy

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

// ServeHTTP rejects unknown surfaces before reading credentials or contacting Ory.
func (gateway *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	gateway.serve(writer, requestmeta.Begin(writer, request))
}

func (gateway *Handler) serve(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")

	deadline := time.Now().Add(gateway.timeout)
	if !setGatewayDeadlines(writer, deadline) {
		rejectGateway(writer, request, http.StatusInternalServerError)

		return
	}

	class, status := gateway.requestPolicy(request)
	if status != 0 {
		rejectGateway(writer, request, status)

		return
	}

	select {
	case gateway.admission <- struct{}{}:
		defer func() { <-gateway.admission }()
	default:
		rejectGateway(writer, request, http.StatusTooManyRequests)

		return
	}

	status = gateway.ratePolicy(request, class)
	if status != 0 {
		rejectGateway(writer, request, status)

		return
	}

	ctx, cancel := context.WithDeadline(request.Context(), deadline)
	defer cancel()

	reply, status := gateway.exchange(ctx, request)
	if status != 0 {
		rejectGateway(writer, request, status)

		return
	}

	writeGatewayReply(writer, reply)
}

func (gateway *Handler) requestPolicy(request *http.Request) (RouteClass, int) {
	class, allowed := Classify(request.Method, request.URL.Path)
	if !allowed || request.URL.RawPath != "" || request.URL.IsAbs() {
		return 0, http.StatusNotFound
	}

	if !gateway.validOrigin(request) {
		return 0, http.StatusForbidden
	}

	return class, 0
}

func setGatewayDeadlines(writer http.ResponseWriter, deadline time.Time) bool {
	controller := http.NewResponseController(writer)
	readErr := controller.SetReadDeadline(deadline)
	writeErr := controller.SetWriteDeadline(deadline)

	return readErr == nil && writeErr == nil
}

func (gateway *Handler) validOrigin(request *http.Request) bool {
	values := request.Header.Values("Origin")
	if len(values) > 1 {
		return false
	}

	origin := request.Header.Get("Origin")
	if origin == "" {
		return request.Method != http.MethodPost
	}

	return origin == gateway.public.String()
}

func rejectGateway(writer http.ResponseWriter, request *http.Request, status int) {
	if request.ContentLength != 0 || len(request.TransferEncoding) > 0 {
		writer.Header().Set("Connection", "close")
	}

	writer.Header().Set("Content-Type", "application/json")

	if status == http.StatusTooManyRequests {
		writer.Header().Set("Retry-After", "1")
	}

	writer.WriteHeader(status)

	payload := struct {
		Error     string `json:"error"`
		RequestID string `json:"requestId"`
	}{Error: http.StatusText(status), RequestID: requestmeta.ID(request.Context())}

	err := json.NewEncoder(writer).Encode(payload)
	if err != nil {
		return
	}
}

func writeGatewayReply(writer http.ResponseWriter, reply gatewayReply) {
	if len(reply.body) > 0 {
		writer.Header().Set("Content-Type", "application/json")
	}

	if reply.location != "" {
		writer.Header().Set("Location", reply.location)
	}

	for _, cookie := range reply.cookies {
		http.SetCookie(writer, cookie)
	}

	writer.WriteHeader(reply.status)

	_, err := writer.Write(reply.body)
	if err != nil {
		return
	}
}
