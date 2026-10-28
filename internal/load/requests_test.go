package load_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestProbeRequestMix(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "/health/live", load.ProbeRequest(0).Path)
	assert.Equal(t, "/health/ready", load.ProbeRequest(1).Path)
	assert.Equal(t, "/graphql", load.ProbeRequest(2).Path)
	assert.Equal(t, http.MethodPost, load.ProbeRequest(3).Method)
	assert.Equal(t, http.MethodGet, load.ProbeRequest(4).Method)
}

func TestProbeResponseInvariants(t *testing.T) {
	t.Parallel()

	require.NoError(t, load.ValidateResponse(load.ProbeRequest(0), http.StatusOK, []byte(`{"status":"live"}`)))
	require.NoError(t, load.ValidateResponse(load.ProbeRequest(1), http.StatusOK, []byte(`{"status":"ready"}`)))
	require.Error(t, load.ValidateResponse(load.ProbeRequest(0), http.StatusOK, []byte(`{"status":"ready"}`)))
	require.Error(t, load.ValidateResponse(load.ProbeRequest(1), http.StatusServiceUnavailable, []byte(`{}`)))
	require.Error(t, load.ValidateResponse(load.ProbeRequest(2), http.StatusOK, []byte(`{"errors":[{}]}`)))
	require.Error(t, load.ValidateResponse(load.ProbeRequest(2), http.StatusOK, []byte(`{"data":{"publicLocales":[]}}`)))
}

func TestCompleteLocaleResponse(t *testing.T) {
	t.Parallel()

	body := []byte(completeLocaleResponse)
	require.NoError(t, load.ValidateResponse(load.ProbeRequest(2), http.StatusOK, body))

	for _, altered := range []string{
		strings.Replace(string(body), "UK_UA", "EN_US", 1),
		strings.Replace(string(body), `"isDefault":true`, `"isDefault":false`, 1),
		strings.Replace(string(body), `"English"`, `""`, 1),
	} {
		require.Error(t, load.ValidateResponse(load.ProbeRequest(2), http.StatusOK, []byte(altered)))
	}

	require.Error(t, load.ValidateResponse(load.ProbeRequest(0), http.StatusOK, []byte(`{`)))
}

const completeLocaleResponse = `{"data":{"publicLocales":[
 {"code":"EN_US","displayName":"English","isDefault":true},
 {"code":"UK_UA","displayName":"Українська","isDefault":false},
 {"code":"DE_DE","displayName":"Deutsch","isDefault":false},
 {"code":"HI_IN","displayName":"हिन्दी","isDefault":false},
 {"code":"JA_JP","displayName":"\u65e5\u672c\u8a9e","isDefault":false},
 {"code":"RU_RU","displayName":"Русский","isDefault":false},
 {"code":"FR_FR","displayName":"Français","isDefault":false},
 {"code":"ES_ES","displayName":"Español","isDefault":false}]}}`
