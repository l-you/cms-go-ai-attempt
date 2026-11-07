package content

import (
	"strconv"
	"strings"
)

func canonicalExternalLinkComponent(value string) (string, bool) {
	const (
		hexAlphabet = "0123456789ABCDEF"
		escapeBytes = 3
		lowBits     = 4
		lowMask     = 15
	)

	result := make([]byte, 0, len(value))

	for index := 0; index < len(value); index++ {
		character := value[index]
		if character == '%' {
			if len(value)-index < escapeBytes {
				return "", false
			}

			decoded, err := strconv.ParseUint(value[index+1:index+escapeBytes], 16, 8)
			if err != nil {
				return "", false
			}

			character = byte(decoded)
			index += escapeBytes - 1

			if externalLinkUnreserved(character) {
				result = append(result, character)

				continue
			}

			result = append(result, '%', hexAlphabet[character>>lowBits], hexAlphabet[character&lowMask])

			continue
		}

		if externalLinkUnreserved(character) || strings.ContainsRune("!$&'()*+,;=:@/?", rune(character)) {
			result = append(result, character)

			continue
		}

		result = append(result, '%', hexAlphabet[character>>lowBits], hexAlphabet[character&lowMask])
	}

	return string(result), true
}

func externalLinkUnreserved(character byte) bool {
	return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
		character >= '0' && character <= '9' || strings.ContainsRune("-._~", rune(character))
}
