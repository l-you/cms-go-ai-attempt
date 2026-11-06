//go:build integration

package postgres_test

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

type authorTranslationBundle uint8

const (
	translationEditBundle authorTranslationBundle = iota + 1
	translationRestoreBundle
	translationMissingAudit
	translationWrongAudit
	translationStaleProjection
	translationWrongSnapshot
	translationDisabledLocale
	translationDisabledStaleProjection
)

func TestAuthorTranslationCommandAcceptanceSchema(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name     string
		bundle   authorTranslationBundle
		accepted bool
	}{
		{"edit", translationEditBundle, true},
		{"restore", translationRestoreBundle, true},
		{"missing localized audit", translationMissingAudit, false},
		{"wrong audit action", translationWrongAudit, false},
		{"stale search document", translationStaleProjection, false},
		{"wrong accepted snapshot", translationWrongSnapshot, false},
		{"disabled locale removes document", translationDisabledLocale, true},
		{"disabled locale keeps document", translationDisabledStaleProjection, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database, initial := createAuthorForTranslationAcceptance(t)
			command, err := commitAuthorTranslationBundle(t, database, initial, scenario.bundle)

			if scenario.accepted {
				require.NoError(t, err)
				assertAuthorTranslationReceipt(t, database, command)
			} else {
				requireJobSQLState(t, err, "23514")
			}

			assertAuthorTranslationBundleState(t, database, scenario.accepted, scenario.bundle)
		})
	}
}

func createAuthorForTranslationAcceptance(
	t *testing.T,
) (acceptanceDatabaseFixture, sqlgen.CreateAuthorWithInitialTranslationParams) {
	t.Helper()

	return createAuthorForTranslationAcceptanceAt(t, acceptanceAllMigrations)
}

func createAuthorForTranslationAcceptanceAt(
	t *testing.T, mode acceptanceMigrationMode,
) (acceptanceDatabaseFixture, sqlgen.CreateAuthorWithInitialTranslationParams) {
	t.Helper()

	database := newAcceptanceDatabaseFixtureAt(t, mode)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	initial := authorCreateSQLParams(t)
	initial.Locale = "uk-UA"
	queries := sqlgen.New(database.connection)
	_, err = queries.CreateAuthorWithInitialTranslation(t.Context(), initial)
	require.NoError(t, err)
	refreshAuthorSchemaProjection(t, queries, initial)

	return database, initial
}

func commitAuthorTranslationBundle(
	t *testing.T, database acceptanceDatabaseFixture,
	initial sqlgen.CreateAuthorWithInitialTranslationParams, scenario authorTranslationBundle,
) (sqlgen.SaveAuthorTranslationRevisionParams, error) {
	t.Helper()

	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	command := writeAuthorTranslationBundle(t, transaction, initial, scenario)

	err = transaction.Commit(t.Context())
	if err != nil {
		return command, fmt.Errorf("commit localized author fixture: %w", err)
	}

	return command, nil
}

