package graphql

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
)

func operationErrorCode(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "REQUEST_TIMEOUT"
	case errors.Is(err, context.Canceled):
		return "REQUEST_CANCELED"
	case errors.Is(err, application.ErrMediaDownloadUnavailable):
		return "MEDIA_UNAVAILABLE"
	case errors.Is(err, application.ErrAuthenticationUnavailable):
		return "AUTH_UNAVAILABLE"
	case errors.Is(err, authentication.ErrSessionQuota), errors.Is(err, errJobQuota):
		return "RATE_LIMITED"
	case errors.Is(err, application.ErrInvalidAuthorHistoryPage), errors.Is(err, application.ErrInvalidAuthorListPage),
		errors.Is(err, application.ErrInvalidTagListPage), errors.Is(err, application.ErrInvalidMediaListPage),
		errors.Is(err, application.ErrInvalidTagHistoryPage),
		errors.Is(err, application.ErrInvalidExternalLinkHistoryPage),
		errors.Is(err, application.ErrInvalidPostHistoryRequest), errors.Is(err, application.ErrInvalidMediaHistoryPage),
		errors.Is(err, application.ErrInvalidExternalLinkListPage), errors.Is(err, application.ErrInvalidPostIndexPage):
		return codeBadRequest
	case errors.Is(err, application.ErrUnauthenticated):
		return "UNAUTHENTICATED"
	case errors.Is(err, application.ErrForbidden):
		return "FORBIDDEN"
	default:
		return ""
	}
}
