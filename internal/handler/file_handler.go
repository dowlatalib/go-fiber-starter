package handler

import (
	"io"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/yourusername/go-fiber-starter/internal/middleware"
	"github.com/yourusername/go-fiber-starter/internal/service"
	"github.com/yourusername/go-fiber-starter/internal/storage"
	"github.com/yourusername/go-fiber-starter/pkg/response"
)

// FileHandler handles file upload/download endpoints
type FileHandler struct {
	fileService *service.FileService
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileService *service.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// Upload handles file upload
// @Summary      Upload a file
// @Description  Upload a file to storage
// @Tags         Files
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        file formData file true "File to upload"
// @Param        folder formData string false "Folder to upload to"
// @Success      201 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/files/upload [post]
func (h *FileHandler) Upload(c *fiber.Ctx) error {
	user := middleware.GetAuthenticatedUser(c)
	if user == nil {
		return response.Unauthorized(c)
	}

	// Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		return response.BadRequest(c, "No file provided")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "Failed to open file")
	}
	defer src.Close()

	// Get folder from form
	folder := c.FormValue("folder", "uploads")

	// Upload file
	result, err := h.fileService.Upload(c.Context(), &service.UploadFileRequest{
		File:         src,
		Header:       file,
		UserID:       user.ID.String(),
		Folder:       folder,
		AllowedTypes: nil, // Allow all types
		MaxSize:      50 * 1024 * 1024, // 50MB max
	})
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result, "File uploaded successfully")
}

// UploadImage handles image upload with validation
// @Summary      Upload an image
// @Description  Upload an image file with type validation
// @Tags         Files
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        file formData file true "Image file to upload"
// @Param        folder formData string false "Folder to upload to"
// @Success      201 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/files/upload/image [post]
func (h *FileHandler) UploadImage(c *fiber.Ctx) error {
	user := middleware.GetAuthenticatedUser(c)
	if user == nil {
		return response.Unauthorized(c)
	}

	file, err := c.FormFile("file")
	if err != nil {
		return response.BadRequest(c, "No file provided")
	}

	src, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "Failed to open file")
	}
	defer src.Close()

	folder := c.FormValue("folder", "images")

	result, err := h.fileService.Upload(c.Context(), &service.UploadFileRequest{
		File:         src,
		Header:       file,
		UserID:       user.ID.String(),
		Folder:       folder,
		AllowedTypes: storage.AllowedImageTypes(),
		MaxSize:      5 * 1024 * 1024, // 5MB max for images
	})
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result, "Image uploaded successfully")
}

// Download handles file download
// @Summary      Download a file
// @Description  Download a file from storage
// @Tags         Files
// @Security     BearerAuth
// @Produce      octet-stream
// @Param        object_name query string true "Object name"
// @Success      200 {file} binary
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Failure      404 {object} response.Response
// @Router       /api/v1/files/download [get]
func (h *FileHandler) Download(c *fiber.Ctx) error {
	objectName := c.Query("object_name")
	if objectName == "" {
		return response.BadRequest(c, "Object name is required")
	}

	reader, info, err := h.fileService.Download(c.Context(), objectName)
	if err != nil {
		return response.NotFound(c, "File not found")
	}
	defer reader.Close()

	c.Set("Content-Type", info.ContentType)
	c.Set("Content-Length", strconv.FormatInt(info.Size, 10))
	c.Set("Content-Disposition", "attachment; filename=\""+info.ObjectName+"\"")

	return c.SendStream(reader)
}

// GetPresignedURL generates a presigned URL for downloading
// @Summary      Get presigned URL
// @Description  Generate a presigned URL for downloading a file
// @Tags         Files
// @Security     BearerAuth
// @Produce      json
// @Param        object_name query string true "Object name"
// @Param        expiry query int false "Expiry in minutes (default 15)"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/files/presigned [get]
func (h *FileHandler) GetPresignedURL(c *fiber.Ctx) error {
	objectName := c.Query("object_name")
	if objectName == "" {
		return response.BadRequest(c, "Object name is required")
	}

	expiryMinutes := c.QueryInt("expiry", 15)
	expiry := time.Duration(expiryMinutes) * time.Minute

	url, err := h.fileService.GetPresignedURL(c.Context(), objectName, expiry)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, fiber.Map{
		"url":        url,
		"expires_in": expiryMinutes * 60,
	})
}

