package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yourusername/go-fiber-starter/internal/event"
	"github.com/yourusername/go-fiber-starter/internal/storage"
)

// FileService handles file operations
type FileService struct {
	storage    storage.Storage
	dispatcher *event.Dispatcher
}

// NewFileService creates a new file service
func NewFileService(storage storage.Storage, dispatcher *event.Dispatcher) *FileService {
	return &FileService{
		storage:    storage,
		dispatcher: dispatcher,
	}
}

// UploadFileRequest represents a file upload request
type UploadFileRequest struct {
	File        multipart.File
	Header      *multipart.FileHeader
	UserID      string
	Folder      string
	AllowedTypes []string
	MaxSize     int64
}

// UploadedFile represents an uploaded file response
type UploadedFile struct {
	ID          string    `json:"id"`
	FileName    string    `json:"file_name"`
	ObjectName  string    `json:"object_name"`
	Size        int64     `json:"size"`
	ContentType string    `json:"content_type"`
	URL         string    `json:"url,omitempty"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

// Upload uploads a file
func (s *FileService) Upload(ctx context.Context, req *UploadFileRequest) (*UploadedFile, error) {
	// Validate file size
	if req.MaxSize > 0 && req.Header.Size > req.MaxSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", req.MaxSize)
	}

	// Get content type
	contentType := req.Header.Header.Get("Content-Type")
	if contentType == "" {
		ext := path.Ext(req.Header.Filename)
		contentType = storage.GetContentTypeByExtension(ext)
	}

	// Validate content type if allowed types are specified
	if len(req.AllowedTypes) > 0 {
		allowed := false
		for _, t := range req.AllowedTypes {
			if strings.HasPrefix(contentType, t) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, fmt.Errorf("file type %s is not allowed", contentType)
		}
	}

	// Generate unique file ID
	fileID := uuid.New().String()

	// Generate object name
	ext := path.Ext(req.Header.Filename)
	folder := req.Folder
	if folder == "" {
		folder = "uploads"
	}
	objectName := fmt.Sprintf("%s/%s%s", folder, fileID, ext)

	// Upload to storage
	result, err := s.storage.UploadFile(ctx, storage.UploadParams{
		Reader:      req.File,
		Size:        req.Header.Size,
		FileName:    req.Header.Filename,
		ContentType: contentType,
		ObjectName:  objectName,
		Folder:      folder,
		Metadata: map[string]string{
			"original_name": req.Header.Filename,
			"user_id":       req.UserID,
			"file_id":       fileID,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Dispatch file uploaded event
	if s.dispatcher != nil {
		_ = s.dispatcher.DispatchFileUploaded(ctx, event.FileUploadedPayload{
			FileID:      fileID,
			FileName:    req.Header.Filename,
			FileSize:    result.Size,
			ContentType: contentType,
			BucketName:  result.BucketName,
			ObjectName:  result.ObjectName,
			UserID:      req.UserID,
		})
	}

	return &UploadedFile{
		ID:          fileID,
		FileName:    req.Header.Filename,
		ObjectName:  result.ObjectName,
		Size:        result.Size,
		ContentType: contentType,
		UploadedAt:  time.Now(),
	}, nil
}

// UploadFromReader uploads a file from an io.Reader
func (s *FileService) UploadFromReader(ctx context.Context, reader io.Reader, fileName string, size int64, contentType string, userID string, folder string) (*UploadedFile, error) {
	fileID := uuid.New().String()

	ext := path.Ext(fileName)
	if folder == "" {
		folder = "uploads"
	}
	objectName := fmt.Sprintf("%s/%s%s", folder, fileID, ext)

	result, err := s.storage.UploadFile(ctx, storage.UploadParams{
		Reader:      reader,
		Size:        size,
		FileName:    fileName,
		ContentType: contentType,
		ObjectName:  objectName,
		Folder:      folder,
		Metadata: map[string]string{
			"original_name": fileName,
			"user_id":       userID,
			"file_id":       fileID,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return &UploadedFile{
		ID:          fileID,
		FileName:    fileName,
		ObjectName:  result.ObjectName,
		Size:        result.Size,
		ContentType: contentType,
		UploadedAt:  time.Now(),
	}, nil
}

// Download downloads a file
func (s *FileService) Download(ctx context.Context, objectName string) (io.ReadCloser, *storage.FileInfo, error) {
	return s.storage.DownloadFile(ctx, objectName)
}

// Delete deletes a file
func (s *FileService) Delete(ctx context.Context, objectName string) error {
	return s.storage.DeleteFile(ctx, objectName)
}

// GetInfo gets file information
func (s *FileService) GetInfo(ctx context.Context, objectName string) (*storage.FileInfo, error) {
	return s.storage.GetFileInfo(ctx, objectName)
}

// GetPresignedURL generates a presigned URL for downloading
func (s *FileService) GetPresignedURL(ctx context.Context, objectName string, expiry time.Duration) (string, error) {
	if expiry == 0 {
		expiry = 15 * time.Minute
	}
	return s.storage.GetPresignedURL(ctx, objectName, expiry)
}

// GetPresignedUploadURL generates a presigned URL for direct upload
func (s *FileService) GetPresignedUploadURL(ctx context.Context, fileName string, folder string, expiry time.Duration) (string, string, error) {
	fileID := uuid.New().String()
	ext := path.Ext(fileName)
	if folder == "" {
		folder = "uploads"
	}
	objectName := fmt.Sprintf("%s/%s%s", folder, fileID, ext)

	if expiry == 0 {
		expiry = 15 * time.Minute
	}

	url, err := s.storage.GetPresignedUploadURL(ctx, objectName, expiry)
	if err != nil {
		return "", "", err
	}

	return url, objectName, nil
}

// ListFiles lists files in a folder
func (s *FileService) ListFiles(ctx context.Context, prefix string, recursive bool) ([]*storage.FileInfo, error) {
	return s.storage.ListFiles(ctx, prefix, recursive)
}

// CopyFile copies a file
func (s *FileService) CopyFile(ctx context.Context, srcObject, dstObject string) (*storage.FileInfo, error) {
	return s.storage.CopyFile(ctx, srcObject, dstObject)
}

// Exists checks if a file exists
func (s *FileService) Exists(ctx context.Context, objectName string) (bool, error) {
	return s.storage.FileExists(ctx, objectName)
}
