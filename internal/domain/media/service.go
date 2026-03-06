package media

import "context"

type UploadRequest struct {
	Filename    string
	ContentType string
	Bytes       []byte
	Alt         string
}

type Service interface {
	Upload(ctx context.Context, request UploadRequest) (mediaID string, err error)
}
