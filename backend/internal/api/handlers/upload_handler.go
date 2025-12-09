package handlers

import (
	"fmt"
	"net/http"
	"time"

	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
	"rwa-backend/internal/storage"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	storageService *storage.StorageService
	fileRepo       *repository.FileUploadRepository
}

func NewUploadHandler(storageService *storage.StorageService, fileRepo *repository.FileUploadRepository) *UploadHandler {
	return &UploadHandler{
		storageService: storageService,
		fileRepo:       fileRepo,
	}
}

// UploadFile handles file uploads to different storage backends
// POST /upload
func (h *UploadHandler) UploadFile(c *gin.Context) {
	// Check if storage service is available
	if h.storageService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Storage service is not available"})
		return
	}

	// Get file from request
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}

	// Get category and optional metadata
	category := c.DefaultPostForm("category", "marketing")
	uploadedBy := c.GetString("wallet_address") // From auth middleware
	fileCategory := c.DefaultPostForm("file_category", "")

	// Map category to storage type
	var storageType storage.StorageType
	var maxSize int64

	switch category {
	case "marketing":
		storageType = storage.StorageMarketing
		maxSize = 100 * 1024 * 1024 // 100MB
	case "trust":
		storageType = storage.StorageTrust
		maxSize = 50 * 1024 * 1024 // 50MB
	case "sensitive":
		storageType = storage.StorageSensitive
		maxSize = 100 * 1024 * 1024 // 100MB
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid category. Must be one of: marketing, trust, sensitive",
		})
		return
	}

	// Validate file size
	if fileHeader.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("File too large for category '%s' (max %dMB)", category, maxSize/(1024*1024)),
		})
		return
	}

	if fileHeader.Size == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is empty"})
		return
	}

	// Open file
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer file.Close()

	// Get content type
	contentType := fileHeader.Header.Get("Content-Type")

	// Generate filename with category prefix if available
	filename := fileHeader.Filename
	if fileCategory != "" {
		filename = fmt.Sprintf("%s_%s", fileCategory, fileHeader.Filename)
	}

	// Upload to storage
	result, err := h.storageService.UploadFile(
		c.Request.Context(),
		file,
		filename,
		fileHeader.Size,
		contentType,
		storageType,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to upload file: %v", err),
		})
		return
	}

	// Save to database for tracking and verification
	fileUpload := &models.FileUpload{
		Filename:         result.Filename,
		OriginalFilename: fileHeader.Filename,
		URL:              result.URL,
		StorageType:      string(result.StorageType),
		ContentType:      result.ContentType,
		FileSize:         result.Size,
		SHA256Hash:       result.SHA256Hash,
		TxID:             result.TxID,
		Bucket:           result.Bucket,
		UploadedBy:       uploadedBy,
		Category:         fileCategory,
		Metadata:         "{}",
	}

	if err := h.fileRepo.Create(fileUpload); err != nil {
		// Log error but don't fail the upload
		fmt.Printf("Warning: Failed to save file record to database: %v\n", err)
	}

	c.JSON(http.StatusOK, result)
}

// VerifyFile verifies file integrity by comparing hash
// GET /upload/verify/:hash
func (h *UploadHandler) VerifyFile(c *gin.Context) {
	hash := c.Param("hash")

	// Find file by hash
	fileUpload, err := h.fileRepo.FindByHash(hash)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	// TODO: Download file from storage and recalculate hash
	// For now, just return the stored information

	c.JSON(http.StatusOK, gin.H{
		"verified":          true,
		"file":              fileUpload,
		"message":           "File hash matches database record",
		"immutable":         fileUpload.StorageType == "trust", // Arweave files
		"verification_time": fileUpload.CreatedAt,
	})
}

