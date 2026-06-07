package minio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awscred "github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/kulichkoff/pastor/internal/config"
	"github.com/kulichkoff/pastor/internal/storage"
	"github.com/valkey-io/valkey-go"
)

type s3ContentStore struct {
	client *s3.Client
	bucket string
	cache  valkey.Client
	ttl    time.Duration

	maxCacheable int64
}

func contentCacheKey(key string) string { return "paste:content:" + key }

func NewS3ContentStore(cache valkey.Client, ttl time.Duration) (storage.ContentStore, error) {
	ctx := context.Background()
	s3Config := config.S3Conf()
	cfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithBaseEndpoint(s3Config.Endpoint),
		awsconfig.WithRegion(s3Config.Region),
		awsconfig.WithCredentialsProvider(awscred.NewStaticCredentialsProvider(
			s3Config.AccessKey, s3Config.SecretKey, "",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("unable to load S3 config: %w", err)
	}
	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})
	if err := createBucketIfNotExist(ctx, s3Client, s3Config.Bucket); err != nil {
		return nil, err
	}

	return &s3ContentStore{
		client:       s3Client,
		bucket:       s3Config.Bucket,
		cache:        cache,
		ttl:          ttl,
		maxCacheable: 24 * (1 << 20), // 24 MiB
	}, nil
}

func createBucketIfNotExist(ctx context.Context, client *s3.Client, bucket string) error {
	_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		// Check if the bucket already exists and is accessible - ok
		_, headErr := client.HeadBucket(ctx, &s3.HeadBucketInput{
			Bucket: aws.String(bucket),
		})
		if headErr == nil {
			// Bucket exists and is accessible, all good
			return nil
		}
		return fmt.Errorf("failed to create bucket: %w", err)
	}
	return nil
}

func (s *s3ContentStore) Put(ctx context.Context, key string, r io.Reader) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Key:    &key,
		Bucket: &s.bucket,
		Body:   r,
	})
	return err
}

func (s *s3ContentStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	val, err := s.cache.Do(ctx,
		s.cache.B().Get().Key(contentCacheKey(key)).Build(),
	).ToString()
	if err == nil {
		return io.NopCloser(strings.NewReader(val)), nil
	}

	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Key:    &key,
		Bucket: &s.bucket,
	})
	if err != nil {
		return nil, err
	}

	// Buffer only if small enough to cache
	if out.ContentLength != nil && *out.ContentLength > s.maxCacheable {
		return out.Body, nil // Streaming out directly, skipping cache
	}

	data, err := io.ReadAll(out.Body)
	out.Body.Close()
	if err != nil {
		return nil, err
	}

	// Populate cache, fire-and-forget
	go s.cache.Do(context.WithoutCancel(ctx),
		s.cache.B().Set().Key(contentCacheKey(key)).Value(string(data)).Ex(s.ttl).Build(),
	)

	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *s3ContentStore) Delete(ctx context.Context, key string) error {
	if err := s.cache.Do(ctx, s.cache.B().Delex().Key(contentCacheKey(key)).Build()).Error(); err != nil {
		return err
	}
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Key:    &key,
		Bucket: &s.bucket,
	})
	return err
}
