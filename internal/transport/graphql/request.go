package graphql

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/RevoTale/cms-go/internal/config"
)

func transportRejection(request *http.Request) (string, int) {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return "UNSUPPORTED_MEDIA_TYPE", http.StatusUnsupportedMediaType
	}

	if request.Header.Get("Upgrade") != "" {
		return codeBadRequest, http.StatusBadRequest
	}

	return "", 0
}

func boundedBody(request *http.Request, maximum int) ([]byte, string) {
	if request.ContentLength > int64(maximum) {
		return nil, codeBodyTooLarge
	}

	if request.Body == nil {
		return nil, codeBadRequest
	}

	body, readErr := io.ReadAll(io.LimitReader(request.Body, int64(maximum)+1))

	closeErr := request.Body.Close()

	if len(body) > maximum {
		return nil, codeBodyTooLarge
	}

	if readErr != nil || closeErr != nil {
		return nil, codeBadRequest
	}

	return body, ""
}

func requestBudget(body []byte, limits config.Limits) string {
	envelope, valid := decodeEnvelope(body)
	if !valid || strings.TrimSpace(envelope.Query) == "" {
		return codeBadRequest
	}

	code := variableBudget(envelope.Variables, limits.VariableDepth)
	if code != "" {
		return code
	}

	return syntaxBudget(envelope.Query, limits.Depth+limits.VariableDepth)
}

func variableBudget(raw json.RawMessage, maximum int) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}

	if raw[0] != '{' {
		return codeBadRequest
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	depth := 0

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return ""
		}

		if err != nil {
			return codeBadRequest
		}

		delimiter, ok := token.(json.Delim)
		if ok {
			depth += jsonDepthChange(delimiter)
		}

		if depth > maximum {
			return "VARIABLE_DEPTH_LIMIT"
		}
	}
}

func jsonDepthChange(delimiter json.Delim) int {
	switch delimiter {
	case '{', '[':
		return 1
	case '}', ']':
		return -1
	default:
		return 0
	}
}