// GetPresignedUploadURL generates a presigned URL for direct upload
// @Summary      Get presigned upload URL
// @Description  Generate a presigned URL for direct upload
// @Tags         Files
// @Security     BearerAuth
// @Produce      json
// @Param        file_name query string true "File name"
// @Param        folder query string false "Folder to upload to"
// @Param        expiry query int false "Expiry in minutes (default 15)"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/files/presigned/upload [get]
func (h *FileHandler) GetPresignedUploadURL(c *fiber.Ctx) error {
	fileName := c.Query("file_name")
	if fileName == "" {
		return response.BadRequest(c, "File name is required")
	}

	folder := c.Query("folder", "uploads")
	expiryMinutes := c.QueryInt("expiry", 15)
	expiry := time.Duration(expiryMinutes) * time.Minute

	url, objectName, err := h.fileService.GetPresignedUploadURL(c.Context(), fileName, folder, expiry)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, fiber.Map{
		"upload_url":  url,
		"object_name": objectName,
		"expires_in":  expiryMinutes * 60,
	})
}

// Delete handles file deletion
// @Summary      Delete a file
// @Description  Delete a file from storage
// @Tags         Files
// @Security     BearerAuth
// @Produce      json
// @Param        object_name query string true "Object name"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/files [delete]
func (h *FileHandler) Delete(c *fiber.Ctx) error {
	objectName := c.Query("object_name")
	if objectName == "" {
		return response.BadRequest(c, "Object name is required")
	}

	if err := h.fileService.Delete(c.Context(), objectName); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, nil, "File deleted successfully")
}

// GetInfo gets file information
// @Summary      Get file info
// @Description  Get information about a file
// @Tags         Files
// @Security     BearerAuth
// @Produce      json
// @Param        object_name query string true "Object name"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Failure      404 {object} response.Response
// @Router       /api/v1/files/info [get]
func (h *FileHandler) GetInfo(c *fiber.Ctx) error {
	objectName := c.Query("object_name")
	if objectName == "" {
		return response.BadRequest(c, "Object name is required")
	}

	info, err := h.fileService.GetInfo(c.Context(), objectName)
	if err != nil {
		return response.NotFound(c, "File not found")
	}

	return response.Success(c, info)
}

// ListFiles lists files in a folder
// @Summary      List files
// @Description  List files in a folder
// @Tags         Files
// @Security     BearerAuth
// @Produce      json
// @Param        prefix query string false "Prefix/folder to list"
// @Param        recursive query bool false "List recursively"
// @Success      200 {object} response.Response
// @Failure      400 {object} response.Response
// @Failure      401 {object} response.Response
// @Router       /api/v1/files [get]
func (h *FileHandler) ListFiles(c *fiber.Ctx) error {
	prefix := c.Query("prefix", "")
	recursive := c.QueryBool("recursive", false)

	files, err := h.fileService.ListFiles(c.Context(), prefix, recursive)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, files)
}

// StreamFile streams a file for viewing (not downloading)
func (h *FileHandler) StreamFile(c *fiber.Ctx) error {
	objectName := c.Query("object_name")
	if objectName == "" {
		return response.BadRequest(c, "Object name is required")
	}

	reader, info, err := h.fileService.Download(c.Context(), objectName)
	if err != nil {
		return response.NotFound(c, "File not found")
	}
	defer reader.Close()

	c.Set("Content-Type", info.ContentType)
	c.Set("Content-Length", strconv.FormatInt(info.Size, 10))
	// inline disposition for viewing
	c.Set("Content-Disposition", "inline")

	_, err = io.Copy(c.Response().BodyWriter(), reader)
	return err
}
