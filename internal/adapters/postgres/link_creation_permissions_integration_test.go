//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestAPIRoleExternalLinkCreationDeniesHistoryAndRegistryWrites(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	require.NoError(t, postgres.NewAPIReadiness(fixture.connection).Ready(t.Context()))

	for _, statement := range []string{
		"UPDATE public.external_links SET target_url = 'https://example.test/' WHERE false",
		"UPDATE public.external_link_translations SET title = 'altered' WHERE false",
		"UPDATE public.external_link_revisions SET row_version = 2 WHERE false",
		"UPDATE public.external_link_translation_revisions SET row_version = 2 WHERE false",
		"DELETE FROM public.external_links WHERE false",
		"TRUNCATE public.external_link_translation_revisions",
		"INSERT INTO public.external_link_url_locks (bucket_id) VALUES (0)",
		"DELETE FROM public.external_link_url_locks WHERE false",
		"SELECT created_at FROM public.external_link_revisions WHERE false",
	} {
		_, err := fixture.connection.Exec(t.Context(), statement)
		requireJobSQLState(t, err, "42501")
	}

	_, err := fixture.connection.Exec(t.Context(),
		"UPDATE public.external_link_url_locks SET bucket_id = 1 WHERE bucket_id = 0")
	requireJobSQLState(t, err, "23514")
}
