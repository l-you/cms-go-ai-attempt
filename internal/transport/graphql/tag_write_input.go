package graphql

import (
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func parseTagSharedTarget(command [16]byte, input *model.TagSharedTarget) (
	identifier.ID, content.TagWriteTarget, model.TagWriteInputField,
) {
	var absent content.TagWriteTarget

	if input == nil {
		return identifier.ID{}, absent, model.TagWriteInputFieldTagID
	}

	return parseTagTarget(command, input.TagID, input.ExpectedRevisionID, input.ExpectedVersion, "")
}

func parseTagTranslationTarget(command [16]byte, input *model.TagTranslationTarget) (
	identifier.ID, content.TagWriteTarget, model.TagWriteInputField,
) {
	var absent content.TagWriteTarget

	if input == nil {
		return identifier.ID{}, absent, model.TagWriteInputFieldTagID
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return identifier.ID{}, absent, model.TagWriteInputFieldLocale
	}

	return parseTagTarget(command, input.TagID, input.ExpectedRevisionID, input.ExpectedVersion, code)
}

func parseTagTarget(command, tag, head [16]byte, version string, code locale.Code) (
	identifier.ID, content.TagWriteTarget, model.TagWriteInputField,
) {
	var absent content.TagWriteTarget

	commandID, err := identifier.FromBytes(command)
	if err != nil {
		return identifier.ID{}, absent, model.TagWriteInputFieldCommandID
	}

	tagID, valid := parseAuthorRevisionID(tag)
	if !valid {
		return commandID, absent, model.TagWriteInputFieldTagID
	}

	revisionID, valid := parseAuthorRevisionID(head)
	if !valid {
		return commandID, absent, model.TagWriteInputFieldExpectedRevisionID
	}

	expected, valid := parseAuthorExpectedVersion(version)
	if !valid {
		return commandID, absent, model.TagWriteInputFieldExpectedVersion
	}

	return commandID, content.TagWriteTarget{
		TagID: tagID, Locale: code, ExpectedRevisionID: revisionID, ExpectedVersion: expected,
	}, ""
}

func parseTagIdentifier(value string) (content.TagIdentifier, bool) {
	name, err := content.NewTagIdentifier(value)

	return name, err == nil
}

func parseTagText(code locale.Code, title string) (content.TagTranslation, bool) {
	text, err := content.NewTagTranslation(code, title)

	return text, err == nil
}

func parseTagCommandID(raw [16]byte) (identifier.ID, bool) {
	id, err := identifier.FromBytes(raw)

	return id, err == nil
}
