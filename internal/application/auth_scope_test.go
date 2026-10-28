package application_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const trustedAuthRequestID = "trusted-request"

func fixtureScope(ctx context.Context, t *testing.T, fixture *authFixture) *application.AuthScope {
	t.Helper()

	scope, err := application.NewAuthScope(ctx, fixtureAuth(t, fixture), fixtureCredential(t),
		application.AuditContext{RequestID: trustedAuthRequestID})
	require.NoError(t, err)

	return scope
}

func TestAuthScopeRechecksAliasPermissions(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newAuthFixture(t, identity.Editor, true)
	scope := fixtureScope(ctx, t, fixture)
	principal, err := scope.Require(ctx, identity.ReadDrafts)
	require.NoError(t, err)
	assert.Equal(t, fixture.user.ID(), principal.ID())
	assert.Equal(t, trustedAuthRequestID, principal.RequestID())

	_, err = scope.Require(ctx, identity.ManageUsers)
	require.ErrorIs(t, err, application.ErrForbidden)
	_, err = scope.Require(ctx, identity.EditContent)
	require.NoError(t, err)
	_, err = scope.Require(ctx, identity.Capability(0))
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.EqualValues(t, 1, fixture.sessionCalls.Load())
	assert.EqualValues(t, 1, fixture.storeCalls.Load())

	nextRequest := fixtureScope(ctx, t, fixture)
	_, err = nextRequest.Require(ctx, identity.ReadDrafts)
	require.NoError(t, err)
	assert.EqualValues(t, 2, fixture.sessionCalls.Load())
	assert.EqualValues(t, 2, fixture.storeCalls.Load())
}

func TestAuthScopePublicReadDoesNoAuthenticationIO(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newAuthFixture(t, identity.Editor, true)
	fixture.sessionError = io.ErrUnexpectedEOF
	scope := fixtureScope(ctx, t, fixture)
	principal, err := scope.Require(ctx, identity.ReadPublished)
	require.NoError(t, err)
	assert.False(t, principal.ID().Valid())
	assert.Equal(t, trustedAuthRequestID, principal.RequestID())
	assert.Zero(t, fixture.sessionCalls.Load())
	assert.Zero(t, fixture.storeCalls.Load())
}

func TestAuthScopeDiscardsWorkerPanic(t *testing.T) {
	t.Parallel()

	const panicValue = "synthetic-private-panic"

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newAuthFixture(t, identity.Editor, true)
	fixture.verifyHook = func(_ context.Context) error { panic(panicValue) }
	scope := fixtureScope(ctx, t, fixture)
	_, err := scope.Require(ctx, identity.ReadDrafts)
	require.ErrorIs(t, err, application.ErrAuthenticationFault)

	diagnostic := fmt.Sprintf("%v %#v %v %#v", err, err, scope, scope)
	exposed := strings.Contains(diagnostic, panicValue) || strings.Contains(diagnostic, fixtureCredential(t).Value())
	assert.False(t, exposed, "scope and worker failure must redact private values")

	_, err = scope.Require(ctx, identity.ReadDrafts)
	require.ErrorIs(t, err, application.ErrAuthenticationFault)
	assert.EqualValues(t, 1, fixture.sessionCalls.Load())
}

func TestAuthScopeRequiresBoundedOperationAndAudit(t *testing.T) {
	t.Parallel()

	fixture := newAuthFixture(t, identity.Owner, true)
	service := fixtureAuth(t, fixture)
	_, err := application.NewAuthScope(context.Background(), service, fixtureCredential(t),
		application.AuditContext{RequestID: trustedAuthRequestID})
	require.Error(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	_, err = application.NewAuthScope(ctx, nil, fixtureCredential(t),
		application.AuditContext{RequestID: trustedAuthRequestID})
	require.Error(t, err)
	_, err = application.NewAuthScope(ctx, service, fixtureCredential(t), application.AuditContext{RequestID: ""})
	require.Error(t, err)
}
