package gate

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func checkJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("%w: JSON token: %w", ErrReport, err)
	}

	delimiter, structured := token.(json.Delim)
	if !structured {
		return nil
	}

	if delimiter == '{' {
		return checkJSONObject(decoder)
	}

	if delimiter != '[' {
		return fmt.Errorf("%w: unexpected delimiter", ErrReport)
	}

	for decoder.More() {
		err = checkJSONValue(decoder)
		if err != nil {
			return err
		}
	}

	return checkJSONClosing(decoder, ']')
}

func checkJSONObject(decoder *json.Decoder) error {
	seen := make([]string, 0)

	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("%w: JSON key: %w", ErrReport, err)
		}

		key, valid := token.(string)
		if !valid || slices.ContainsFunc(seen, func(previous string) bool {
			return strings.EqualFold(previous, key)
		}) {
			return fmt.Errorf("%w: invalid or duplicate JSON key", ErrReport)
		}

		seen = append(seen, key)

		err = checkJSONValue(decoder)
		if err != nil {
			return err
		}
	}

	return checkJSONClosing(decoder, '}')
}

func checkJSONClosing(decoder *json.Decoder, expected json.Delim) error {
	closing, err := decoder.Token()
	if err != nil || closing != expected {
		return fmt.Errorf("%w: invalid JSON closing", ErrReport)
	}

	return nil
}
