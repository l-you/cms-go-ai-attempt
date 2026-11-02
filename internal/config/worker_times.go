package config

import (
	"time"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const (
	defaultWorkerLease     = 3 * time.Second
	defaultWorkerIdle      = 250 * time.Millisecond
	defaultWorkerError     = time.Second
	defaultWorkerStorage   = 3 * time.Second
	defaultWorkerClaim     = 30 * time.Second
	defaultWorkerOry       = 2 * time.Second
	maximumWorkerOperation = 5 * time.Second
	maximumWorkerClaim     = 2 * time.Minute
	minimumWorkerGrantMS   = 3
)

func workerTimes(values map[string]string, worker *Worker) error {
	duration, err := workerDuration(values, "CMS_WORKER_LEASE", defaultWorkerLease, time.Minute)
	if err != nil {
		return err
	}

	worker.Grant, err = jobs.NewLeaseDuration(duration)
	if err != nil || worker.Grant.Milliseconds() < minimumWorkerGrantMS {
		return fieldError("CMS_WORKER_LEASE")
	}

	for _, bound := range []struct {
		key      string
		target   *time.Duration
		fallback time.Duration
		maximum  time.Duration
	}{
		{"CMS_WORKER_IDLE_WAIT", &worker.IdleWait, defaultWorkerIdle, time.Minute},
		{"CMS_WORKER_ERROR_WAIT", &worker.ErrorWait, defaultWorkerError, time.Minute},
		{"CMS_WORKER_STORAGE_TIMEOUT", &worker.StorageTimeout, defaultWorkerStorage, maximumWorkerOperation},
		{"CMS_WORKER_CLAIM_TIMEOUT", &worker.ClaimTimeout, defaultWorkerClaim, maximumWorkerClaim},
		{"CMS_WORKER_ORY_TIMEOUT", &worker.OryTimeout, defaultWorkerOry, maximumWorkerOperation},
		{"CMS_WORKER_STARTUP_TIMEOUT", &worker.StartupTimeout, maximumWorkerOperation, maximumWorkerOperation},
	} {
		*bound.target, err = workerDuration(values, bound.key, bound.fallback, bound.maximum)
		if err != nil {
			return err
		}
	}

	if worker.ErrorWait < worker.IdleWait {
		return fieldError("CMS_WORKER_ERROR_WAIT")
	}

	return nil
}

func workerDuration(values map[string]string, key string, fallback, maximum time.Duration) (time.Duration, error) {
	text, present := values[key]
	if !present {
		return fallback, nil
	}

	value, err := time.ParseDuration(text)
	if err != nil || value < time.Millisecond || value > maximum || value%time.Millisecond != 0 {
		return 0, fieldError(key)
	}

	return value, nil
}
