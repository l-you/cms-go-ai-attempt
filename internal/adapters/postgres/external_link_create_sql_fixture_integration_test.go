//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const externalLinkSQLTitle = "  Назва 🌍  "

func externalLinkCreateSQLParams(t *testing.T, target string) sqlgen.CreateExternalLinkWithInitialTranslationParams {
	t.Helper()

	var actor pgtype.UUID

	require.NoError(t, actor.Scan(acceptanceActorID))

	return sqlgen.CreateExternalLinkWithInitialTranslationParams{
		ChangeID: newAuthorSQLID(t), ActorID: actor, CommandID: newAuthorSQLID(t),
		ExternalLinkID: newAuthorSQLID(t), TargetUrl: target, GlobalRevisionID: newAuthorSQLID(t),
		Locale: string(locale.Ukrainian), Title: externalLinkSQLTitle, LocaleRevisionID: newAuthorSQLID(t),
	}
}

func externalLinkSQLFingerprint(
	t *testing.T, params sqlgen.CreateExternalLinkWithInitialTranslationParams,
) [32]byte {
	t.Helper()

	commandID, err := identifier.FromBytes(params.CommandID.Bytes)
	require.NoError(t, err)
	target, err := content.NewExternalLinkTarget(params.TargetUrl)
	require.NoError(t, err)
	title, err := content.NewExternalLinkTranslation(locale.Code(params.Locale), params.Title)
	require.NoError(t, err)
	command, err := content.NewExternalLinkCreation(commandID, target, title)
	require.NoError(t, err)
	hash, err := command.Fingerprint()
	require.NoError(t, err)

	return hash
}

func writeExternalLinkSQLBundle(
	t *testing.T, transaction pgx.Tx, params sqlgen.CreateExternalLinkWithInitialTranslationParams, audit bool,
) sqlgen.CreateExternalLinkWithInitialTranslationRow {
	t.Helper()

	queries := sqlgen.New(transaction)
	hash := externalLinkSQLFingerprint(t, params)
	err := queries.ClaimExternalLinkCreation(t.Context(), sqlgen.ClaimExternalLinkCreationParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: hash[:],
	})
	require.NoError(t, err)
	_, err = queries.ReadExternalLinkCreationReceipt(t.Context(), sqlgen.ReadExternalLinkCreationReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID,
	})
	require.ErrorIs(t, err, pgx.ErrNoRows)

	created, err := queries.CreateExternalLinkWithInitialTranslation(t.Context(), params)
	require.NoError(t, err)

	if audit {
		err = queries.InsertExternalLinkCreationAudit(t.Context(), sqlgen.InsertExternalLinkCreationAuditParams{
			AuditID: newAuthorSQLID(t), ActorID: params.ActorID, ExternalLinkID: created.ExternalLinkID,
			CommandID: params.CommandID, RequestID: "external-link-sql",
		})
		require.NoError(t, err)
	}

	complete := sqlgen.CompleteExternalLinkCreationParams{
		ActorID: params.ActorID, CommandID: params.CommandID, ExternalLinkID: created.ExternalLinkID,
		GlobalRevisionID: created.GlobalRevisionID, LocaleRevisionID: created.LocaleRevisionID,
	}
	count, err := queries.CompleteExternalLinkCreation(t.Context(), complete)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	count, err = queries.CompleteExternalLinkCreation(t.Context(), complete)
	require.NoError(t, err)
	require.Zero(t, count)

	return created
}
