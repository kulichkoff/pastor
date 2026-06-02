package minio

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awscred "github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/kulichkoff/pastor/internal/config"
	"github.com/kulichkoff/pastor/internal/storage"
)

type s3ContentStore struct {
	client *s3.Client
	bucket string
}

func NewS3ContentStore() (storage.ContentStore, error) {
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

	return &s3ContentStore{client: s3Client, bucket: s3Config.Bucket}, nil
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
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Key:    &key,
		Bucket: &s.bucket,
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}

func (s *s3ContentStore) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Key:    &key,
		Bucket: &s.bucket,
	})
	return err
}
