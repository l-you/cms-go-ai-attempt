package authproxy

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
)

var errProviderReply = errors.New("invalid auth gateway provider reply")

type gatewayReply struct {
	status   int
	body     []byte
	location string
	cookies  []*http.Cookie
}

func (gateway *Handler) readReply(response *http.Response) (gatewayReply, error) {
	body, err := io.ReadAll(io.LimitReader(response.Body, maximumReplyBytes+1))
	if err != nil || len(body) > maximumReplyBytes || response.StatusCode >= http.StatusInternalServerError {
		return gatewayReply{}, errProviderReply
	}

	cookies, err := gateway.responseCookies(response)
	if err != nil {
		return gatewayReply{}, errProviderReply
	}

	return gateway.protocolReply(response, body, cookies)
}

func (gateway *Handler) protocolReply(
	response *http.Response, body []byte, cookies []*http.Cookie,
) (gatewayReply, error) {
	location := response.Header.Get("Location")
	if response.StatusCode >= http.StatusMultipleChoices && response.StatusCode < http.StatusBadRequest {
		if !gateway.allowedLocation(location) {
			return gatewayReply{}, errProviderReply
		}

		return gatewayReply{status: response.StatusCode, body: nil, location: location, cookies: cookies}, nil
	}

	if location != "" {
		return gatewayReply{}, errProviderReply
	}

	if response.StatusCode == http.StatusNoContent && len(body) == 0 {
		return gatewayReply{status: response.StatusCode, body: nil, location: "", cookies: cookies}, nil
	}

	if !validGatewayJSON(response.Header.Get("Content-Type"), body) {
		return gatewayReply{}, errProviderReply
	}

	return gatewayReply{status: response.StatusCode, body: body, location: "", cookies: cookies}, nil
}

func validGatewayJSON(contentType string, body []byte) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)

	return err == nil && mediaType == "application/json" && json.Valid(body)
}

func (gateway *Handler) responseCookies(response *http.Response) ([]*http.Cookie, error) {
	headers := response.Header.Values("Set-Cookie")
	cookies := make([]*http.Cookie, 0, len(headers))

	for _, value := range headers {
		cookie, err := http.ParseSetCookie(value)
		if err != nil || !gateway.validResponseCookie(cookie) {
			return nil, errProviderReply
		}

		cookies = append(cookies, cookie)
	}

	return cookies, nil
}

func (gateway *Handler) validResponseCookie(cookie *http.Cookie) bool {
	if !gateway.allowedCookie(cookie.Name) || cookie.Path != "/" || !cookie.Secure || !cookie.HttpOnly ||
		cookie.SameSite != http.SameSiteLaxMode {
		return false
	}

	domain := strings.TrimPrefix(cookie.Domain, ".")

	return domain == "" || strings.EqualFold(domain, gateway.public.Hostname())
}

func (gateway *Handler) allowedLocation(value string) bool {
	destination, err := url.Parse(value)
	if err != nil || value == "" {
		return false
	}

	if !gateway.validRedirectReference(destination) || !canonicalRedirectPath(destination.Path) {
		return false
	}

	if destination.Path == "/admin" || strings.HasPrefix(destination.Path, "/admin/") {
		return true
	}

	_, allowed := Classify(http.MethodGet, destination.Path)

	return allowed
}

func (gateway *Handler) validRedirectReference(destination *url.URL) bool {
	if destination.User != nil || destination.Opaque != "" || destination.RawPath != "" || destination.Fragment != "" {
		return false
	}

	_, queryErr := url.ParseQuery(destination.RawQuery)
	if queryErr != nil {
		return false
	}

	if destination.Host == "" {
		return !destination.IsAbs()
	}

	return destination.Scheme == gateway.public.Scheme && destination.Host == gateway.public.Host
}

func canonicalRedirectPath(target string) bool {
	return strings.HasPrefix(target, "/") && !strings.Contains(target, "\\") &&
		path.Clean(target) == strings.TrimSuffix(target, "/")
}
