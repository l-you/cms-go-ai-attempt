//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

const insertMediaTextCommand = `INSERT INTO public.media_translation_command_receipts
	(actor_id, command_id, media_id, locale, expected_version, action, alt_text, source_revision_id, request_id,
		expected_revision_id)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'media-command-test',
		(SELECT id FROM public.media_translation_revisions WHERE media_id=$3 AND locale=$4 AND row_version=$5))
	ON CONFLICT (actor_id, command_id) DO NOTHING`

func TestMediaTextCommandReceipt(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	mediaID := seedMediaTextSubject(t, owner)
	appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)
	appendMediaText(t, owner, mediaID, schemaAuthorEnglish, 1, "Original", nil)

	const (
		change  = "019bed23-1c20-7000-8000-000000000001"
		noop    = "019bed23-1c20-7000-8000-000000000002"
		restore = "019bed23-1c20-7000-8000-000000000003"
	)

	edited, stale := "Редагований опис", "Stale"
	first := mediaTextRevision(t, fixture, mediaID, schemaAuthorUkrainian, 1)
	foreign := mediaTextRevision(t, fixture, mediaID, schemaAuthorEnglish, 1)
	submitMediaTextCommand(t, fixture, change, mediaID, 1, 2, &edited, nil)
	submitMediaTextCommand(t, fixture, noop, mediaID, 2, 2, &edited, nil)
	submitMediaTextCommand(t, fixture, restore, mediaID, 2, 3, nil, &foreign, "media_translation_command_source")
	submitMediaTextCommand(t, fixture, restore, mediaID, 2, 3, nil, &first)
	submitMediaTextCommand(t, fixture, change, mediaID, 1, 2, &edited, nil)
	submitMediaTextCommand(t, fixture, "019bed23-1c20-7000-8000-000000000004",
		mediaID, 2, 2, &stale, nil, "media_translation_command_version")

	var version, revisions, audits int

	var alternate string

	err := owner.QueryRow(t.Context(), `SELECT row_version, alt_text,
		(SELECT count(*) FROM public.media_translation_revisions WHERE media_id=$1 AND locale=$2),
		(SELECT count(*) FROM public.audit_events WHERE target_media_id=$1)
		FROM public.media_translations WHERE media_id=$1 AND locale=$2`, mediaID, schemaAuthorUkrainian).
		Scan(&version, &alternate, &revisions, &audits)
	require.NoError(t, err)
	require.Equal(t, 3, version)
	require.Equal(t, fixtureMediaAlt, alternate)
	require.Equal(t, 3, revisions)
	require.Equal(t, 2, audits)

	var replayVersion int

	err = fixture.connection.QueryRow(t.Context(), `SELECT result_version
		FROM public.media_translation_command_receipts WHERE actor_id=$1 AND command_id=$2`,
		acceptanceActorID, change).Scan(&replayVersion)
	require.NoError(t, err)
	require.Equal(t, 2, replayVersion)

	_, err = fixture.connection.Exec(t.Context(), "UPDATE public.media_translations SET alt_text='direct'")
	requireJobSQLState(t, err, "42501")
}

func mediaTextRevision(
	t *testing.T, fixture apiRoleFixture, mediaID, locale string, version int,
) string {
	t.Helper()

	var revision string

	err := fixture.connection.QueryRow(t.Context(), `SELECT id::text FROM public.media_translation_revisions
		WHERE media_id=$1 AND locale=$2 AND row_version=$3`, mediaID, locale, version).Scan(&revision)
	require.NoError(t, err)

	return revision
}

func submitMediaTextCommand(
	t *testing.T, fixture apiRoleFixture, command, mediaID string, version int64,
	action int16, alt, source *string, expectedConstraint ...string,
) {
	t.Helper()

	_, err := fixture.connection.Exec(t.Context(), insertMediaTextCommand, acceptanceActorID, command,
		mediaID, schemaAuthorUkrainian, version, action, alt, source)
	if len(expectedConstraint) > 0 {
		requireJobSQLState(t, err, "23514")

		var postgresError *pgconn.PgError

		require.ErrorAs(t, err, &postgresError)
		require.Equal(t, expectedConstraint[0], postgresError.ConstraintName)

		return
	}

	require.NoError(t, err)
}

