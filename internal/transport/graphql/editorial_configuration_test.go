package graphql_test

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

func TestEditorialServicesRequireAuthenticationConfiguration(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name      string
		configure func(*graphql.Options)
	}{
		{name: "admin tag read", configure: func(options *graphql.Options) {
			options.AdminTags = new(application.AdminTags)
		}},
		{name: "admin external link read", configure: func(options *graphql.Options) {
			options.AdminLinks = new(application.AdminExternalLinks)
		}},
		{name: "tag writes", configure: func(options *graphql.Options) {
			options.TagWrites = new(application.TagWriteService)
		}},
		{name: "tag creation", configure: func(options *graphql.Options) {
			options.TagCreation = new(application.TagCreationService)
		}},
		{name: "link restore", configure: func(options *graphql.Options) {
			options.LinkRestore = new(application.ExternalLinkRestoreService)
		}},
		{name: "link creation", configure: func(options *graphql.Options) {
			options.LinkCreation = new(application.ExternalLinkCreationService)
			options.LinkHostMapper = func(host string) (string, bool) { return host, true }
		}},
		{name: "link host mapper without service", configure: func(options *graphql.Options) {
			options.LinkHostMapper = func(host string) (string, bool) { return host, true }
		}},
		{name: "post restore", configure: func(options *graphql.Options) {
			options.PostRestore = new(application.PostRestoreService)
		}},
		{name: "post unpublish", configure: func(options *graphql.Options) {
			options.PostUnpublish = new(application.PostUnpublishService)
		}},
		{name: "whole-post unpublish", configure: func(options *graphql.Options) {
			options.PostWideUnpublish = new(application.PostWideUnpublishService)
		}},
		{name: "post deletion", configure: func(options *graphql.Options) {
			options.PostDelete = new(application.PostDeleteService)
		}},
		{name: "shared author", configure: func(options *graphql.Options) {
			options.AuthorShared = new(application.AuthorSharedService)
		}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			options := testOptions(t)
			scenario.configure(&options)

			service := application.NewLocales(countedLocaleStore{calls: &atomic.Int64{}, behavior: behaviorRead})
			handler, err := graphql.NewHandler(service, options)
			require.Error(t, err)
			require.Nil(t, handler)
		})
	}
}
