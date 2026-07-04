package minio

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Storage wraps a MinIO client and the configured bucket name.
type Storage struct {
	client *minio.Client
	bucket string
}

// NewStorage creates a MinIO client and ensures the target bucket exists.
func NewStorage(endpoint, accessKey, secretKey, bucket string) (*Storage, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: false,
	})
	if err != nil {
		return nil, fmt.Errorf("minio: new client: %w", err)
	}

	s := &Storage{client: client, bucket: bucket}
	if err := s.ensureBucket(); err != nil {
		return nil, err
	}

	return s, nil
}

// Put uploads data to the configured bucket under the given object key.
func (s *Storage) Put(key string, data []byte, contentType string) error {
	reader := bytes.NewReader(data)
	_, err := s.client.PutObject(
		context.Background(),
		s.bucket,
		key,
		reader,
		int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return fmt.Errorf("minio: put %s: %w", key, err)
	}
	return nil
}

// Get retrieves the object stored at key and returns its raw bytes.
func (s *Storage) Get(key string) ([]byte, error) {
	obj, err := s.client.GetObject(
		context.Background(),
		s.bucket,
		key,
		minio.GetObjectOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("minio: get %s: %w", key, err)
	}
	defer obj.Close()

	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("minio: read %s: %w", key, err)
	}
	return data, nil
}

// BucketExists checks whether the configured bucket exists.
func (s *Storage) BucketExists(ctx context.Context) (bool, error) {
	return s.client.BucketExists(ctx, s.bucket)
}

// ensureBucket creates the configured bucket if it does not already exist.
func (s *Storage) ensureBucket() error {
	exists, err := s.client.BucketExists(context.Background(), s.bucket)
	if err != nil {
		return fmt.Errorf("minio: bucket check: %w", err)
	}
	if !exists {
		if err := s.client.MakeBucket(context.Background(), s.bucket, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("minio: create bucket %s: %w", s.bucket, err)
		}
	}
	return nil
}
