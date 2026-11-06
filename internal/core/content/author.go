package content

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const authorNameMaxScalars = 32

var (
	errAuthorSlug = errors.New("invalid author slug")
	// ErrAuthorUser identifies an invalid linked CMS user.
	ErrAuthorUser = errors.New("invalid author user ID")
	// ErrAuthorAvatar identifies an invalid avatar ID.
	ErrAuthorAvatar = errors.New("invalid author avatar ID")
	errAuthorName   = errors.New("invalid author name")
	// ErrAuthorBiography identifies invalid optional localized biography text.
	ErrAuthorBiography = errors.New("invalid author biography")
)

// AuthorProfile contains the shared editable fields for an author and its revisions.
type AuthorProfile struct {
	slug     string
	userID   identifier.ID
	avatarID identifier.ID
}

// NewAuthorProfile normalizes an explicit slug and accepts only local CMS identifiers.
func NewAuthorProfile(slug string, userID, avatarID identifier.ID) (AuthorProfile, error) {
	normalized, err := NormalizeAuthorSlug(slug)
	if err != nil {
		return AuthorProfile{}, err
	}

	if !userID.IsV7() {
		return AuthorProfile{}, ErrAuthorUser
	}

	if avatarID != (identifier.ID{}) && !avatarID.IsV7() {
		return AuthorProfile{}, ErrAuthorAvatar
	}

	return AuthorProfile{slug: normalized, userID: userID, avatarID: avatarID}, nil
}

// Slug returns the canonical locale-independent slug.
func (profile AuthorProfile) Slug() string { return profile.slug }

// UserID identifies the required linked CMS user.
func (profile AuthorProfile) UserID() identifier.ID { return profile.userID }

// AvatarID identifies the linked media, or returns a zero ID when absent.
func (profile AuthorProfile) AvatarID() identifier.ID { return profile.avatarID }

// AuthorTranslation contains only the editable fields for an exact locale and its revisions.
type AuthorTranslation struct {
	code   locale.Code
	name   string
	bio    string
	hasBio bool
}

// NewAuthorTranslation validates localized content and copies the optional biography.
func NewAuthorTranslation(code locale.Code, name string, bio *string) (AuthorTranslation, error) {
	_, err := locale.Parse(string(code))
	if err != nil {
		return AuthorTranslation{}, fmt.Errorf("author locale: %w", err)
	}

	if !validAuthorText(name) || strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > authorNameMaxScalars {
		return AuthorTranslation{}, errAuthorName
	}

	translation := AuthorTranslation{code: code, name: name, bio: "", hasBio: bio != nil}

	if bio != nil {
		if !validAuthorText(*bio) {
			return AuthorTranslation{}, ErrAuthorBiography
		}

		translation.bio = *bio
	}

	return translation, nil
}

// Locale identifies the translation's exact locale.
func (translation AuthorTranslation) Locale() locale.Code { return translation.code }

// Name returns the localized name without rewriting valid input.
func (translation AuthorTranslation) Name() string { return translation.name }

// Bio returns the localized biography and whether it is present.
func (translation AuthorTranslation) Bio() (string, bool) { return translation.bio, translation.hasBio }

// NormalizeAuthorSlug applies the legacy slug format shared by author creation and lookup.
func NormalizeAuthorSlug(value string) (string, error) {
	if !validAuthorText(value) {
		return "", errAuthorSlug
	}

	normalized := strings.Map(authorSlugCharacter, value)
	if normalized == "" {
		return "", errAuthorSlug
	}

	return normalized, nil
}

func validAuthorText(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}

func authorSlugCharacter(character rune) rune {
	switch {
	case character == ' ':
		return '-'
	case character >= 'A' && character <= 'Z':
		return character + ('a' - 'A')
	case character >= 'a' && character <= 'z', character >= '0' && character <= '9':
		return character
	case character == '-', character == '_':
		return character
	default:
		return -1
	}
}
