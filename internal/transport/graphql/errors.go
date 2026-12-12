package graphql

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/errcode"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

type internalFaultError struct{}

func (internalFaultError) Error() string { return "internal server error" }

func recoverError(_ context.Context, _ any) error { return internalFaultError{} }

func requestID(ctx context.Context) string {
	return requestmeta.ID(ctx)
}

func presentError(logger *slog.Logger) gql.ErrorPresenterFunc {
	return func(ctx context.Context, err error) *gqlerror.Error {
		code := safeErrorCode(ctx, err)
		if code == codeInternal {
			logger.ErrorContext(ctx, "graphql.internal_error", "request_id", requestID(ctx))
		}

		result := protocolError(code)
		result.Path = gql.GetPath(ctx)
		result.Extensions["requestId"] = requestID(ctx)

		return result
	}
}

func safeErrorCode(ctx context.Context, err error) string {
	operationCode := operationErrorCode(err)
	if operationCode != "" {
		return operationCode
	}

	graphError, ok := errors.AsType[*gqlerror.Error](err)
	if !ok {
		return codeInternal
	}

	if inputCoercionError(ctx, graphError) {
		return codeBadRequest
	}

	code, _ := graphError.Extensions["code"].(string)

	budget, _ := graphError.Extensions["rejectionCode"].(string)
	if budget == codeQueryLimit || budget == codeComplexityLimit {
		return budget
	}

	switch code {
	case errcode.ParseFailed, errcode.ValidationFailed:
		return codeBadRequest
	case codeQueryLimit, codeComplexityLimit:
		return code
	case "COMPLEXITY_LIMIT_EXCEEDED":
		return codeComplexityLimit
	default:
		return codeInternal
	}
}

func protocolError(code string) *gqlerror.Error {
	result := gqlerror.Errorf("request rejected")
	errcode.Set(result, code)

	return result
}

func budgetError(code string) *gqlerror.Error {
	result := protocolError(errcode.ValidationFailed)
	result.Extensions["rejectionCode"] = code

	return result
}

type clientErrorMetadata struct {
	Code      string `json:"code"`
	RequestID string `json:"requestId"`
}

type clientErrorDetail struct {
	Message    string              `json:"message"`
	Extensions clientErrorMetadata `json:"extensions"`
}

type clientErrorEnvelope struct {
	Errors []clientErrorDetail `json:"errors"`
}

func (handler *Handler) reject(writer http.ResponseWriter, request *http.Request, code string, status int) {
	writer.Header().Set("Content-Type", "application/graphql-response+json")
	writer.WriteHeader(status)

	envelope := clientErrorEnvelope{Errors: []clientErrorDetail{{
		Message: "request rejected", Extensions: clientErrorMetadata{Code: code, RequestID: requestID(request.Context())},
	}}}

	err := json.NewEncoder(writer).Encode(envelope)
	if err != nil {
		handler.options.Logger.DebugContext(request.Context(), "graphql.response_write_failed", "request_id",
			requestID(request.Context()))
	}
}

func inputCoercionError(ctx context.Context, failure *gqlerror.Error) bool {
	field := gql.GetFieldContext(ctx)
	if field == nil || field.Args != nil {
		return false
	}

	path := failure.Path
	if len(path) < 3 || path[0] != ast.PathName(field.Field.Alias) {
		return false
	}

	switch field.Object {
	case "Mutation":
		return path[1] == ast.PathName("input") && knownMutationInputPath(field.Field.Name, path[2:])
	case "Query":
		return tagReadInputPath(field.Field.Name, path[1:])
	default:
		return false
	}
}

func knownMutationInputPath(name string, path ast.Path) bool {
	switch name {
	case tagIdentifierMutation, tagTitleMutation, tagLocaleMutation, tagSharedRestoreMutation,
		tagTranslationRestoreMutation, tagRetireMutation:
		return tagWriteInputPath(name, path)
	case "editExternalLinkTarget", "editExternalLinkTitle", "addExternalLinkLocale", "retireExternalLink":
		return externalLinkWriteInputPath(path)
	case "restoreExternalLink":
		return externalLinkRestoreInputPath(path)
	case "createPost":
		return postCreationInputPath(path)
	case "savePostSharedDraft":
		return postSharedDraftInputPath(path)
	case "addAuthorTranslation":
		return addTranslationInputPath(path)
	case "editAuthorTranslation", "restoreAuthorTranslation":
		return translationInputPath(name, path)
	case "editAuthorShared", "restoreAuthorShared", "retireAuthor":
		return sharedAuthorInputPath(name, path)
	}

	input, _ := path[0].(ast.PathName)

	return len(path) == 1 && slices.Contains(ownerCommandInputFields(name), input)
}

