package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errExternalLinkCreationStore = errors.New("invalid external link creation storage or receipt")

// ExternalLinkCreationStore owns bounded external link creation transactions on the restricted API pool.
type ExternalLinkCreationStore struct{ pool *pgxpool.Pool }

// NewExternalLinkCreationStore binds external link creation to the API pool.
func NewExternalLinkCreationStore(pool *pgxpool.Pool) *ExternalLinkCreationStore {
	return &ExternalLinkCreationStore{pool: pool}
}

// TransactExternalLinkCreation returns success only after the PostgreSQL transaction commits.
func (store *ExternalLinkCreationStore) TransactExternalLinkCreation(
	ctx context.Context, work func(application.ExternalLinkCreationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errExternalLinkCreationStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&externalLinkCreationTransaction{queries: queries})
	})
}

type externalLinkCreationTransaction struct{ queries *sqlgen.Queries }

func (transaction *externalLinkCreationTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *externalLinkCreationTransaction) FindExternalLinkCreation(
	ctx context.Context, actor, commandID identifier.ID,
) (application.ExternalLinkCreationReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadExternalLinkCreationReceipt(ctx, sqlgen.ReadExternalLinkCreationReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	ids, hash, found, err := readEditorialCreationReceipt(
		err, row.RequestHash, row.ResultExternalLinkID,
		row.ResultExternalLinkGlobalRevisionID, row.ResultExternalLinkLocaleRevisionID,
	)

	return application.ExternalLinkCreationReceipt{
		ExternalLinkID: ids[0], GlobalRevisionID: ids[1], LocaleRevisionID: ids[2],
	}, hash, found, err
}

func externalLinkCreationReceipt(link, global, localized pgtype.UUID) (application.ExternalLinkCreationReceipt, error) {
	ids, err := decodeEditorialCreationIDs(link, global, localized)

	return application.ExternalLinkCreationReceipt{
		ExternalLinkID: ids[0], GlobalRevisionID: ids[1], LocaleRevisionID: ids[2],
	}, err
}

func (transaction *externalLinkCreationTransaction) AcceptExternalLinkCreation(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	request content.ExternalLinkCreation, fingerprint [32]byte,
) (application.ExternalLinkCreationReceipt, error) {
	parameters, auditID, err := externalLinkCreationParameters(actor, request)
	if err != nil {
		return application.ExternalLinkCreationReceipt{}, err
	}

	created, err := transaction.createClaimedLink(ctx, parameters, fingerprint)
	if err != nil {
		return application.ExternalLinkCreationReceipt{}, err
	}

	err = transaction.completeExternalLinkCreation(ctx, parameters, created, auditID, audit.RequestID)
	if err != nil {
		return application.ExternalLinkCreationReceipt{}, err
	}

	return externalLinkCreationReceipt(created.ExternalLinkID, created.GlobalRevisionID, created.LocaleRevisionID)
}

func (transaction *externalLinkCreationTransaction) createClaimedLink(
	ctx context.Context, parameters sqlgen.CreateExternalLinkWithInitialTranslationParams, fingerprint [32]byte,
) (sqlgen.CreateExternalLinkWithInitialTranslationRow, error) {
	err := transaction.queries.ClaimExternalLinkCreation(ctx, sqlgen.ClaimExternalLinkCreationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return sqlgen.CreateExternalLinkWithInitialTranslationRow{},
			fmt.Errorf("claim external link creation: %w", connectionError{cause: err})
	}

	created, err := transaction.queries.CreateExternalLinkWithInitialTranslation(ctx, parameters)
	if err != nil {
		return sqlgen.CreateExternalLinkWithInitialTranslationRow{}, externalLinkPersistenceError(err)
	}

	return created, nil
}

func (transaction *externalLinkCreationTransaction) completeExternalLinkCreation(
	ctx context.Context, parameters sqlgen.CreateExternalLinkWithInitialTranslationParams,
	created sqlgen.CreateExternalLinkWithInitialTranslationRow, auditID pgtype.UUID, requestID string,
) error {
	err := transaction.queries.InsertExternalLinkCreationAudit(ctx, sqlgen.InsertExternalLinkCreationAuditParams{
		AuditID: auditID, ActorID: parameters.ActorID, ExternalLinkID: created.ExternalLinkID,
		CommandID: parameters.CommandID, RequestID: requestID,
	})
	if err != nil {
		return fmt.Errorf("insert external link creation audit: %w", connectionError{cause: err})
	}

	updated, err := transaction.queries.CompleteExternalLinkCreation(ctx, sqlgen.CompleteExternalLinkCreationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, ExternalLinkID: created.ExternalLinkID,
		GlobalRevisionID: created.GlobalRevisionID, LocaleRevisionID: created.LocaleRevisionID,
	})
	if err != nil {
		return fmt.Errorf("complete external link creation: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errExternalLinkCreationStore
	}

	return nil
}

func externalLinkCreationParameters(
	actor identifier.ID, request content.ExternalLinkCreation,
) (sqlgen.CreateExternalLinkWithInitialTranslationParams, pgtype.UUID, error) {
	translation := request.Translation()

	var absent pgtype.UUID

	parameters := sqlgen.CreateExternalLinkWithInitialTranslationParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(request.CommandID()),
		ExternalLinkID: absent, ChangeID: absent, GlobalRevisionID: absent, LocaleRevisionID: absent,
		TargetUrl: request.Target().String(), Locale: string(translation.Locale()), Title: translation.Title(),
	}

	var auditID pgtype.UUID

	err := assignEditorialCreationIDs(
		&parameters.ExternalLinkID, &parameters.ChangeID, &parameters.GlobalRevisionID,
		&parameters.LocaleRevisionID, &auditID,
	)
	if err != nil {
		return parameters, absent, err
	}

	return parameters, auditID, nil
}

const publishedExternalLinkTarget = "published_post_external_links_live_target_fk"

func externalLinkPersistenceError(cause error) error {
	databaseError, found := errors.AsType[*pgconn.PgError](cause)
	if found && databaseError.Code == "23505" &&
		databaseError.ConstraintName == "external_links_target_url_key" {
		return errors.Join(application.ErrExternalLinkTargetTaken, connectionError{cause: cause})
	}

	if found && databaseError.Code == "23001" && databaseError.ConstraintName == publishedExternalLinkTarget {
		return errors.Join(application.ErrExternalLinkReferenced, connectionError{cause: cause})
	}

	return fmt.Errorf("persist external link: %w", connectionError{cause: cause})
}
