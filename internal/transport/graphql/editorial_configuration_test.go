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
		{name: "tag writes", configure: func(options *graphql.Options) {
			options.TagWrites = new(application.TagWriteService)
		}},
		{name: "tag creation", configure: func(options *graphql.Options) {
			options.TagCreation = new(application.TagCreationService)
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