func postSharedDraftInputPath(path ast.Path) bool {
	switch path[0] {
	case ast.PathName("authorIds"), ast.PathName("tagIds"):
		return postCreationInputPath(path)
	case ast.PathName("commandId"), ast.PathName("postId"),
		ast.PathName("expectedRevisionId"), ast.PathName("attachmentId"):
		return len(path) == 1
	default:
		return false
	}
}

func postCreationInputPath(path ast.Path) bool {
	const indexedFieldDepth = 2

	switch path[0] {
	case ast.PathName("authorIds"), ast.PathName("tagIds"):
		if len(path) == indexedFieldDepth {
			_, indexed := path[1].(ast.PathIndex)

			return indexed
		}

		return len(path) == 1
	case ast.PathName("commandId"), ast.PathName("locale"), ast.PathName("title"),
		ast.PathName("markdown"), ast.PathName("slug"), ast.PathName("attachmentId"),
		ast.PathName("seoTitle"), ast.PathName("seoDescription"), ast.PathName("seoMediaId"):
		return len(path) == 1
	default:
		return false
	}
}

func addTranslationInputPath(path ast.Path) bool {
	if len(path) != 1 {
		return false
	}

	switch path[0] {
	case ast.PathName("commandId"), ast.PathName("authorId"), ast.PathName("locale"),
		ast.PathName("name"), ast.PathName("bio"):
		return true
	default:
		return false
	}
}

func translationInputPath(name string, path ast.Path) bool {
	if len(path) == 2 && path[0] == ast.PathName("target") {
		switch path[1] {
		case ast.PathName("authorId"), ast.PathName("locale"), ast.PathName("expectedRevisionId"),
			ast.PathName("expectedVersion"):
			return true
		default:
			return false
		}
	}

	if len(path) != 1 {
		return false
	}

	switch path[0] {
	case ast.PathName("commandId"), ast.PathName("target"):
		return true
	case ast.PathName("sourceRevisionId"):
		return name == "restoreAuthorTranslation"
	case ast.PathName("name"), ast.PathName("bio"):
		return name == "editAuthorTranslation"
	default:
		return false
	}
}

func sharedAuthorInputPath(name string, path ast.Path) bool {
	if len(path) == 2 && path[0] == ast.PathName("target") {
		switch path[1] {
		case ast.PathName("authorId"), ast.PathName("expectedRevisionId"), ast.PathName("expectedVersion"):
			return true
		default:
			return false
		}
	}

	if len(path) != 1 {
		return false
	}

	switch path[0] {
	case ast.PathName("commandId"), ast.PathName("target"):
		return true
	case ast.PathName("sourceRevisionId"):
		return name == "restoreAuthorShared"
	case ast.PathName("userId"), ast.PathName("avatarId"), ast.PathName("slug"):
		return name == "editAuthorShared"
	default:
		return false
	}
}

func ownerCommandInputFields(name string) []ast.PathName {
	const (
		commandID   ast.PathName = "commandId"
		localeField ast.PathName = "locale"
		titleField  ast.PathName = "title"
	)

	switch name {
	case "provisionIdentity":
		return []ast.PathName{commandID, "email", "role"}
	case "disableUser":
		return []ast.PathName{commandID, "userId"}
	case "changeUserRole":
		return []ast.PathName{commandID, "userId", "role"}
	case "createExternalLink":
		return []ast.PathName{commandID, "targetUrl", localeField, titleField}
	case "createMediaUpload", "finalizeMediaUpload":
		return mediaUploadInputFields(name)
	case "createTag":
		return []ast.PathName{commandID, "identifier", localeField, titleField}
	case "publishPost":
		return []ast.PathName{commandID, "postId", localeField, "expectedSharedRevisionId",
			"expectedLocaleRevisionId", "mode"}
	case "savePostTranslationDraft":
		return []ast.PathName{commandID, "postId", "expectedRevisionId", localeField, titleField, "markdown", "slug",
			"saveKind", "seoTitle", "seoDescription", "seoMediaId"}
	default:
		return nil
	}
}

func mediaUploadInputFields(name string) []ast.PathName {
	if name == "finalizeMediaUpload" {
		return []ast.PathName{"commandId"}
	}

	return []ast.PathName{"commandId", "filename", "contentType", "byteLength", "checksumSha256", "initialText"}
}
