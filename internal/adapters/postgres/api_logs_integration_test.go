//go:build integration

package postgres_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/telemetry"
)

type apiLogs struct {
	mutex  sync.Mutex
	data   []byte
	memory chan struct{}
}

func (logs *apiLogs) Write(data []byte) (int, error) {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	logs.data = append(logs.data, data...)
	if bytes.Contains(logs.data, []byte(`"msg":"api.memory"`)) {
		select {
		case logs.memory <- struct{}{}:
		default:
		}
	}

	return len(data), nil
}

func (logs *apiLogs) String() string {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	return string(logs.data)
}

func assertMemorySnapshot(t *testing.T, output string) {
	t.Helper()

	for line := range strings.SplitSeq(output, "\n") {
		var event struct {
			Message  string           `json:"msg"`
			Snapshot telemetry.Memory `json:"snapshot"`
		}

		err := json.Unmarshal([]byte(line), &event)
		if err == nil && event.Message == "api.memory" {
			assert.Positive(t, event.Snapshot.HeapAllocBytes)
			assert.GreaterOrEqual(t, event.Snapshot.SysBytes, event.Snapshot.HeapSysBytes)
			assert.LessOrEqual(t, event.Snapshot.HeapReleasedBytes, event.Snapshot.HeapSysBytes)
			assert.Positive(t, event.Snapshot.MaxProcessors)

			return
		}
	}

	require.FailNow(t, "missing typed API memory snapshot")
}