func writeAuthorTranslationBundle(
	t *testing.T, transaction pgx.Tx, initial sqlgen.CreateAuthorWithInitialTranslationParams,
	scenario authorTranslationBundle,
) sqlgen.SaveAuthorTranslationRevisionParams {
	t.Helper()

	edit := authorTranslationSQLParams(t, initial, 1)
	digest := sha256.Sum256([]byte("author translation acceptance fixture"))
	queries := sqlgen.New(transaction)
	err := queries.ClaimAuthorTranslation(t.Context(), sqlgen.ClaimAuthorTranslationParams{
		ActorID: edit.ActorID, CommandID: edit.CommandID, RequestHash: digest[:],
	})
	require.NoError(t, err)

	auditAction := int16(5)

	if scenario == translationRestoreBundle {
		edit.SourceChangeID = initial.ChangeID
		auditAction = 6
	}

	_, err = queries.SaveAuthorTranslationRevision(t.Context(), edit)
	require.NoError(t, err)

	updateAuthorTranslationFixtureProjection(t, transaction, initial, scenario)

	if scenario != translationMissingAudit {
		if scenario == translationWrongAudit {
			auditAction = 6
		}

		err = queries.InsertAuthorTranslationAudit(t.Context(), sqlgen.InsertAuthorTranslationAuditParams{
			AuditID: newAuthorSQLID(t), ActorID: edit.ActorID, ActionCode: auditAction, AuthorID: edit.AuthorID,
			CommandID: edit.CommandID, RequestID: "translation-acceptance",
		})
		require.NoError(t, err)
	}

	revisionID := edit.RevisionID
	if scenario == translationWrongSnapshot {
		revisionID = initial.LocaleRevisionID
	}

	updated, err := queries.CompleteAuthorTranslation(t.Context(), sqlgen.CompleteAuthorTranslationParams{
		ActorID: edit.ActorID, CommandID: edit.CommandID, AuthorID: edit.AuthorID, RevisionID: revisionID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, updated)

	return edit
}

func updateAuthorTranslationFixtureProjection(
	t *testing.T, transaction pgx.Tx, initial sqlgen.CreateAuthorWithInitialTranslationParams,
	scenario authorTranslationBundle,
) {
	t.Helper()

	if scenario == translationDisabledLocale || scenario == translationDisabledStaleProjection {
		_, err := transaction.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = $1", initial.Locale)
		require.NoError(t, err)
	}

	if scenario == translationStaleProjection || scenario == translationDisabledStaleProjection {
		return
	}

	_, err := sqlgen.New(transaction).RefreshAuthorSearchDocument(t.Context(),
		sqlgen.RefreshAuthorSearchDocumentParams{
			AuthorID: initial.AuthorID, Locale: pgtype.Text{String: initial.Locale, Valid: true},
		})
	require.NoError(t, err)
}

func assertAuthorTranslationBundleState(
	t *testing.T, database acceptanceDatabaseFixture, accepted bool, scenario authorTranslationBundle,
) {
	t.Helper()

	var version, receipts, audits, documents int

	err := database.connection.QueryRow(t.Context(), `SELECT
        (SELECT row_version FROM public.author_translations),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 5),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 5),
        (SELECT count(*) FROM public.search_documents)`).Scan(&version, &receipts, &audits, &documents)
	require.NoError(t, err)

	if accepted {
		assert.Equal(t, 2, version)
		assert.Equal(t, 1, receipts)
		assert.Equal(t, 1, audits)
	} else {
		assert.Equal(t, 1, version)
		assert.Zero(t, receipts)
		assert.Zero(t, audits)
	}

	if scenario == translationDisabledLocale {
		assert.Zero(t, documents)
	} else {
		assert.Equal(t, 1, documents)
	}
}

func TestAuthorTranslationCommandUpgradesPopulatedLedger(t *testing.T) {
	t.Parallel()

	const (
		baseline = "20261106000700"
		upgraded = "20261106000800"
	)

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeAuthorTranslation)
	requireAuthorFixtureSchema(t, database.connection, baseline)

	initial := authorCreateSQLParams(t)
	require.NoError(t, commitAuthorSchemaReceipt(t, database, initial, authorReceiptComplete))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, upgraded)
	receipt, err := sqlgen.New(database.connection).ReadAuthorCreationReceipt(t.Context(),
		sqlgen.ReadAuthorCreationReceiptParams{ActorID: initial.ActorID, CommandID: initial.CommandID})
	require.NoError(t, err)
	assert.Equal(t, initial.AuthorID, receipt.ResultAuthorID)
	assert.Equal(t, initial.GlobalRevisionID, receipt.ResultAuthorGlobalRevisionID)
	assert.Equal(t, initial.LocaleRevisionID, receipt.ResultAuthorLocaleRevisionID)

	command, err := commitAuthorTranslationBundle(t, database, initial, translationEditBundle)
	require.NoError(t, err)
	assertAuthorTranslationReceipt(t, database, command)
	assertAuthorTranslationBundleState(t, database, true, translationEditBundle)
}

func assertAuthorTranslationReceipt(
	t *testing.T, database acceptanceDatabaseFixture, command sqlgen.SaveAuthorTranslationRevisionParams,
) {
	t.Helper()

	receipt, err := sqlgen.New(database.connection).ReadAuthorTranslationReceipt(t.Context(),
		sqlgen.ReadAuthorTranslationReceiptParams{ActorID: command.ActorID, CommandID: command.CommandID})
	require.NoError(t, err)

	digest := sha256.Sum256([]byte("author translation acceptance fixture"))
	assert.Equal(t, digest[:], receipt.RequestHash)
	assert.Equal(t, command.AuthorID, receipt.AuthorID)
	assert.Equal(t, command.RevisionID, receipt.RevisionID)
	assert.Equal(t, command.Locale, receipt.Locale)
	assert.Equal(t, command.ExpectedVersion+1, receipt.RowVersion)
}
