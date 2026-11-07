package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PublicTag contains the stable identifier and one exact localized display title.
type PublicTag struct {
	ID          identifier.ID
	Identifier  content.TagIdentifier
	Translation content.TagTranslation
}

// PublicTagStore reads one live tag and its exact enabled locale in a single snapshot.
type PublicTagStore interface {
	FindPublicTag(ctx context.Context, name content.TagIdentifier, code locale.Code) (PublicTag, bool, error)
}

// ErrInvalidPublicTagSelector identifies an invalid exact identifier or locale.
var ErrInvalidPublicTagSelector = errors.New("invalid public tag selector")

// PublicTags owns public tag selection without case folding or locale fallback.
type PublicTags struct{ store PublicTagStore }

// NewPublicTags binds public tag lookup to its bounded read port.
func NewPublicTags(store PublicTagStore) *PublicTags { return &PublicTags{store: store} }

// ByIdentifier distinguishes a missing eligible translation from a storage failure.
func (service *PublicTags) ByIdentifier(
	ctx context.Context, name string, code locale.Code,
) (PublicTag, bool, error) {
	value, err := content.NewTagIdentifier(name)
	if err != nil {
		return PublicTag{}, false, errors.Join(ErrInvalidPublicTagSelector, err)
	}

	_, err = locale.Parse(string(code))
	if err != nil {
		return PublicTag{}, false, errors.Join(ErrInvalidPublicTagSelector, err)
	}

	tag, found, err := service.store.FindPublicTag(ctx, value, code)
	if err != nil {
		return PublicTag{}, false, fmt.Errorf("find public tag: %w", err)
	}

	return tag, found, nil
}
