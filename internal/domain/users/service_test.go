package users_test

import (
	"context"
	"errors"
	"testing"

	"github.com/RevoTale/go-cms-rewrite/internal/domain/users"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type repositoryMock struct {
	mock.Mock
}

func (m *repositoryMock) GetByID(ctx context.Context, id string) (*users.User, error) {
	args := m.Called(ctx, id)
	var user *users.User
	if value := args.Get(0); value != nil {
		user = value.(*users.User)
	}
	return user, args.Error(1)
}

type UsersServiceSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *UsersServiceSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *UsersServiceSuite) TestFind_Success() {
	repo := &repositoryMock{}
	svc := users.NewService(repo)

	expected := &users.User{ID: "u1", Email: "admin@example.com", Name: "Admin"}
	repo.On("GetByID", mock.Anything, "u1").Return(expected, nil).Once()

	actual, err := svc.Find(s.ctx, "u1")
	s.NoError(err)
	s.Equal(expected, actual)
	repo.AssertExpectations(s.T())
}

func (s *UsersServiceSuite) TestFind_PropagatesError() {
	repo := &repositoryMock{}
	svc := users.NewService(repo)

	repo.On("GetByID", mock.Anything, "u2").Return((*users.User)(nil), errors.New("db failed")).Once()

	actual, err := svc.Find(s.ctx, "u2")
	s.Error(err)
	s.Nil(actual)
}

func TestUsersServiceSuite(t *testing.T) {
	suite.Run(t, new(UsersServiceSuite))
}

func TestNewService(t *testing.T) {
	repo := &repositoryMock{}
	require.NotNil(t, users.NewService(repo))
}
