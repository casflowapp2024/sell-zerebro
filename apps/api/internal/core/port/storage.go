package port

import "time"

// ObjectStorage abstracts S3-compatible object storage (Cloudflare R2 in prod, MinIO locally).
type ObjectStorage interface {
	Enabled() bool
	GeneratePresignedPutURL(key, contentType string, expiry time.Duration) (string, error)
	GeneratePresignedGetURL(key string, expiry time.Duration) (string, error)
	ResolvePublicURL(key string, fallbackExpiry time.Duration) string
	DeleteByPrefix(prefix string) error
}
