package config

import (
	"net/url"
	"time"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const workerOryTimeoutKey = "CMS_WORKER_ORY_TIMEOUT"

// Worker is private composition configuration, separate from API and migrator credentials.
type Worker struct {
	Environment     Environment
	DatabaseURL     Secret
	OryAdminOrigin  Secret
	Grant           jobs.LeaseDuration
	IdleWait        time.Duration
	ErrorWait       time.Duration
	StorageTimeout  time.Duration
	ClaimTimeout    time.Duration
	OryTimeout      time.Duration
	StartupTimeout  time.Duration
	MediaStorage    MediaStorage
	MediaBlobBucket string
}

// String hides all private configuration when formatted.
func (Worker) String() string { return "[private worker configuration]" }

// GoString hides nested Go-syntax formatting.
func (Worker) GoString() string { return "[private worker configuration]" }

// LoadWorker accepts only private worker CMS keys and explicit credentials.
func LoadWorker(environment []string) (Worker, error) {
	values, err := parseKnownEnvironment(environment, knownWorkerKey)
	if err != nil {
		return Worker{}, err
	}

	worker, err := loadWorkerStorage(values)
	if err != nil {
		return Worker{}, err
	}

	origin, valid := authenticationOrigin(values["CMS_WORKER_ORY_ADMIN_ORIGIN"], Test)
	if !valid {
		return Worker{}, fieldError("CMS_WORKER_ORY_ADMIN_ORIGIN")
	}

	worker.OryAdminOrigin = Secret{text: origin.String()}

	return worker, nil
}

// LoadPostRetentionWorker validates a configuration with no Ory credentials.
func LoadPostRetentionWorker(environment []string) (Worker, error) {
	values, err := parseKnownEnvironment(environment, knownRetentionWorkerKey)
	if err != nil {
		return Worker{}, err
	}

	return loadWorkerStorage(values)
}

func knownRetentionWorkerKey(key string) bool {
	return key != "CMS_WORKER_ORY_ADMIN_ORIGIN" && key != workerOryTimeoutKey && knownWorkerKey(key)
}

func loadWorkerStorage(values map[string]string) (Worker, error) {
	mode, err := parseMode(values["CMS_ENV"])
	if err != nil {
		return Worker{}, err
	}

	database, err := workerDatabase(values)
	if err != nil {
		return Worker{}, err
	}

	var worker Worker

	worker.Environment, worker.DatabaseURL = mode, database

	err = workerTimes(values, &worker)
	if err != nil {
		return Worker{}, err
	}

	return worker, nil
}

func knownWorkerKey(key string) bool {
	switch key {
	case "CMS_ENV", "CMS_WORKER_DATABASE_URL", "CMS_WORKER_DATABASE_URL_FILE", "CMS_WORKER_ORY_ADMIN_ORIGIN":
		return true
	case "CMS_WORKER_LEASE", "CMS_WORKER_IDLE_WAIT", "CMS_WORKER_ERROR_WAIT", "CMS_WORKER_STORAGE_TIMEOUT":
		return true
	case "CMS_WORKER_CLAIM_TIMEOUT", workerOryTimeoutKey, "CMS_WORKER_STARTUP_TIMEOUT":
		return true
	default:
		return false
	}
}

func workerDatabase(values map[string]string) (Secret, error) {
	text, inline := values["CMS_WORKER_DATABASE_URL"]

	path, file := values["CMS_WORKER_DATABASE_URL_FILE"]
	if inline && file {
		return Secret{}, fieldError("CMS_WORKER_DATABASE_URL_FILE")
	}

	if file {
		var err error

		text, err = readSecretFile(path)
		if err != nil {
			return Secret{}, fieldError("CMS_WORKER_DATABASE_URL_FILE")
		}
	}

	parsed, err := url.Parse(text)
	if err != nil || !validWorkerDatabaseURL(parsed) {
		return Secret{}, fieldError("CMS_WORKER_DATABASE_URL")
	}

	return Secret{text: text}, nil
}

func validWorkerDatabaseURL(value *url.URL) bool {
	if !validDatabaseURL(value) || value.User == nil || value.User.Username() == "" {
		return false
	}

	parameters, err := url.ParseQuery(value.RawQuery)
	if err != nil {
		return false
	}

	for key, entries := range parameters {
		if len(entries) != 1 || !workerDatabaseKey(key) {
			return false
		}
	}

	return true
}

func workerDatabaseKey(key string) bool {
	switch key {
	case "sslmode", "sslrootcert", "sslcert", "sslkey", "sslpassword":
		return true
	default:
		return false
	}
}
