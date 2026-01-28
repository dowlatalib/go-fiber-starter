package storage

import (
	"context"
	"io"
	"time"
)

// UploadParams contains parameters for uploading a file
type UploadParams struct {
	Reader      io.Reader
	Size        int64
	FileName    string
	ContentType string
	ObjectName  string            // Optional: custom object name
	Folder      string            // Optional: folder/prefix for the file
	Metadata    map[string]string // Optional: custom metadata
}

// UploadResult contains the result of a file upload
type UploadResult struct {
	ObjectName  string `json:"object_name"`
	Size        int64  `json:"size"`
	ETag        string `json:"etag"`
	BucketName  string `json:"bucket_name"`
	ContentType string `json:"content_type"`
	FileName    string `json:"file_name"`
	URL         string `json:"url,omitempty"`
}

// FileInfo contains information about a file
type FileInfo struct {
	ObjectName   string            `json:"object_name"`
	Size         int64             `json:"size"`
	ContentType  string            `json:"content_type"`
	ETag         string            `json:"etag"`
	LastModified time.Time         `json:"last_modified"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Storage defines the interface for file storage operations
type Storage interface {
	// UploadFile uploads a file
	UploadFile(ctx context.Context, params UploadParams) (*UploadResult, error)

	// DownloadFile downloads a file
	DownloadFile(ctx context.Context, objectName string) (io.ReadCloser, *FileInfo, error)

	// DeleteFile deletes a file
	DeleteFile(ctx context.Context, objectName string) error

	// DeleteFiles deletes multiple files
	DeleteFiles(ctx context.Context, objectNames []string) error

	// GetFileInfo gets file information
	GetFileInfo(ctx context.Context, objectName string) (*FileInfo, error)

	// FileExists checks if a file exists
	FileExists(ctx context.Context, objectName string) (bool, error)

	// GetPresignedURL generates a presigned URL for downloading
	GetPresignedURL(ctx context.Context, objectName string, expiry time.Duration) (string, error)

	// GetPresignedUploadURL generates a presigned URL for uploading
	GetPresignedUploadURL(ctx context.Context, objectName string, expiry time.Duration) (string, error)

	// ListFiles lists files with a prefix
	ListFiles(ctx context.Context, prefix string, recursive bool) ([]*FileInfo, error)

	// CopyFile copies a file
	CopyFile(ctx context.Context, srcObject, dstObject string) (*FileInfo, error)
}

// Ensure MinioStorage implements Storage interface
var _ Storage = (*MinioStorage)(nil)

// Common content types
const (
	ContentTypeJPEG = "image/jpeg"
	ContentTypePNG  = "image/png"
	ContentTypeGIF  = "image/gif"
	ContentTypeWebP = "image/webp"
	ContentTypePDF  = "application/pdf"
	ContentTypeJSON = "application/json"
	ContentTypeText = "text/plain"
	ContentTypeHTML = "text/html"
	ContentTypeCSV  = "text/csv"
	ContentTypeZip  = "application/zip"
	ContentTypeOctetStream = "application/octet-stream"
)

// GetContentTypeByExtension returns content type based on file extension
func GetContentTypeByExtension(ext string) string {
	contentTypes := map[string]string{
		".jpg":  ContentTypeJPEG,
		".jpeg": ContentTypeJPEG,
		".png":  ContentTypePNG,
		".gif":  ContentTypeGIF,
		".webp": ContentTypeWebP,
		".pdf":  ContentTypePDF,
		".json": ContentTypeJSON,
		".txt":  ContentTypeText,
		".html": ContentTypeHTML,
		".htm":  ContentTypeHTML,
		".csv":  ContentTypeCSV,
		".zip":  ContentTypeZip,
	}

	if ct, ok := contentTypes[ext]; ok {
		return ct
	}
	return ContentTypeOctetStream
}

// AllowedImageTypes returns allowed image content types
func AllowedImageTypes() []string {
	return []string{
		ContentTypeJPEG,
		ContentTypePNG,
		ContentTypeGIF,
		ContentTypeWebP,
	}
}

// IsAllowedImageType checks if a content type is an allowed image type
func IsAllowedImageType(contentType string) bool {
	for _, t := range AllowedImageTypes() {
		if t == contentType {
			return true
		}
	}
	return false
}

// MaxFileSizes defines maximum file sizes for different types
var MaxFileSizes = map[string]int64{
	"image":    5 * 1024 * 1024,   // 5MB
	"document": 10 * 1024 * 1024,  // 10MB
	"video":    100 * 1024 * 1024, // 100MB
	"default":  10 * 1024 * 1024,  // 10MB
}
