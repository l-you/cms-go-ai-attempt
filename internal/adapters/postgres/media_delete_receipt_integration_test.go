//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/jackc/pgx/v5"
)

const mediaDeleteInsert = `INSERT INTO public.media_delete_receipts
	(actor_id,command_id,media_id,request_id) VALUES ($1,$2,$3,'media-delete-fixture')
	ON CONFLICT (actor_id,command_id) DO NOTHING`

func TestMediaDeleteReceiptRestrictedRole(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	medium := seedMediaTextSubject(t, owner)
	appendMediaText(t, owner, medium, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)
	second := seedMediaWithoutPostReference(t, owner, medium)
	command := newAuthorSQLID(t)

	_, err := fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, command, medium)
	require.NoError(t, err)

	var deleted, originalResult bool

	var audits int

	err = owner.QueryRow(t.Context(), `SELECT media.deleted_at IS NOT NULL,
		receipt.deleted_at=media.deleted_at,
		(SELECT count(*) FROM public.audit_events WHERE operation_code=21 AND target_media_id=$1)
		FROM public.media JOIN public.media_delete_receipts AS receipt ON receipt.media_id=media.id
		WHERE media.id=$1`, medium).Scan(&deleted, &originalResult, &audits)
	require.NoError(t, err)
	require.True(t, deleted)
	require.True(t, originalResult)
	require.Equal(t, 1, audits)
	require.NoError(t, postgres.NewAPIReadiness(fixture.connection).Ready(t.Context()))

	retry, err := fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, command, medium)
	require.NoError(t, err)
	require.Zero(t, retry.RowsAffected())
	_, err = fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), medium)
	requireJobSQLState(t, err, "23505")

	var secondAvailable bool

	err = owner.QueryRow(t.Context(), "SELECT available FROM public.media WHERE id=$1", second).Scan(&secondAvailable)
	require.NoError(t, err)
	require.True(t, secondAvailable)

	_, err = fixture.connection.Exec(t.Context(), "UPDATE public.media SET deleted_at=updated_at WHERE id=$1", second)
	requireJobSQLState(t, err, "42501")
	_, err = fixture.connection.Exec(t.Context(), "DELETE FROM public.media_delete_receipts")
	requireJobSQLState(t, err, "42501")
}

func TestMediaDeleteReceiptRejectsRetainedReferences(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	medium := seedMediaTextSubject(t, owner)
	post := seedMediaReferencePost(t, owner)
	retainBothMediaReferences(t, owner, post, medium)

	_, err := fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), medium)
	requireJobSQLState(t, err, "23001")

	var receipts, audits int

	err = owner.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM public.media_delete_receipts WHERE media_id=$1),
		(SELECT count(*) FROM public.audit_events WHERE operation_code=21 AND target_media_id=$1)`,
		medium).Scan(&receipts, &audits)
	require.NoError(t, err)
	require.Zero(t, receipts)
	require.Zero(t, audits)
}

func TestMediaDeleteReceiptRollbackAndActor(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	medium := seedMediaTextSubject(t, owner)
	actor := mediaCommandUUID(t, acceptanceActorID)
	command := newAuthorSQLID(t)
	input := sqlgen.InsertMediaDeleteReceiptParams{
		ActorID: actor, CommandID: command, MediaID: mediaCommandUUID(t, medium), RequestID: "original-delete-request",
	}
	ctx := t.Context()
	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	inserted, err := sqlgen.New(transaction).InsertMediaDeleteReceipt(ctx, input)
	require.NoError(t, err)
	require.EqualValues(t, 1, inserted)

	observer := apiRoleConnection(t, fixture.address)
	read := sqlgen.ReadMediaDeleteReceiptParams{ActorID: actor, CommandID: command}
	_, err = sqlgen.New(observer).ReadMediaDeleteReceipt(ctx, read)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	require.NoError(t, transaction.Rollback(ctx))

	var available bool

	err = owner.QueryRow(ctx, "SELECT available FROM public.media WHERE id=$1", medium).Scan(&available)
	require.NoError(t, err)
	require.True(t, available)

	_, err = owner.Exec(ctx, "UPDATE public.cms_users SET active=false WHERE id=$1", actor)
	require.NoError(t, err)
	_, err = sqlgen.New(fixture.connection).InsertMediaDeleteReceipt(ctx, input)
	requireJobSQLState(t, err, "23514")
	_, err = owner.Exec(ctx, "UPDATE public.cms_users SET active=true WHERE id=$1", actor)
	require.NoError(t, err)
	_, err = sqlgen.New(fixture.connection).InsertMediaDeleteReceipt(ctx, input)
	require.NoError(t, err)

	result, err := sqlgen.New(observer).ReadMediaDeleteReceipt(ctx, read)
	require.NoError(t, err)
	require.Equal(t, input.MediaID, result.MediaID)
	require.True(t, result.DeletedAt.Valid)
	require.Equal(t, input.RequestID, result.RequestID)

	_, err = owner.Exec(ctx, "UPDATE public.media_delete_receipts SET request_id='changed'")
	requireJobSQLState(t, err, "23514")
}

func TestMediaDeleteReceiptPopulatedUpgrade(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaDelete)
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113003500")
	medium := seedMediaTextSubject(t, owner)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113003600")

	_, err := owner.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), medium)
	require.NoError(t, err)

	var deleted bool

	err = owner.QueryRow(t.Context(), "SELECT deleted_at IS NOT NULL FROM public.media WHERE id=$1", medium).Scan(&deleted)
	require.NoError(t, err)
	require.True(t, deleted)
}
