package tags_test

import (
	"context"
	"errors"
	"testing"

	"github.com/RevoTale/go-cms-rewrite/internal/domain/tags"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type repositoryMock struct {
	mock.Mock
}

func (m *repositoryMock) ListAvailableByPostType(ctx context.Context, locale string, postType string) ([]tags.Tag, error) {
	args := m.Called(ctx, locale, postType)
	if value := args.Get(0); value != nil {
		return value.([]tags.Tag), args.Error(1)
	}
	return nil, args.Error(1)
}

type ServiceSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *ServiceSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *ServiceSuite) TestListAvailable_Success() {
	repo := &repositoryMock{}
	svc := tags.NewService(repo)

	expected := []tags.Tag{{ID: "t1", Name: "go", Title: "Go"}}
	repo.On("ListAvailableByPostType", mock.Anything, "en-US", "long").Return(expected, nil).Once()

	actual, err := svc.ListAvailable(s.ctx, "en-US", "long")
	s.Require().NoError(err)
	s.Equal(expected, actual)
	repo.AssertExpectations(s.T())
}

func (s *ServiceSuite) TestListAvailable_PropagatesError() {
	repo := &repositoryMock{}
	svc := tags.NewService(repo)

	repo.On("ListAvailableByPostType", mock.Anything, "en-US", "").Return(nil, errors.New("boom")).Once()

	actual, err := svc.ListAvailable(s.ctx, "en-US", "")
	s.Error(err)
	s.Nil(actual)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
