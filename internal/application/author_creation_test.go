package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorCreationRequiresFreshEditorialAuthority(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		t.Run(fmt.Sprint(role), func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, role, true)
			fixture, request := authorCreationFixture(t, auth)
			service, err := application.NewAuthorCreationService(fixture)
			require.NoError(t, err)
			receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), request)
			require.NoError(t, err)
			assert.Equal(t, fixture.receipt, receipt)
			assert.Equal(t, []authorCreationStep{
				authorBegin, authorActor, authorReceipt, authorInsert, authorCommit,
			}, fixture.events)
			assert.Equal(t, trustedAuthRequestID, fixture.audit.RequestID)
		})
	}
}

const (
	disabledAuthorActor   = "disabled editor"
	mismatchedAuthorActor = "other actor"
)

func TestAuthorCreationChecksAuthorityBeforeReplay(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"anonymous", disabledAuthorActor, "missing editor", mismatchedAuthorActor} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Editor, true)
			fixture, request := authorCreationFixture(t, auth)
			fixture.replay = true
			events, denial := authorCreationDenial(t, scenario, auth, fixture)
			service, err := application.NewAuthorCreationService(fixture)
			require.NoError(t, err)
			receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), request)
			require.ErrorIs(t, err, denial)
			assert.Zero(t, receipt)
			assert.Equal(t, events, fixture.events)
		})
	}
}

func TestAuthorCreationReplayAndCommitFailure(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"identical", "conflict", "lost commit acknowledgement"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Editor, true)
			fixture, request := authorCreationFixture(t, auth)
			expected := authorCreationOutcome(scenario, fixture)
			service, err := application.NewAuthorCreationService(fixture)
			require.NoError(t, err)
			receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), request)

			if expected == nil {
				require.NoError(t, err)
				assert.Equal(t, fixture.receipt, receipt)
				assert.Equal(t, []authorCreationStep{authorBegin, authorActor, authorReceipt, authorCommit}, fixture.events)

				return
			}

			require.ErrorIs(t, err, expected)
			assert.Zero(t, receipt)
			assert.NotContains(t, err.Error(), errPrivateAuthorCreation.Error())
		})
	}
}

var errPrivateAuthorCreation = errors.New("synthetic private author command diagnostic")

type authorCreationStep uint8

const (
	authorBegin authorCreationStep = iota + 1
	authorActor
	authorReceipt
	authorInsert
	authorCommit
)

type authorCreationPort struct {
	actor       identity.User
	found       bool
	events      []authorCreationStep
	audit       application.AuditContext
	receipt     application.AuthorCreationReceipt
	fingerprint [32]byte
	replay      bool
	commitError error
}

func authorCreationFixture(t *testing.T, auth *authFixture) (*authorCreationPort, content.AuthorCreation) {
	t.Helper()

	command, err := identifier.Parse("019f3850-0000-7000-8000-000000000001")
	require.NoError(t, err)
	profile, err := content.NewAuthorProfile("Ada", auth.user.ID(), identifier.ID{})
	require.NoError(t, err)
	translation, err := content.NewAuthorTranslation(locale.English, "Ada", nil)
	require.NoError(t, err)
	request, err := content.NewAuthorCreation(command, profile, translation)
	require.NoError(t, err)
	fingerprint, err := request.Fingerprint()
	require.NoError(t, err)

	var fixture authorCreationPort

	fixture.actor, fixture.found, fixture.fingerprint = auth.user, true, fingerprint
	fixture.receipt = application.AuthorCreationReceipt{
		AuthorID: command, GlobalRevisionID: command, LocaleRevisionID: command,
	}

	return &fixture, request
}

func (fixture *authorCreationPort) TransactAuthorCreation(
	_ context.Context, work func(application.AuthorCreationTransaction) error,
) error {
	fixture.events = append(fixture.events, authorBegin)

	err := work(fixture)
	if err != nil {
		return err
	}

	fixture.events = append(fixture.events, authorCommit)

	return fixture.commitError
}

func (fixture *authorCreationPort) LockActor(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	fixture.events = append(fixture.events, authorActor)

	return fixture.actor, fixture.found, nil
}

func (fixture *authorCreationPort) FindAuthorCreation(
	_ context.Context, _, _ identifier.ID,
) (application.AuthorCreationReceipt, [32]byte, bool, error) {
	fixture.events = append(fixture.events, authorReceipt)

	return fixture.receipt, fixture.fingerprint, fixture.replay, nil
}

func (fixture *authorCreationPort) AcceptAuthorCreation(
	_ context.Context, _ identifier.ID, audit application.AuditContext, _ content.AuthorCreation, _ [32]byte,
) (application.AuthorCreationReceipt, error) {
	fixture.events = append(fixture.events, authorInsert)
	fixture.audit = audit

	return fixture.receipt, nil
}

func authorCreationDenial(
	t *testing.T, scenario string, auth *authFixture, fixture *authorCreationPort,
) ([]authorCreationStep, error) {
	t.Helper()

	switch scenario {
	case "anonymous":
		auth.sessionError = application.ErrUnauthenticated

		return nil, application.ErrUnauthenticated
	case disabledAuthorActor, mismatchedAuthorActor:
		id := auth.user.ID()
		if scenario == mismatchedAuthorActor {
			id = fixture.receipt.AuthorID
		}

		current, err := identity.NewUser(id, auth.user.IdentityID(), auth.user.Email(),
			identity.Editor, scenario != disabledAuthorActor)
		require.NoError(t, err)

		fixture.actor = current
	case "missing editor":
		fixture.found = false
	}

	return []authorCreationStep{authorBegin, authorActor}, application.ErrForbidden
}

func authorCreationOutcome(scenario string, fixture *authorCreationPort) error {
	switch scenario {
	case "identical":
		fixture.replay = true

		return nil
	case "conflict":
		fixture.replay = true
		fixture.fingerprint[0] ^= 1

		return application.ErrCommandConflict
	default:
		fixture.commitError = errPrivateAuthorCreation

		return application.ErrAuthorCreationUnavailable
	}
}