func TestMediaTextCommandTypedReplayAndRollback(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	mediaID := seedMediaTextSubject(t, fixture.database.connection)
	params := sqlgen.InsertMediaTranslationCommandParams{
		ActorID: mediaCommandUUID(t, acceptanceActorID), CommandID: newAuthorSQLID(t),
		MediaID: mediaCommandUUID(t, mediaID), Locale: schemaAuthorUkrainian,
		ExpectedVersion: 0, Action: 1, AltText: pgtype.Text{String: fixtureMediaAlt, Valid: true},
		Description: pgtype.Text{String: "", Valid: false}, Caption: pgtype.Text{String: "", Valid: false},
		SourceRevisionID:   pgtype.UUID{Bytes: [16]byte{}, Valid: false},
		ExpectedRevisionID: pgtype.UUID{Bytes: [16]byte{}, Valid: false},
		RequestID:          "original-media-request",
	}
	read := sqlgen.ReadMediaTranslationCommandParams{
		MediaID: params.MediaID, Locale: params.Locale, Action: params.Action, AltText: params.AltText,
		ActorID: params.ActorID, CommandID: params.CommandID,
		ExpectedVersion: params.ExpectedVersion, Description: params.Description, Caption: params.Caption,
		SourceRevisionID: params.SourceRevisionID, ExpectedRevisionID: params.ExpectedRevisionID,
	}

	seedMediaUploadChangeIdentity(t, fixture, params)

	queries := sqlgen.New(fixture.connection)
	transaction, err := fixture.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	rows, err := queries.WithTx(transaction).InsertMediaTranslationCommand(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 1, rows)

	observer := sqlgen.New(apiRoleConnection(t, fixture.address))
	_, err = observer.ReadMediaTranslationCommand(t.Context(), read)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	require.NoError(t, transaction.Rollback(t.Context()))

	_, err = observer.ReadMediaTranslationCommand(t.Context(), read)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	rows, err = queries.InsertMediaTranslationCommand(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 1, rows)

	outcome, err := observer.ReadMediaTranslationCommand(t.Context(), read)
	require.NoError(t, err)
	require.True(t, outcome.Matches)
	require.True(t, outcome.ResultRevisionID.Valid)
	require.EqualValues(t, 1, outcome.ResultVersion.Int64)
	require.False(t, outcome.Unchanged.Bool)
	require.Equal(t, params.RequestID, outcome.RequestID)

	params.RequestID = "later-media-request"
	params.Caption = pgtype.Text{String: "", Valid: true}
	rows, err = queries.InsertMediaTranslationCommand(t.Context(), params)
	require.NoError(t, err)
	require.Zero(t, rows)

	read.Caption = params.Caption
	conflict, err := observer.ReadMediaTranslationCommand(t.Context(), read)
	require.NoError(t, err)
	require.False(t, conflict.Matches)
	require.Equal(t, outcome.ResultRevisionID, conflict.ResultRevisionID)
	require.Equal(t, outcome.RequestID, conflict.RequestID)
}

func mediaCommandUUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()

	var id pgtype.UUID

	require.NoError(t, id.Scan(value))

	return id
}

func TestMediaTextCommandUpgradesExistingHead(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaCommands)
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113003200")

	mediaID := seedMediaTextSubject(t, owner)
	appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113003300")

	var original string

	err := owner.QueryRow(t.Context(), `SELECT alt_text FROM public.media_translations
		WHERE media_id=$1 AND locale=$2 AND row_version=1`, mediaID, schemaAuthorUkrainian).Scan(&original)
	require.NoError(t, err)
	require.Equal(t, fixtureMediaAlt, original)

	const command = "019bed23-1c20-7000-8000-000000000005"

	_, err = owner.Exec(t.Context(), `INSERT INTO public.media_translation_command_receipts
		(actor_id, command_id, media_id, locale, expected_version, action, alt_text, request_id)
		VALUES ($1,$2,$3,$4,1,2,'Виправлено','before-upgrade')`,
		acceptanceActorID, command, mediaID, schemaAuthorUkrainian)
	require.NoError(t, err)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113003400")

	var correctExpectedHead bool

	err = owner.QueryRow(t.Context(), `SELECT receipt.expected_revision_id = revision.id
		FROM public.media_translation_command_receipts AS receipt
		JOIN public.media_translation_revisions AS revision
			ON revision.media_id=receipt.media_id AND revision.locale=receipt.locale AND revision.row_version=1
		WHERE receipt.actor_id=$1 AND receipt.command_id=$2`, acceptanceActorID, command).Scan(&correctExpectedHead)
	require.NoError(t, err)
	require.True(t, correctExpectedHead)
}

func seedMediaUploadChangeIdentity(
	t *testing.T, fixture apiRoleFixture, params sqlgen.InsertMediaTranslationCommandParams,
) {
	t.Helper()

	_, err := fixture.database.connection.Exec(t.Context(), `INSERT INTO public.metadata_changes
		(id, actor_id, subject_kind, action, origin, command_id) VALUES (uuidv7(),$1,4,1,1,$2)`,
		params.ActorID, params.CommandID)
	require.NoError(t, err)
}
