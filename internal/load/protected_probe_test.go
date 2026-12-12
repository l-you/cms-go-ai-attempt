package load_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/load"
)

func TestProtectedProbeRequiresLocalOriginAndPrincipal(t *testing.T) {
	t.Parallel()

	userID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)

	probe := load.ProtectedProbe{
		OryPublicOrigin: "http://127.0.0.1:4433",
		Expected:        load.ExpectedViewer{ID: userID, Role: identity.Editor},
		AdminExportPath: "",
	}
	require.NoError(t, probe.Validate())

	for _, origin := range []string{
		"", "https://example.test", "http://example.test:4433", "http://127.0.0.1:0",
		"http://127.0.0.1:80", "http://127.0.0.1:65536", "http://127.0.0.1:04433", "http://127.0.0.1:4433/",
		"http://127.0.0.1:4433?query", "http://127.0.0.1:4433#fragment",
		"http://forbidden@127.0.0.1:4433", "http://127.1:4433",
		"http://[::ffff:127.0.0.1]:4433", "HTTP://127.0.0.1:4433",
	} {
		probe.OryPublicOrigin = origin
		require.Error(t, probe.Validate())
	}

	probe.OryPublicOrigin = "http://[::1]:4433"
	require.NoError(t, probe.Validate())
	_, err = load.RunProtectedProbe(t.Context(), "", probe, http.DefaultClient)
	require.Error(t, err)
	_, err = load.RunProtectedProbe(t.Context(), "", probe, nil)
	require.Error(t, err)

	probe.AdminExportPath = "admin/out"
	require.Error(t, probe.Validate())
	probe.AdminExportPath = t.TempDir()
	require.NoError(t, probe.Validate())

	probe.Expected.Role = 0
	require.Error(t, probe.Validate())
}
