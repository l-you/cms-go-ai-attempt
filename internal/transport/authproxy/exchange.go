package authproxy

import (
	"context"
	"net/http"
)

func (gateway *Handler) exchange(ctx context.Context, request *http.Request) (gatewayReply, int) {
	var empty gatewayReply

	upstream, status := gateway.providerRequest(ctx, request)
	if status != 0 {
		return empty, status
	}

	response, err := gateway.client.Do(upstream)
	if err != nil {
		return empty, http.StatusBadGateway
	}

	reply, replyErr := gateway.readReply(response)

	closeErr := response.Body.Close()
	if replyErr != nil || closeErr != nil || ctx.Err() != nil {
		return empty, http.StatusBadGateway
	}

	return reply, 0
}
