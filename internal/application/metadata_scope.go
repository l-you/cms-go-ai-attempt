package application

import (
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type metadataSubject uint8

const (
	authorMetadataSubject       metadataSubject = 1
	tagMetadataSubject          metadataSubject = 2
	externalLinkMetadataSubject metadataSubject = 3
	postMetadataSubject         metadataSubject = 4
	mediaMetadataSubject        metadataSubject = 5
)

type metadataReadScope struct {
	subject metadataSubject
	id      identifier.ID
	locale  locale.Code
}

func (scope metadataReadScope) valid() bool {
	canonical, _ := locale.Parse(string(scope.locale))

	return metadataHistoryFormat(scope.subject) != "" &&
		scope.id.IsV7() && scope.locale == canonical
}
