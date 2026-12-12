package quality_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/quality"
)

func TestArchitectureImportRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
		want []string
	}{
		{name: "standard library", path: "context", want: []string{}},
		{name: "own core", path: "github.com/RevoTale/cms-go/internal/core/content", want: []string{}},
		{name: "transport", path: "github.com/RevoTale/cms-go/internal/transport/graphql",
			want: []string{"github.com/RevoTale/cms-go/internal/transport/graphql"}},
		{name: "similar prefix", path: "github.com/RevoTale/cms-go/internal/coreevil",
			want: []string{"github.com/RevoTale/cms-go/internal/coreevil"}},
		{name: "pgx", path: "github.com/jackc/pgx/v5", want: []string{"github.com/jackc/pgx/v5"}},
		{name: "gqlgen", path: "github.com/99designs/gqlgen", want: []string{"github.com/99designs/gqlgen"}},
		{name: "test assertion", path: "github.com/stretchr/testify/assert",
			want: []string{"github.com/stretchr/testify/assert"}},
		{name: "unknown short import", path: "thirdparty", want: []string{"thirdparty"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			standard := map[string]bool{"context": true}
			assert.Equal(t, test.want, quality.ForbiddenCoreImports([]string{test.path}, standard))
		})
	}
}

func TestArchitectureActualCoreGraph(t *testing.T) {
	t.Parallel()

	command := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f",
		"{{if not .Standard}}{{.ImportPath}}{{end}}", "./...")
	command.Dir = "../core"
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)

	imports := strings.Fields(string(output))
	require.NotEmpty(t, imports, "the core dependency graph must not be empty")
	assert.Empty(t, quality.ForbiddenCoreImports(imports, map[string]bool{}))
}

func TestArchitectureActualAPIPublicAdapters(t *testing.T) {
	t.Parallel()

	command := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", "{{.ImportPath}}", "./cmd/cms-api")
	command.Dir = "../.."
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)

	const prefix = "github.com/RevoTale/cms-go/internal/adapters/"

	allowed := map[string]bool{
		prefix + "postgres":        true,
		prefix + "postgres/sqlgen": true,
		prefix + "ory/session":     true,
		prefix + "idnahost":        true,
		prefix + "markdown":        true,
		prefix + "s3":              true,
	}
	seen := make(map[string]bool)

	for dependency := range strings.FieldsSeq(string(output)) {
		if strings.HasPrefix(dependency, prefix) {
			seen[dependency] = true

			assert.True(t, allowed[dependency], "public API imported an unapproved adapter: %s", dependency)
		}
	}

	assert.Contains(t, seen, prefix+"postgres")
	assert.Contains(t, seen, prefix+"ory/session")
	assert.Contains(t, seen, prefix+"markdown")
	assert.Contains(t, seen, prefix+"idnahost")
	assert.Contains(t, seen, prefix+"s3")
}
