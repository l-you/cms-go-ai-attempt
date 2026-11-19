//go:build integration && resource

package ory_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type workerResourceReport struct {
	StartedAt     time.Time            `json:"startedAt"`
	ElapsedMS     int64                `json:"elapsedMs"`
	BinarySHA256  string               `json:"binarySha256"`
	GoVersion     string               `json:"goVersion"`
	OS            string               `json:"os"`
	Architecture  string               `json:"architecture"`
	Provisioned   int                  `json:"provisioned"`
	Deactivated   int                  `json:"deactivated"`
	KnownFailures int                  `json:"knownFailures"`
	Samples       []workerMemorySample `json:"samples"`
}

func TestIdentityWorkerResourceProbe(t *testing.T) {
	t.Parallel()

	require.Empty(t, os.Getenv("CMS_TEST_COVERAGE_DIR"), "resource probes require ordinary binaries")

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	process := startWorkerProcessEnvironment(t, []string{
		fixtureProductionEnvironment, "CMS_WORKER_DATABASE_URL=" + privateWorkerFixtureURL(t),
		"CMS_WORKER_ORY_ADMIN_ORIGIN=" + fixture.adminURL,
	})
	waitWorkerReady(t, process)

	binary, err := os.ReadFile("../../../bin/cms-worker")
	require.NoError(t, err)

	var report workerResourceReport

	report.StartedAt = time.Now().UTC()
	report.BinarySHA256 = fmt.Sprintf("%x", sha256.Sum256(binary))
	report.GoVersion, report.OS, report.Architecture = runtime.Version(), runtime.GOOS, runtime.GOARCH
	report.Samples = append(report.Samples, observeWorkerMemory(t, process))

	for range 4 {
		for range 5 {
			measureWorkerIdentityRound(t, fixture, &report)
		}

		report.Samples = append(report.Samples, observeWorkerMemory(t, process))
	}

	report.ElapsedMS = time.Since(report.StartedAt).Milliseconds()

	require.NoError(t, process.stop(t))
	require.Equal(t, 20, report.Provisioned)
	require.Equal(t, 20, report.Deactivated)
	require.Equal(t, 20, report.KnownFailures)
	require.Len(t, report.Samples, 5)
	require.False(t, process.logs.contains("worker.poll_failures"))

	encoded, err := json.MarshalIndent(report, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile("../../../docs/reports/p03-worker-resource.json",
		append(encoded, '\n'), fixturePermissions))
}

func measureWorkerIdentityRound(t *testing.T, fixture *oryFixture, report *workerResourceReport) {
	t.Helper()

	work := queuePollProvision(t, fixture)
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 1)

	report.Provisioned++

	remote, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found)
	_, err = fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET active = false WHERE ory_identity_id = $1", remote.String())
	require.NoError(t, err)
	disable := queuePollDeactivation(t, fixture, remote.String())
	waitPollState(t, fixture, disable, jobs.Succeeded)
	requireNativeInactiveResourceTarget(t, fixture, remote.String())

	report.Deactivated++

	missing := fixture.response(t, fixture.adminURL+"/admin/identities/"+work.input.CommandID.String())
	require.Equal(t, http.StatusNotFound, missing.status)

	absent := queuePollDeactivation(t, fixture, work.input.CommandID.String())
	waitPollState(t, fixture, absent, jobs.Failed)

	var known bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.error_class = 2 AND job.attempt_count = 1 AND head.outcome = 4 "+
			"AND head.error_class = 2 AND head.finished_at = job.finished_at "+
			"FROM jobs job JOIN job_attempts head ON head.job_id = job.id WHERE job.id = $1", absent).Scan(&known)
	require.NoError(t, err)
	require.True(t, known, "absent target must commit known failure rather than expire or become unknown")

	report.KnownFailures++
}

func requireNativeInactiveResourceTarget(t *testing.T, fixture *oryFixture, target string) {
	t.Helper()

	reply := fixture.response(t, fixture.adminURL+"/admin/identities/"+target)
	require.Equal(t, http.StatusOK, reply.status)

	var identity struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &identity))
	require.Equal(t, target, identity.ID)
	require.Equal(t, "inactive", identity.State)
}
