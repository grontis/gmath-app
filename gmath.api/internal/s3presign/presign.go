package s3presign

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Presigner generates pre-signed S3 PUT URLs for client-side uploads.
// The bucket is configured at construction time — the interface does not expose it.
type S3Presigner interface {
	PresignPutObject(ctx context.Context, key string, expires time.Duration) (string, error)
}

// AWSS3Presigner implements S3Presigner using the AWS SDK v2 s3.PresignClient.
type AWSS3Presigner struct {
	client *s3.PresignClient
	bucket string
}

// NewAWSS3Presigner creates an AWSS3Presigner that generates PUT URLs for the
// given bucket using the given S3 client.
func NewAWSS3Presigner(s3Client *s3.Client, bucket string) *AWSS3Presigner {
	return &AWSS3Presigner{
		client: s3.NewPresignClient(s3Client),
		bucket: bucket,
	}
}

// PresignPutObject generates a pre-signed HTTPS PUT URL for the given S3 key.
// The URL allows the holder to upload an object directly to S3 without AWS credentials.
func (p *AWSS3Presigner) PresignPutObject(ctx context.Context, key string, expires time.Duration) (string, error) {
	req, err := p.client.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return "", fmt.Errorf("s3presign: presign put object: %w", err)
	}
	return req.URL, nil
}
