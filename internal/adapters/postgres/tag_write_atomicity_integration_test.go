//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteStoreSharedNoopRetainsReceiptWithoutEffects(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	created, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Unchanged", "Initial"))
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: "", ExpectedRevisionID: created.GlobalRevisionID,
		ExpectedVersion: 1}
	name, err := content.NewTagIdentifier("Unchanged")
	require.NoError(t, err)
	command, err := content.NewTagIdentifierEdit(sharedFixtureCommandID(t), target, name)
	require.NoError(t, err)
	saved, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.Equal(t, created.GlobalRevisionID, saved.State.Head.RevisionID)
	require.EqualValues(t, 1, saved.State.Head.Version)

	replayed, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.Equal(t, saved, replayed)

	var changes, audits, receipts int

	require.NoError(t, fixture.role.database.connection.QueryRow(ctx, `SELECT
        (SELECT count(*) FROM public.metadata_changes WHERE command_scope = 3),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 8),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 8 AND tag_write_unchanged)`).
		Scan(&changes, &audits, &receipts))
	require.Zero(t, changes)
	require.Zero(t, audits)
	require.Equal(t, 1, receipts)
}

func TestTagWriteStoreCommitFailureRollsBackEveryEffect(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	created, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Atomic", "Initial"))
	require.NoError(t, err)
	_, err = fixture.role.database.connection.Exec(ctx, `CREATE FUNCTION public.reject_tag_receipt() RETURNS trigger
        LANGUAGE plpgsql AS $$ BEGIN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned tag commit failure'; END $$;
        CREATE CONSTRAINT TRIGGER reject_tag_receipt AFTER INSERT OR UPDATE ON public.idempotency_keys
        DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 8)
        EXECUTE FUNCTION public.reject_tag_receipt()`)
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: "", ExpectedRevisionID: created.GlobalRevisionID,
		ExpectedVersion: 1}
	name, err := content.NewTagIdentifier("Rejected")
	require.NoError(t, err)
	command, err := content.NewTagIdentifierEdit(sharedFixtureCommandID(t), target, name)
	require.NoError(t, err)
	saved, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.ErrorIs(t, err, application.ErrTagWriteUnavailable)
	require.Equal(t, application.ErrTagWriteUnavailable.Error(), err.Error())
	require.Zero(t, saved)

	var current, projected string

	var changes, audits, receipts int

	require.NoError(t, fixture.role.database.connection.QueryRow(ctx, `SELECT
        (SELECT identifier FROM public.tags WHERE id = $1),
        (SELECT body_text FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1),
        (SELECT count(*) FROM public.metadata_changes WHERE command_scope = 3),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 8),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 8)`, created.TagID.String()).
		Scan(&current, &projected, &changes, &audits, &receipts))
	require.Equal(t, "Atomic", current)
	require.Equal(t, current, projected)
	require.Zero(t, changes)
	require.Zero(t, audits)
	require.Zero(t, receipts)
}

func TestTagWriteStoreOwnerRefusesIdentifierCollisionAndMissingScopes(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	_, err := fixture.role.database.connection.Exec(ctx, "UPDATE public.cms_users SET user_role = 1")
	require.NoError(t, err)
	created, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Original", "Initial"))
	require.NoError(t, err)
	_, err = fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Taken", "Other"))
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: "", ExpectedRevisionID: created.GlobalRevisionID,
		ExpectedVersion: 1}
	name, err := content.NewTagIdentifier("Taken")
	require.NoError(t, err)
	collision, err := content.NewTagIdentifierEdit(sharedFixtureCommandID(t), target, name)
	require.NoError(t, err)
	_, err = fixture.writes.Apply(ctx, fixture.scope, collision)
	require.ErrorIs(t, err, application.ErrTagIdentifierTaken)

	target.TagID = sharedFixtureCommandID(t)
	missing, err := content.NewTagIdentifierEdit(sharedFixtureCommandID(t), target, name)
	require.NoError(t, err)
	_, err = fixture.writes.Apply(ctx, fixture.scope, missing)
	require.ErrorIs(t, err, application.ErrTagWriteNotFound)

	target.TagID, target.Locale = created.TagID, locale.Ukrainian
	_, err = fixture.writes.Apply(ctx, fixture.scope, tagTitleEditFixture(t, target, "Absent"))
	require.ErrorIs(t, err, application.ErrTagWriteNotFound)

	name, err = content.NewTagIdentifier("Accepted")
	require.NoError(t, err)

	target.Locale = ""
	accepted, err := content.NewTagIdentifierEdit(sharedFixtureCommandID(t), target, name)
	require.NoError(t, err)
	saved, err := fixture.writes.Apply(ctx, fixture.scope, accepted)
	require.NoError(t, err)
	require.EqualValues(t, 2, saved.State.Head.Version)
}
