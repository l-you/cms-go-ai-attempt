package config

import "net/url"

const (
	workerS3Endpoint   = "CMS_WORKER_S3_ENDPOINT"
	workerUploadBucket = "CMS_WORKER_S3_UPLOAD_BUCKET"
	workerBlobBucket   = "CMS_WORKER_S3_BLOB_BUCKET"
	workerS3Region     = "CMS_WORKER_S3_REGION"
	workerS3Access     = "CMS_WORKER_S3_ACCESS_KEY_ID"
	workerS3Signing    = "CMS_WORKER_S3_SECRET_ACCESS_KEY"
)

// LoadMediaWorker accepts the private database and storage credentials for media jobs.
func LoadMediaWorker(environment []string) (Worker, error) {
	values, err := parseKnownEnvironment(environment, knownMediaWorkerKey)
	if err != nil {
		return Worker{}, err
	}

	worker, err := loadWorkerStorage(values)
	if err != nil {
		return Worker{}, err
	}

	for _, key := range [...]string{
		workerS3Endpoint, workerUploadBucket, workerBlobBucket, workerS3Region, workerS3Access, workerS3Signing,
	} {
		if values[key] == "" {
			return Worker{}, fieldError(key)
		}
	}

	endpoint := values[workerS3Endpoint]

	parsed, err := url.Parse(endpoint)
	if err != nil || !validOrigin(parsed, endpoint, worker.Environment) {
		return Worker{}, fieldError(workerS3Endpoint)
	}

	worker.MediaStorage = MediaStorage{
		Endpoint: endpoint, Bucket: values[workerUploadBucket], Region: values[workerS3Region],
		AccessKey: Secret{text: values[workerS3Access]}, SecretKey: Secret{text: values[workerS3Signing]},
	}
	worker.MediaBlobBucket = values[workerBlobBucket]

	return worker, nil
}

func knownMediaWorkerKey(key string) bool {
	switch key {
	case workerS3Endpoint, workerUploadBucket, workerBlobBucket, workerS3Region, workerS3Access, workerS3Signing:
		return true
	default:
		return knownRetentionWorkerKey(key)
	}
}
