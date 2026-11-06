//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalesConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sql  string
		code string
	}{
		{name: "unknown code", sql: "UPDATE locales SET code = 'xx-XX' WHERE code = 'uk-UA'", code: "23514"},
		{name: "empty name", sql: "UPDATE locales SET display_name = ' ' WHERE code = 'uk-UA'", code: "23514"},
		{name: "wrong dictionary", sql: "UPDATE locales SET search_config = 'english' WHERE code = 'uk-UA'", code: "23514"},
		{name: "disable default", sql: "UPDATE locales SET enabled = false WHERE is_default", code: "23514"},
		{name: "two defaults", sql: "UPDATE locales SET is_default = true WHERE code = 'uk-UA'", code: "23505"},
		{name: "truncate default", sql: "TRUNCATE locales CASCADE", code: "23514"},
		{name: "missing default", sql: "UPDATE locales SET is_default = false WHERE is_default", code: "23514"},
		{name: "delete registry", sql: "DELETE FROM locales", code: "23514"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			tx := localeTransaction(t)

			_, err := tx.Exec(t.Context(), test.sql)
			if err == nil {
				err = tx.Commit(t.Context())
			}

			require.Error(t, err)

			var databaseError *pgconn.PgError

			require.ErrorAs(t, err, &databaseError)
			assert.Equal(t, test.code, databaseError.Code)
		})
	}
}

func TestLocalesForeignKey(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), `CREATE TABLE public.localized_fixture (
        id integer PRIMARY KEY,
        locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT
    )`)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "INSERT INTO public.localized_fixture (id, locale) VALUES (1, 'unknown')")
	require.Error(t, err)

	var databaseError *pgconn.PgError

	require.ErrorAs(t, err, &databaseError)
	assert.Equal(t, "23503", databaseError.Code)
}

type localeTestTransaction struct {
	pgx.Tx
}

func localeTransaction(t *testing.T) localeTestTransaction {
	t.Helper()

	transaction, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		err := transaction.Rollback(ctx)
		if !errors.Is(err, pgx.ErrTxClosed) {
			assert.NoError(t, err)
		}
	})

	// These tests deliberately mutate the same seeded rows; do not interleave destructive fixtures.
	_, err = transaction.Exec(t.Context(), "SELECT pg_advisory_xact_lock(763002, 1)")
	require.NoError(t, err)

	return localeTestTransaction{Tx: transaction}
}
