package application_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestExternalLinkCreationWithholdsFailedOrInvalidAcceptance(t *testing.T) {
	t.Parallel()

	for _, stage := range []string{"link begin", "link actor", "link receipt", "link write", "link commit", "taken URI"} {
		t.Run(stage, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Editor, true)
			port, command := externalLinkCreationFixture(t, auth)
			expected := application.ErrExternalLinkCreationUnavailable

			switch stage {
			case "link begin":
				port.beginError = errPrivateLinkCreation
			case "link actor":
				port.actorError = errPrivateLinkCreation
			case "link receipt":
				port.readError = errPrivateLinkCreation
			case "link write":
				port.writeError = errPrivateLinkCreation
			case "link commit":
				port.commitError = errPrivateLinkCreation
			case "taken URI":
				expected = application.ErrExternalLinkTargetTaken
				port.writeError = fmt.Errorf("private target diagnostic: %w", expected)
			}

			service, err := application.NewExternalLinkCreationService(port)
			require.NoError(t, err)
			receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), command)
			require.ErrorIs(t, err, expected)
			assert.Zero(t, receipt)
			assert.NotContains(t, fmt.Sprintf("%v %#v", err, err), "private")
		})
	}
}

func TestExternalLinkCreationRefusesInvalidReceiptsBeforeCommit(t *testing.T) {
	t.Parallel()

	nonCMS, err := identifier.Parse("019f3850-0000-4000-8000-000000000099")
	require.NoError(t, err)

	for _, replay := range []bool{false, true} {
		for _, field := range []string{"link root UUID", "link global UUID", "link locale UUID", "empty locale UUID"} {
			t.Run(strconv.FormatBool(replay)+field, func(t *testing.T) {
				t.Parallel()

				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()

				auth := newAuthFixture(t, identity.Editor, true)
				port, command := externalLinkCreationFixture(t, auth)
				port.replay = replay

				switch field {
				case "link root UUID":
					port.receipt.ExternalLinkID = nonCMS
				case "link global UUID":
					port.receipt.GlobalRevisionID = nonCMS
				case "link locale UUID":
					port.receipt.LocaleRevisionID = nonCMS
				default:
					port.receipt.LocaleRevisionID = identifier.ID{}
				}

				service, err := application.NewExternalLinkCreationService(port)
				require.NoError(t, err)
				receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), command)
				require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)
				assert.Zero(t, receipt)
				assert.Zero(t, port.commits)
			})
		}
	}
}

func TestExternalLinkCreationRejectsInvalidCompositionAndCommand(t *testing.T) {
	t.Parallel()

	_, err := application.NewExternalLinkCreationService(nil)
	require.Error(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	port, command := externalLinkCreationFixture(t, auth)
	scope := fixtureScope(ctx, t, auth)
	service, err := application.NewExternalLinkCreationService(port)
	require.NoError(t, err)
	_, err = service.Create(ctx, scope, content.ExternalLinkCreation{})
	require.ErrorIs(t, err, application.ErrInvalidExternalLinkCreation)
	_, err = service.Create(ctx, nil, command)
	require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)
	_, err = service.Create(t.Context(), scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)

	var zero application.ExternalLinkCreationService

	receipt, err := zero.Create(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)
	assert.Zero(t, receipt)

	var absent *application.ExternalLinkCreationService

	receipt, err = absent.Create(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)
	assert.Zero(t, receipt)
	assert.Zero(t, port.reads)
	assert.Zero(t, port.writes)
}

func TestExternalLinkCreationHonorsCancellationBeforeCommit(t *testing.T) {
	t.Parallel()

	for _, afterWrite := range []bool{false, true} {
		t.Run(strconv.FormatBool(afterWrite), func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Editor, true)
			port, command := externalLinkCreationFixture(t, auth)
			scope := fixtureScope(ctx, t, auth)
			service, err := application.NewExternalLinkCreationService(port)
			require.NoError(t, err)

			if afterWrite {
				port.cancel = cancel
			} else {
				cancel()
			}

			receipt, err := service.Create(ctx, scope, command)
			require.ErrorIs(t, err, context.Canceled)
			require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)
			assert.Zero(t, receipt)
			assert.Zero(t, port.commits)
		})
	}
}
