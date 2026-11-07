//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
)

type externalLinkSchemaRow struct{ linkID, revisionID, changeID pgtype.UUID }

func insertExternalLinkSchema(
	ctx context.Context, writer sqlgen.DBTX, target string,
) (externalLinkSchemaRow, error) {
	var row externalLinkSchemaRow

	err := writer.QueryRow(ctx, `WITH ids AS (
        SELECT uuidv7() AS link_id, uuidv7() AS revision_id
    ), change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 3, 1, 1, gen_random_uuid()) RETURNING id
    ), head AS (
        INSERT INTO public.external_links (id, target_url, row_version, current_revision_id)
        SELECT link_id, $2, 1, revision_id FROM ids RETURNING id, current_revision_id
    ), snapshot AS (
        INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url)
        SELECT head.current_revision_id, head.id, 1, change.id, $2 FROM head CROSS JOIN change
        RETURNING external_link_id, id, change_id
    ) SELECT external_link_id, id, change_id FROM snapshot`, acceptanceActorID, target).
		Scan(&row.linkID, &row.revisionID, &row.changeID)
	if err != nil {
		return row, fmt.Errorf("insert external link schema fixture: %w", err)
	}

	return row, nil
}

type externalLinkSharedInput struct {
	linkID  pgtype.UUID
	source  pgtype.UUID
	target  string
	action  application.MetadataAction
	retired bool
}

func writeExternalLinkShared(
	ctx context.Context, writer sqlgen.DBTX, input externalLinkSharedInput,
) (externalLinkSchemaRow, error) {
	var row externalLinkSchemaRow

	err := writer.QueryRow(ctx, `WITH moment AS MATERIALIZED (SELECT clock_timestamp() AS stamp), change AS (
        INSERT INTO public.metadata_changes
            (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
        VALUES (uuidv7(), $1, 3, $2, 1, gen_random_uuid(), $3) RETURNING id
    ), head AS (
        UPDATE public.external_links SET target_url = $5, row_version = row_version + 1,
            current_revision_id = uuidv7(), updated_at = moment.stamp,
            deleted_at = CASE WHEN $6 THEN moment.stamp ELSE NULL END
        FROM moment WHERE id = $4 RETURNING id, current_revision_id, row_version, target_url, deleted_at
    ), snapshot AS (
        INSERT INTO public.external_link_revisions
            (id, external_link_id, row_version, change_id, target_url, deleted_at)
        SELECT head.current_revision_id, head.id, head.row_version, change.id, head.target_url, head.deleted_at
        FROM head CROSS JOIN change RETURNING external_link_id, id, change_id
    ) SELECT external_link_id, id, change_id FROM snapshot`,
		acceptanceActorID, int16(input.action), input.source, input.linkID, input.target, input.retired).
		Scan(&row.linkID, &row.revisionID, &row.changeID)
	if err != nil {
		return row, fmt.Errorf("write external link schema fixture: %w", err)
	}

	return row, nil
}

type externalLinkTransactionPair struct{ holding, waiting pgx.Tx }

func beginExternalLinkTransactions(
	ctx context.Context, t *testing.T, first, second *pgx.Conn, level pgx.TxIsoLevel,
) externalLinkTransactionPair {
	t.Helper()

	var options pgx.TxOptions

	options.IsoLevel = level
	holding, err := first.BeginTx(ctx, options)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupExternalLinkTransaction(ctx, t, holding) })

	waiting, err := second.BeginTx(ctx, options)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupExternalLinkTransaction(ctx, t, waiting) })

	return externalLinkTransactionPair{holding: holding, waiting: waiting}
}

func cleanupExternalLinkTransaction(ctx context.Context, t *testing.T, transaction pgx.Tx) {
	t.Helper()

	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()

	err := transaction.Rollback(cleanup)
	if err != nil {
		assert.ErrorIs(t, err, pgx.ErrTxClosed)
	}
}
