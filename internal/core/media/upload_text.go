package media

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrUploadInitialText identifies an invalid localized upload declaration.
var ErrUploadInitialText = errors.New("invalid initial media upload text")

// WithInitialText binds required locale text to the original upload declaration.
func (metadata UploadMetadata) WithInitialText(code locale.Code, text LocalizedText) (UploadMetadata, error) {
	_, err := locale.Parse(string(code))
	if err != nil || !metadata.Valid() || text.Alt() == "" {
		return UploadMetadata{}, ErrUploadInitialText
	}

	metadata.initialLocale, metadata.initialText = code, text

	return metadata, nil
}

// InitialText returns the locale and associated text, or a zero locale for older declarations.
func (metadata UploadMetadata) InitialText() (locale.Code, LocalizedText) {
	return metadata.initialLocale, metadata.initialText
}

func (metadata UploadMetadata) localizedFingerprint(base [sha256.Size]byte) [sha256.Size]byte {
	encoded := append([]byte("cms.media.upload.localized/v1\x00"), base[:]...)
	encoded = appendUploadTextField(encoded, string(metadata.initialLocale), true)
	encoded = appendUploadTextField(encoded, metadata.initialText.Alt(), true)
	description, hasDescription := metadata.initialText.Description()
	encoded = appendUploadTextField(encoded, description, hasDescription)
	caption, hasCaption := metadata.initialText.Caption()
	encoded = appendUploadTextField(encoded, caption, hasCaption)

	return sha256.Sum256(encoded)
}

func appendUploadTextField(encoded []byte, value string, present bool) []byte {
	if !present {
		return binary.AppendVarint(encoded, -1)
	}

	return append(binary.AppendVarint(encoded, int64(len(value))), value...)
}
