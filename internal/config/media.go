package config

import "net/url"

// MediaStorage configures direct-upload and HEAD access to one temporary object bucket.
type MediaStorage struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey Secret
	SecretKey Secret
}

func parseMediaStorage(values map[string]string, mode Environment) (MediaStorage, error) {
	keys := [...]string{
		"CMS_MEDIA_S3_ENDPOINT", "CMS_MEDIA_S3_BUCKET", "CMS_MEDIA_S3_REGION",
		"CMS_MEDIA_S3_ACCESS_KEY_ID", "CMS_MEDIA_S3_SECRET_ACCESS_KEY",
	}
	configured := 0

	for _, key := range keys {
		if values[key] != "" {
			configured++
		}
	}

	var storage MediaStorage

	if configured == 0 {
		return storage, nil
	}

	if configured != len(keys) {
		return storage, fieldError("incomplete media S3 configuration")
	}

	endpoint := values["CMS_MEDIA_S3_ENDPOINT"]

	parsed, err := url.Parse(endpoint)
	if err != nil || !validOrigin(parsed, endpoint, mode) {
		return storage, fieldError("CMS_MEDIA_S3_ENDPOINT")
	}

	return MediaStorage{
		Endpoint: endpoint, Bucket: values["CMS_MEDIA_S3_BUCKET"], Region: values["CMS_MEDIA_S3_REGION"],
		AccessKey: Secret{text: values["CMS_MEDIA_S3_ACCESS_KEY_ID"]},
		SecretKey: Secret{text: values["CMS_MEDIA_S3_SECRET_ACCESS_KEY"]},
	}, nil
}
