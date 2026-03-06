package micro_posts_test

import (
	"context"
	"errors"
	"testing"

	"github.com/RevoTale/go-cms-rewrite/internal/domain/micro_posts"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type repositoryMock struct {
	mock.Mock
}

func (m *repositoryMock) GetBySlug(ctx context.Context, locale string, slug string) (*micro_posts.MicroPost, error) {
	args := m.Called(ctx, locale, slug)
	var post *micro_posts.MicroPost
	if value := args.Get(0); value != nil {
		post = value.(*micro_posts.MicroPost)
	}
	return post, args.Error(1)
}

func (m *repositoryMock) Publish(ctx context.Context, postID string) error {
	args := m.Called(ctx, postID)
	return args.Error(0)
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
	svc := micro_posts.NewService(repo)

	expected := &micro_posts.MicroPost{ID: "p1", Slug: "hello", Title: "Hello", Content: "World", Status: "published"}
	repo.On("GetBySlug", mock.Anything, "en-US", "hello").Return(expected, nil).Once()

	actual, err := svc.FindBySlug(s.ctx, "en-US", "hello")
	s.Require().NoError(err)
	s.Equal(expected, actual)
	repo.AssertExpectations(s.T())
}

func (s *ServiceSuite) TestPublish_PropagatesError() {
	repo := &repositoryMock{}
	svc := micro_posts.NewService(repo)

	repo.On("Publish", mock.Anything, "p1").Return(errors.New("boom")).Once()

	err := svc.Publish(s.ctx, "p1")
	s.Error(err)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
