package graphql

// Protocol error codes are stable external strings, never internal persisted state.
const (
	codeBadRequest      = "BAD_REQUEST"
	codeInternal        = "INTERNAL_ERROR"
	codeQueryLimit      = "QUERY_LIMIT"
	codeComplexityLimit = "COMPLEXITY_LIMIT"
	codeBodyTooLarge    = "BODY_TOO_LARGE"
)