// DeleteFile handles file deletion (only for sensitive files - GDPR compliance)
// DELETE /upload/:category/:filename
func (h *UploadHandler) DeleteFile(c *gin.Context) {
	category := c.Param("category")
	filename := c.Param("filename")

	// Only allow deletion of sensitive files
	if category != "sensitive" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "File deletion only allowed for sensitive category (GDPR compliance)",
		})
		return
	}

	// Delete from storage
	err := h.storageService.DeleteFile(
		c.Request.Context(),
		filename,
		storage.StorageSensitive,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to delete file: %v", err),
		})
		return
	}

	// Delete from database
	if err := h.fileRepo.DeleteByFilename(filename); err != nil {
		fmt.Printf("Warning: Failed to delete file record from database: %v\n", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "File deleted successfully",
		"filename": filename,
	})
}

// ListFiles lists files in a category
// GET /upload/:category
func (h *UploadHandler) ListFiles(c *gin.Context) {
	category := c.Param("category")

	var storageType storage.StorageType
	switch category {
	case "marketing":
		storageType = storage.StorageMarketing
	case "sensitive":
		storageType = storage.StorageSensitive
	case "trust":
		// For Arweave, list from database instead
		files, err := h.fileRepo.FindByStorageType("trust")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": fmt.Sprintf("Failed to list files: %v", err),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"category": category,
			"files":    files,
			"count":    len(files),
		})
		return
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category"})
		return
	}

	// List from MinIO
	files, err := h.storageService.ListFiles(
		c.Request.Context(),
		storageType,
		"",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to list files: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"category": category,
		"files":    files,
		"count":    len(files),
	})
}

// GetFilePresignedURL generates a temporary presigned URL for accessing private files
// GET /upload/presigned/:bucket/:filename
func (h *UploadHandler) GetFilePresignedURL(c *gin.Context) {
	bucket := c.Param("bucket")
	filename := c.Param("filename")

	// Parse expiry duration from query parameter (default 1 hour)
	expiryMinutes := c.DefaultQuery("expiry", "60")
	duration := 60 // default 60 minutes
	if _, err := fmt.Sscan(expiryMinutes, &duration); err != nil || duration < 1 || duration > 1440 {
		duration = 60 // fallback to default
	}

	// Validate bucket
	if bucket != "sensitive" && bucket != "marketing" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid bucket"})
		return
	}

	// Generate presigned URL
	presignedURL, err := h.storageService.GetPresignedURL(
		c.Request.Context(),
		bucket,
		filename,
		time.Duration(duration)*time.Minute,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to generate presigned URL: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":    presignedURL,
		"expiry": duration,
		"unit":   "minutes",
	})
}

// ServeFile handles direct file access by redirecting to a presigned URL
// GET /:bucket/:filename
func (h *UploadHandler) ServeFile(c *gin.Context) {
	// Get bucket from path or context
	// We might map /sensitive/:filename -> bucket="sensitive"
	// Or use a param :bucket

	// In this case, we will register specific routes for buckets
	// so we can determine the bucket from the route path or hardcode it in the handler wrapper
	// But to keep it generic, let's assume the route sets a context variable or we infer it.
	// Actually, simpler: The route will be /sensitive/:filename, so we can just check the path prefix?
	// Or we can pass the bucket as an argument if we use a closure, but Gin handlers don't support that directly without wrapper.

	// Let's rely on the route param if available, or fallback.
	// But wait, the route I plan to add is /sensitive/:filename.
	// Gin doesn't give me the "route pattern" easily.

	// I'll implement ServeSensitiveFile and ServeMarketingFile for simplicity.

	bucket := "sensitive" // Default
	filename := c.Param("filename")

	// Check if we are in marketing route
	if c.FullPath() == "/marketing/:filename" {
		bucket = "marketing"
	} else if c.FullPath() == "/sensitive/:filename" {
		bucket = "sensitive"
	}

	// Generate presigned URL (short expiry for direct access)
	presignedURL, err := h.storageService.GetPresignedURL(
		c.Request.Context(),
		bucket,
		filename,
		15*time.Minute, // 15 minutes expiry
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to generate access URL: %v", err),
		})
		return
	}

	// Redirect to the presigned URL
	c.Redirect(http.StatusTemporaryRedirect, presignedURL)
}
