package s3

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
)

// StaticUploadCredentials supplies the configured bucket-scoped credentials.
func StaticUploadCredentials(access, secret string) aws.CredentialsProviderFunc {
	var credentials aws.Credentials

	credentials.AccessKeyID, credentials.SecretAccessKey = access, secret

	return func(context.Context) (aws.Credentials, error) { return credentials, nil }
}
