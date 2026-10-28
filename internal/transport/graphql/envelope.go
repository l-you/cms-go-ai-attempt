package graphql

import (
	"bytes"
	"encoding/json"
	"io"
)

type requestEnvelope struct {
	Query         string          `json:"query"`
	OperationName string          `json:"operationName"`
	Variables     json.RawMessage `json:"variables"`
	Extensions    json.RawMessage `json:"extensions"`
}

func decodeEnvelope(body []byte) (requestEnvelope, bool) {
	var envelope requestEnvelope

	decoder := json.NewDecoder(bytes.NewReader(body))
	if !consumeDelimiter(decoder, '{') {
		return envelope, false
	}

	if !decodeEnvelopeFields(decoder, &envelope) || !consumeDelimiter(decoder, '}') {
		return envelope, false
	}

	var trailing json.RawMessage

	err := decoder.Decode(&trailing)

	return envelope, err == io.EOF
}

func consumeDelimiter(decoder *json.Decoder, wanted json.Delim) bool {
	token, err := decoder.Token()
	delimiter, valid := token.(json.Delim)

	return err == nil && valid && delimiter == wanted
}

func decodeEnvelopeFields(decoder *json.Decoder, envelope *requestEnvelope) bool {
	const maximumFields = 4

	seen := make(map[string]bool, maximumFields)

	for decoder.More() {
		token, err := decoder.Token()

		key, valid := token.(string)
		if err != nil || !valid || seen[key] || !decodeEnvelopeField(decoder, envelope, key) {
			return false
		}

		seen[key] = true
	}

	return true
}

func decodeEnvelopeField(decoder *json.Decoder, envelope *requestEnvelope, key string) bool {
	switch key {
	case "query":
		return decoder.Decode(&envelope.Query) == nil
	case "operationName":
		return decoder.Decode(&envelope.OperationName) == nil
	case "variables":
		return decoder.Decode(&envelope.Variables) == nil
	case "extensions":
		return decoder.Decode(&envelope.Extensions) == nil
	default:
		return false
	}
}
