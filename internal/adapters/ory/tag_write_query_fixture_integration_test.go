//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

const tagNoopCommandID = "880052ae-d32c-4b56-b82d-0dc71108091b"

const tagSharedRestoreCommandID = "880052ae-d32c-4b56-b82d-0dc71108091a"

const nativeTagWriteSelection = `{
    __typename
    ... on TagWriteAccepted { tagId locale head { revisionId version } retired }
    ... on TagWriteInvalidInput { field }
    ... on TagWriteRejected { code }
    ... on TagWriteStale { current { revisionId version } retired }
    ... on CommandConflict { conflictCode:code }
}`

type nativeTagWriteReceipt struct {
	TagID   string  `json:"tagId"`
	Locale  *string `json:"locale"`
	Retired bool    `json:"retired"`
	Head    struct {
		RevisionID string `json:"revisionId"`
		Version    string `json:"version"`
	} `json:"head"`
}

func nativeTagMutation(name, input string) string {
	return "mutation { result:" + name + "(input:" + input + ") " + nativeTagWriteSelection + "}"
}

func nativeTagTarget(tagID, revisionID, version, code string) string {
	selection := fmt.Sprintf(`tagId:%q,expectedRevisionId:%q,expectedVersion:%q`, tagID, revisionID, version)
	if code != "" {
		selection += ",locale:" + code
	}

	return "{" + selection + "}"
}

func readNativeTagWrite(t *testing.T, reply fixtureReply) nativeTagWriteReceipt {
	t.Helper()

	var envelope struct {
		Data struct {
			Result nativeTagWriteReceipt `json:"result"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	require.NotEmpty(t, envelope.Data.Result.TagID)
	require.NotEmpty(t, envelope.Data.Result.Head.RevisionID)
	require.NotEmpty(t, envelope.Data.Result.Head.Version)

	return envelope.Data.Result
}
