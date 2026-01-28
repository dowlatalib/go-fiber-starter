package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinioConfig holds Minio configuration
type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	UseSSL          bool
	Region          string
}

// MinioStorage implements file storage using Minio
type MinioStorage struct {
	client     *minio.Client
	bucketName string
	region     string
}

// NewMinioStorage creates a new Minio storage instance
func NewMinioStorage(cfg MinioConfig) (*MinioStorage, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Minio client: %w", err)
	}

	storage := &MinioStorage{
		client:     client,
		bucketName: cfg.BucketName,
		region:     cfg.Region,
	}

	// Ensure bucket exists
	ctx := context.Background()
	if err := storage.ensureBucket(ctx); err != nil {
		return nil, err
	}

	return storage, nil
}

// ensureBucket creates the bucket if it doesn't exist
func (s *MinioStorage) ensureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucketName)
	if err != nil {
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = s.client.MakeBucket(ctx, s.bucketName, minio.MakeBucketOptions{
			Region: s.region,
		})
		if err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return nil
}

// UploadFile uploads a file to Minio
func (s *MinioStorage) UploadFile(ctx context.Context, params UploadParams) (*UploadResult, error) {
	// Generate object name if not provided
	objectName := params.ObjectName
	if objectName == "" {
		ext := path.Ext(params.FileName)
		objectName = fmt.Sprintf("%s/%s%s", params.Folder, uuid.New().String(), ext)
	}

	// Clean object name
	objectName = strings.TrimPrefix(objectName, "/")

	// Upload the file
	info, err := s.client.PutObject(ctx, s.bucketName, objectName, params.Reader, params.Size, minio.PutObjectOptions{
		ContentType:  params.ContentType,
		UserMetadata: params.Metadata,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return &UploadResult{
		ObjectName:  objectName,
		Size:        info.Size,
		ETag:        info.ETag,
		BucketName:  s.bucketName,
		ContentType: params.ContentType,
		FileName:    params.FileName,
	}, nil
}

// DownloadFile downloads a file from Minio
func (s *MinioStorage) DownloadFile(ctx context.Context, objectName string) (io.ReadCloser, *FileInfo, error) {
	object, err := s.client.GetObject(ctx, s.bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get object: %w", err)
	}

	stat, err := object.Stat()
	if err != nil {
		object.Close()
		return nil, nil, fmt.Errorf("failed to get object stat: %w", err)
	}

	info := &FileInfo{
		ObjectName:   objectName,
		Size:         stat.Size,
		ContentType:  stat.ContentType,
		ETag:         stat.ETag,
		LastModified: stat.LastModified,
		Metadata:     stat.UserMetadata,
	}

	return object, info, nil
}

// DeleteFile deletes a file from Minio
func (s *MinioStorage) DeleteFile(ctx context.Context, objectName string) error {
	err := s.client.RemoveObject(ctx, s.bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}
	return nil
}

// DeleteFiles deletes multiple files from Minio
func (s *MinioStorage) DeleteFiles(ctx context.Context, objectNames []string) error {
	objectsCh := make(chan minio.ObjectInfo, len(objectNames))

	go func() {
		defer close(objectsCh)
		for _, name := range objectNames {
			objectsCh <- minio.ObjectInfo{Key: name}
		}
	}()

	errorCh := s.client.RemoveObjects(ctx, s.bucketName, objectsCh, minio.RemoveObjectsOptions{})

	var errs []string
	for e := range errorCh {
		errs = append(errs, fmt.Sprintf("%s: %v", e.ObjectName, e.Err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("failed to delete objects: %s", strings.Join(errs, "; "))
	}

	return nil
}

// GetFileInfo gets file information without downloading
func (s *MinioStorage) GetFileInfo(ctx context.Context, objectName string) (*FileInfo, error) {
	stat, err := s.client.StatObject(ctx, s.bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to stat object: %w", err)
	}

	return &FileInfo{
		ObjectName:   objectName,
		Size:         stat.Size,
		ContentType:  stat.ContentType,
		ETag:         stat.ETag,
		LastModified: stat.LastModified,
		Metadata:     stat.UserMetadata,
	}, nil
}

// FileExists checks if a file exists
func (s *MinioStorage) FileExists(ctx context.Context, objectName string) (bool, error) {
	_, err := s.client.StatObject(ctx, s.bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetPresignedURL generates a presigned URL for downloading
func (s *MinioStorage) GetPresignedURL(ctx context.Context, objectName string, expiry time.Duration) (string, error) {
	presignedURL, err := s.client.PresignedGetObject(ctx, s.bucketName, objectName, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return presignedURL.String(), nil
}

// GetPresignedUploadURL generates a presigned URL for uploading
func (s *MinioStorage) GetPresignedUploadURL(ctx context.Context, objectName string, expiry time.Duration) (string, error) {
	presignedURL, err := s.client.PresignedPutObject(ctx, s.bucketName, objectName, expiry)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned upload URL: %w", err)
	}
	return presignedURL.String(), nil
}

// ListFiles lists files with a prefix
func (s *MinioStorage) ListFiles(ctx context.Context, prefix string, recursive bool) ([]*FileInfo, error) {
	var files []*FileInfo

	objectCh := s.client.ListObjects(ctx, s.bucketName, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: recursive,
	})

	for object := range objectCh {
		if object.Err != nil {
			return nil, fmt.Errorf("error listing objects: %w", object.Err)
		}

		files = append(files, &FileInfo{
			ObjectName:   object.Key,
			Size:         object.Size,
			ContentType:  object.ContentType,
			ETag:         object.ETag,
			LastModified: object.LastModified,
		})
	}

	return files, nil
}

// CopyFile copies a file within Minio
func (s *MinioStorage) CopyFile(ctx context.Context, srcObject, dstObject string) (*FileInfo, error) {
	src := minio.CopySrcOptions{
		Bucket: s.bucketName,
		Object: srcObject,
	}

	dst := minio.CopyDestOptions{
		Bucket: s.bucketName,
		Object: dstObject,
	}

	info, err := s.client.CopyObject(ctx, dst, src)
	if err != nil {
		return nil, fmt.Errorf("failed to copy object: %w", err)
	}

	return &FileInfo{
		ObjectName:   dstObject,
		Size:         info.Size,
		ETag:         info.ETag,
		LastModified: info.LastModified,
	}, nil
}

// GetPublicURL returns the public URL for an object (if bucket is public)
func (s *MinioStorage) GetPublicURL(objectName string, endpoint string, useSSL bool) string {
	scheme := "http"
	if useSSL {
		scheme = "https"
	}

	u := &url.URL{
		Scheme: scheme,
		Host:   endpoint,
		Path:   path.Join(s.bucketName, objectName),
	}

	return u.String()
}

// BucketName returns the bucket name
func (s *MinioStorage) BucketName() string {
	return s.bucketName
}

// Client returns the underlying Minio client
func (s *MinioStorage) Client() *minio.Client {
	return s.client
}
