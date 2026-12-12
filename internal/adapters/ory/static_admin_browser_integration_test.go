//go:build integration && adminbrowser && s3integration

package ory_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func TestStaticAdminBrowser(t *testing.T) {
	t.Parallel()

	bundle, err := filepath.Abs("../../../admin/out")
	require.NoError(t, err)

	address, _, release := fixtureAddresses(t)
	defer release()

	origin := "http://" + address
	storage := rustfs.StartForOrigin(t.Context(), t, origin)
	listener := listenRecoverySMTP(t)
	native := startOryFixtureProcess(t, "", listener.Addr().String(), origin)
	account := native.createPasswordIdentity(t)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, account, identity.Editor)
	configureBrowserLocales(t, fixture)
	seedBrowserMedia(t, fixture, actor)
	startBrowserMediaWorker(t, fixture, storage)

	connection := legacyCredentialDatabase(t, fixture)
	assertQueuedRecoveryCount(t, connection, account.email, 0)

	release()

	endpoint, _ := startProvisionAPI(t, fixture, address, "CMS_ADMIN_EXPORT_PATH="+bundle,
		"CMS_MEDIA_S3_ENDPOINT="+storage.Endpoint, "CMS_MEDIA_S3_BUCKET="+rustfs.Bucket,
		"CMS_MEDIA_S3_REGION="+rustfs.Region, "CMS_MEDIA_S3_ACCESS_KEY_ID="+storage.Credentials.AccessKeyID,
		"CMS_MEDIA_S3_SECRET_ACCESS_KEY="+storage.Credentials.SecretAccessKey,
		"CMS_MEDIA_DOWNLOAD_S3_ENDPOINT="+storage.Endpoint, "CMS_MEDIA_DOWNLOAD_S3_BUCKET="+rustfs.Bucket,
		"CMS_MEDIA_DOWNLOAD_S3_REGION="+rustfs.Region,
		"CMS_MEDIA_DOWNLOAD_S3_ACCESS_KEY_ID="+storage.Credentials.AccessKeyID,
		"CMS_MEDIA_DOWNLOAD_S3_SECRET_ACCESS_KEY="+storage.Credentials.SecretAccessKey)

	command, input := startAdminBrowserProcess(t, endpoint, account)

	for range 2 {
		code := receiveRecoveryCode(t, listener, account.email)
		_, err = fmt.Fprintln(input, code)
		require.NoError(t, err)
	}

	require.NoError(t, input.Close())

	err = command.Wait()
	require.NoError(t, err)
	assertQueuedRecoveryCount(t, connection, account.email, 2)

	var verified bool

	err = connection.QueryRow(t.Context(),
		"SELECT verified FROM identity_verifiable_addresses WHERE identity_id = $1 AND value = $2",
		account.id, account.email).Scan(&verified)
	require.NoError(t, err)
	require.True(t, verified, "Kratos must persist the confirmed email address")
}

func configureBrowserLocales(t *testing.T, fixture *oryFixture) {
	t.Helper()

	_, err := fixture.database.admin.Exec(t.Context(), `
        UPDATE public.locales SET is_default = false WHERE code = 'en-US';
        UPDATE public.locales SET is_default = true, display_name = 'Deutsch (fixture)' WHERE code = 'de-DE';
        UPDATE public.locales SET enabled = false WHERE code = 'fr-FR';`)
	require.NoError(t, err)
}

func seedBrowserMedia(t *testing.T, fixture *oryFixture, actor string) {
	t.Helper()

	first := seedPublicMedia(t, fixture, actor)
	_, err := fixture.database.admin.Exec(t.Context(), `INSERT INTO public.media
		(id,blob_id,original_filename,created_by)
		SELECT uuidv7(),blob_id,'browser-media-' || item::text || '.png',created_by
		FROM public.media CROSS JOIN generate_series(1,19) AS item WHERE id=$1`, first)
	require.NoError(t, err)
	_ = retainNativeMediaAttachment(t, fixture, first)
}
