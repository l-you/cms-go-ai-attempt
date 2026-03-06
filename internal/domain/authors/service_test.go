package authors_test

import (
	"context"
	"errors"
	"testing"

	"github.com/RevoTale/go-cms-rewrite/internal/domain/authors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type repositoryMock struct {
	mock.Mock
}

func (m *repositoryMock) GetBySlug(ctx context.Context, slug string) (*authors.Author, error) {
	args := m.Called(ctx, slug)
	var author *authors.Author
	if value := args.Get(0); value != nil {
		author = value.(*authors.Author)
	}
	return author, args.Error(1)
}

type ServiceSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *ServiceSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *ServiceSuite) TestFindBySlug_Success() {
	repo := &repositoryMock{}
	svc := authors.NewService(repo)

	expected := &authors.Author{ID: "a1", Slug: "writer", Name: "Writer"}
	repo.On("GetBySlug", mock.Anything, "writer").Return(expected, nil).Once()

	actual, err := svc.FindBySlug(s.ctx, "writer")
	s.Require().NoError(err)
	s.Equal(expected, actual)
	repo.AssertExpectations(s.T())
}

func (s *ServiceSuite) TestFindBySlug_PropagatesError() {
	repo := &repositoryMock{}
	svc := authors.NewService(repo)

	repo.On("GetBySlug", mock.Anything, "writer").Return((*authors.Author)(nil), errors.New("boom")).Once()

	actual, err := svc.FindBySlug(s.ctx, "writer")
	s.Error(err)
	s.Nil(actual)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
