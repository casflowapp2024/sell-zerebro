package s3

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"zerebro/internal/adapter/config"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// Client wraps an S3-compatible object store (Cloudflare R2 in prod, MinIO locally).
type Client struct {
	svc       *s3.S3
	bucket    string
	publicURL string
}

func New(cfg *config.Storage) *Client {
	if cfg.Bucket == "" {
		slog.Warn("S3 storage disabled: no bucket configured")
		return &Client{}
	}

	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	endpoint = strings.TrimSuffix(endpoint, "/"+cfg.Bucket)

	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String(cfg.Region),
		Endpoint:         aws.String(endpoint),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(cfg.AccessKey, cfg.SecretKey, ""),
	})
	if err != nil {
		slog.Warn("S3 storage disabled", "error", err)
		return &Client{}
	}

	slog.Info("S3 storage initialized", "bucket", cfg.Bucket, "endpoint", endpoint)
	return &Client{
		svc:       s3.New(sess),
		bucket:    cfg.Bucket,
		publicURL: strings.TrimRight(cfg.PublicURL, "/"),
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.svc != nil
}

func (c *Client) PutObject(ctx context.Context, key, contentType string, data []byte) error {
	if !c.Enabled() {
		return domain.ErrStorageNotConfigured
	}
	_, err := c.svc.PutObjectWithContext(ctx, &s3.PutObjectInput{
		Bucket:       aws.String(c.bucket),
		Key:          aws.String(key),
		Body:         bytes.NewReader(data),
		ContentType:  aws.String(contentType),
		CacheControl: aws.String(enums.ImageCacheControlImmutable),
	})
	if err != nil {
		return fmt.Errorf("s3: put object failed: %w", err)
	}
	return nil
}

func (c *Client) GeneratePresignedPutURL(key, contentType string, expiry time.Duration) (string, error) {
	if !c.Enabled() {
		return "", domain.ErrStorageNotConfigured
	}
	req, _ := c.svc.PutObjectRequest(&s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	})
	u, err := req.Presign(expiry)
	if err != nil {
		return "", fmt.Errorf("s3: presign PUT failed: %w", err)
	}
	return u, nil
}

func (c *Client) GeneratePresignedGetURL(key string, expiry time.Duration) (string, error) {
	if !c.Enabled() {
		return "", domain.ErrStorageNotConfigured
	}
	req, _ := c.svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	u, err := req.Presign(expiry)
	if err != nil {
		return "", fmt.Errorf("s3: presign GET failed: %w", err)
	}
	return u, nil
}

// ResolvePublicURL prefers the direct CDN URL (e.g. Cloudflare R2 custom domain)
// and falls back to a presigned GET URL when no public CDN domain is configured.
func (c *Client) ResolvePublicURL(key string, fallbackExpiry time.Duration) string {
	if key == "" {
		return ""
	}
	if c.publicURL != "" {
		return c.publicURL + "/" + strings.TrimLeft(key, "/")
	}
	u, err := c.GeneratePresignedGetURL(key, fallbackExpiry)
	if err != nil {
		slog.Warn("s3: failed resolving URL", "key", key, "error", err)
		return ""
	}
	return u
}

func (c *Client) DeleteByPrefix(prefix string) error {
	if !c.Enabled() {
		return nil
	}
	if prefix == "" {
		return fmt.Errorf("s3: delete by prefix requires a non-empty prefix")
	}

	var batch []*s3.ObjectIdentifier
	err := c.svc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
		Bucket: aws.String(c.bucket),
		Prefix: aws.String(prefix),
	}, func(page *s3.ListObjectsV2Output, _ bool) bool {
		for _, obj := range page.Contents {
			batch = append(batch, &s3.ObjectIdentifier{Key: obj.Key})
		}
		return true
	})
	if err != nil {
		return fmt.Errorf("s3: list objects failed: %w", err)
	}

	for start := 0; start < len(batch); start += enums.DeleteObjectsBatchSize {
		end := start + enums.DeleteObjectsBatchSize
		if end > len(batch) {
			end = len(batch)
		}
		_, err := c.svc.DeleteObjects(&s3.DeleteObjectsInput{
			Bucket: aws.String(c.bucket),
			Delete: &s3.Delete{Objects: batch[start:end], Quiet: aws.Bool(true)},
		})
		if err != nil {
			return fmt.Errorf("s3: delete objects failed: %w", err)
		}
	}
	return nil
}
