package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/everFinance/goar"
	"github.com/everFinance/goar/types"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// StorageType defines the type of storage backend
type StorageType string

const (
	StorageMarketing StorageType = "marketing" // MinIO public bucket
	StorageTrust     StorageType = "trust"     // Arweave (immutable)
	StorageSensitive StorageType = "sensitive" // MinIO private bucket
)

// StorageService handles file uploads to different backends
type StorageService struct {
	minioClient      *minio.Client
	minioEndpoint    string
	minioUseSSL      bool
	arweaveGateway   string
	arweaveWalletJWK string // Arweave wallet JWK
}

// Config holds storage configuration
type Config struct {
	MinIOEndpoint    string
	MinIOAccessKey   string
	MinIOSecretKey   string
	MinIOUseSSL      bool
	ArweaveGateway   string // e.g., "https://arweave.net"
	ArweaveWalletJWK string // Base64-encoded Arweave wallet JWK
}

// NewStorageService creates a new storage service
func NewStorageService(cfg *Config) (*StorageService, error) {
	// Initialize MinIO client
	minioClient, err := minio.New(cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: cfg.MinIOUseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Test MinIO connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := minioClient.ListBuckets(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to MinIO: %w", err)
	}

	return &StorageService{
		minioClient:      minioClient,
		minioEndpoint:    cfg.MinIOEndpoint,
		minioUseSSL:      cfg.MinIOUseSSL,
		arweaveGateway:   cfg.ArweaveGateway,
		arweaveWalletJWK: cfg.ArweaveWalletJWK,
	}, nil
}

// UploadFile uploads a file to the appropriate storage backend
func (s *StorageService) UploadFile(ctx context.Context, file io.Reader, filename string, fileSize int64, contentType string, storageType StorageType) (*UploadResult, error) {
	switch storageType {
	case StorageMarketing:
		return s.uploadToMinIO(ctx, file, filename, fileSize, contentType, "marketing", true)
	case StorageTrust:
		return s.uploadToArweave(ctx, file, filename, fileSize, contentType)
	case StorageSensitive:
		return s.uploadToMinIO(ctx, file, filename, fileSize, contentType, "sensitive", false)
	default:
		return nil, fmt.Errorf("unknown storage type: %s", storageType)
	}
}

// UploadResult contains the result of a file upload
type UploadResult struct {
	URL         string      `json:"url"`
	Filename    string      `json:"filename"`
	Size        int64       `json:"size"`
	ContentType string      `json:"content_type"`
	StorageType StorageType `json:"storage_type"`
	TxID        string      `json:"tx_id,omitempty"`  // Arweave transaction ID
	Bucket      string      `json:"bucket,omitempty"` // MinIO bucket name
	SHA256Hash  string      `json:"sha256_hash"`      // File content hash for integrity verification
	UploadedAt  time.Time   `json:"uploaded_at"`
}

// uploadToMinIO uploads a file to MinIO
func (s *StorageService) uploadToMinIO(ctx context.Context, file io.Reader, filename string, fileSize int64, contentType string, bucket string, public bool) (*UploadResult, error) {
	// Generate unique filename
	ext := filepath.Ext(filename)
	name := filename[:len(filename)-len(ext)]
	// Simple sanitization: replace spaces with underscores, keep only alphanumeric and standard separators
	// For now, just use the name as is but maybe truncate if too long
	if len(name) > 50 {
		name = name[:50]
	}
	uniqueFilename := fmt.Sprintf("%s_%s_%d%s", name, uuid.New().String(), time.Now().Unix(), ext)

	// Read file into buffer to calculate hash and upload
	buffer := new(bytes.Buffer)
	if _, err := buffer.ReadFrom(file); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Calculate SHA256 hash
	hash := sha256.Sum256(buffer.Bytes())
	hashHex := hex.EncodeToString(hash[:])

	// Ensure bucket exists
	exists, err := s.minioClient.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		// Create bucket
		if err := s.minioClient.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}

		// Set bucket policy if public
		if public {
			policy := fmt.Sprintf(`{
				"Version": "2012-10-17",
				"Statement": [{
					"Effect": "Allow",
					"Principal": {"AWS": ["*"]},
					"Action": ["s3:GetObject"],
					"Resource": ["arn:aws:s3:::%s/*"]
				}]
			}`, bucket)
			if err := s.minioClient.SetBucketPolicy(ctx, bucket, policy); err != nil {
				return nil, fmt.Errorf("failed to set bucket policy: %w", err)
			}
		}
	}

	// Detect content type if not provided
	if contentType == "" {
		contentType = detectContentType(filename)
	}

	// Upload to MinIO
	uploadInfo, err := s.minioClient.PutObject(
		ctx,
		bucket,
		uniqueFilename,
		bytes.NewReader(buffer.Bytes()),
		int64(buffer.Len()),
		minio.PutObjectOptions{
			ContentType: contentType,
			UserMetadata: map[string]string{
				"original-filename": filename,
				"uploaded-at":       time.Now().Format(time.RFC3339),
				"sha256":            hashHex,
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to MinIO: %w", err)
	}

	// Construct URL
	protocol := "http"
	if s.minioUseSSL {
		protocol = "https"
	}
	url := fmt.Sprintf("%s://%s/%s/%s", protocol, s.minioEndpoint, bucket, uniqueFilename)

	return &UploadResult{
		URL:         url,
		Filename:    uniqueFilename,
		Size:        uploadInfo.Size,
		ContentType: contentType,
		StorageType: StorageType(bucket),
		Bucket:      bucket,
		SHA256Hash:  hashHex,
		UploadedAt:  time.Now(),
	}, nil
}

// uploadToArweave uploads a file to Arweave using Irys/Bundlr
func (s *StorageService) uploadToArweave(ctx context.Context, file io.Reader, filename string, fileSize int64, contentType string) (*UploadResult, error) {
	// Read file into buffer
	buffer := new(bytes.Buffer)
	if _, err := buffer.ReadFrom(file); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Calculate SHA256 hash
	hash := sha256.Sum256(buffer.Bytes())
	hashHex := hex.EncodeToString(hash[:])

	// Detect content type if not provided
	if contentType == "" {
		contentType = detectContentType(filename)
	}

	// Check if using arlocal (localhost)
	isLocal := false
	if s.arweaveGateway == "http://localhost:1984" || s.arweaveGateway == "http://127.0.0.1:1984" {
		isLocal = true
	}

	var txID string
	var err error

	if isLocal {
		// Upload directly to arlocal
		txID, err = s.uploadToArweaveDirect(ctx, buffer.Bytes(), filename, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload to arlocal: %w", err)
		}
	} else {
		// Upload to Irys (Arweave bundler)
		irysEndpoint := "https://node2.irys.xyz"
		txID, err = s.uploadToIrys(ctx, buffer.Bytes(), filename, contentType, irysEndpoint)
		if err != nil {
			return nil, fmt.Errorf("failed to upload to Arweave via Irys: %w", err)
		}
	}

	// Construct Arweave URL
	url := fmt.Sprintf("%s/%s", s.arweaveGateway, txID)

	return &UploadResult{
		URL:         url,
		Filename:    filename,
		Size:        int64(buffer.Len()),
		ContentType: contentType,
		StorageType: StorageTrust,
		TxID:        txID,
		SHA256Hash:  hashHex,
		UploadedAt:  time.Now(),
	}, nil
}

// uploadToArweaveDirect uploads directly to Arweave node (for arlocal)
func (s *StorageService) uploadToArweaveDirect(ctx context.Context, data []byte, filename string, contentType string) (string, error) {
	// 1. Initialize goar client
	wallet, err := goar.NewWalletFromPath("./arweave-keyfile.json", s.arweaveGateway)
	if err != nil {
		// Try loading from string if file fails (e.g. env var)
		if s.arweaveWalletJWK != "" {
			wallet, err = goar.NewWallet([]byte(s.arweaveWalletJWK), s.arweaveGateway)
		}
		if err != nil {
			return "", fmt.Errorf("failed to load wallet: %w", err)
		}
	}

	// 2. Mint tokens (only for arlocal)
	// We mint 1 AR to ensure we have enough balance
	mintURL := fmt.Sprintf("%s/mint/%s/1000000000000", s.arweaveGateway, wallet.Signer.Address)
	resp, err := http.Get(mintURL)
	if err != nil {
		fmt.Printf("Warning: Failed to mint tokens on arlocal: %v\n", err)
	} else {
		defer resp.Body.Close()
	}

	// 3. Create transaction
	tags := []types.Tag{
		{Name: "Content-Type", Value: contentType},
		{Name: "File-Name", Value: filename},
		{Name: "App-Name", Value: "RWA-Platform"},
	}

	tx, err := wallet.SendData(data, tags)
	if err != nil {
		return "", fmt.Errorf("failed to send data to arlocal: %w", err)
	}

	return tx.ID, nil
}

// uploadToIrys uploads data to Irys (Arweave bundler)
func (s *StorageService) uploadToIrys(ctx context.Context, data []byte, filename string, contentType string, endpoint string) (string, error) {
	// Read wallet from file or environment
	walletData, err := s.getArweaveWallet()
	if err != nil {
		return "", fmt.Errorf("failed to get Arweave wallet: %w", err)
	}

	// Create multipart request
	url := fmt.Sprintf("%s/tx", endpoint)

	// Create request body with metadata
	tags := []map[string]string{
		{"name": "Content-Type", "value": contentType},
		{"name": "File-Name", "value": filename},
		{"name": "App-Name", "value": "RWA-Platform"},
		{"name": "App-Version", "value": "1.0.0"},
	}

	// Prepare upload payload
	payload := map[string]interface{}{
		"data": data,
		"tags": tags,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", walletData))

	// Send request
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("irys upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.ID, nil
}

// getArweaveWallet retrieves the Arweave wallet
func (s *StorageService) getArweaveWallet() (string, error) {
	// Priority 1: Use wallet from config
	if s.arweaveWalletJWK != "" {
		return s.arweaveWalletJWK, nil
	}

	// Priority 2: Read from file
	walletPath := os.Getenv("ARWEAVE_WALLET_PATH")
	if walletPath == "" {
		walletPath = "./arweave-keyfile.json"
	}

	data, err := os.ReadFile(walletPath)
	if err != nil {
		return "", fmt.Errorf("failed to read wallet file: %w (set ARWEAVE_WALLET_PATH or provide wallet in config)", err)
	}

	return string(data), nil
}

// DeleteFile deletes a file (only allowed for sensitive storage - GDPR compliance)
func (s *StorageService) DeleteFile(ctx context.Context, filename string, storageType StorageType) error {
	// Only allow deletion from sensitive storage (GDPR compliance)
	if storageType != StorageSensitive {
		return fmt.Errorf("deletion only allowed for sensitive files (GDPR compliance)")
	}

	bucket := string(storageType)
	err := s.minioClient.RemoveObject(ctx, bucket, filename, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// ListFiles lists files in a bucket
func (s *StorageService) ListFiles(ctx context.Context, storageType StorageType, prefix string) ([]FileInfo, error) {
	var bucket string
	switch storageType {
	case StorageMarketing:
		bucket = "marketing"
	case StorageSensitive:
		bucket = "sensitive"
	case StorageTrust:
		// Arweave doesn't support listing, would need to maintain index in database
		return nil, fmt.Errorf("listing not supported for Arweave storage")
	default:
		return nil, fmt.Errorf("unknown storage type")
	}

	var files []FileInfo
	for object := range s.minioClient.ListObjects(ctx, bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}) {
		if object.Err != nil {
			return nil, fmt.Errorf("error listing objects: %w", object.Err)
		}

		files = append(files, FileInfo{
			Name:         object.Key,
			Size:         object.Size,
			LastModified: object.LastModified,
			ContentType:  object.ContentType,
		})
	}

	return files, nil
}

// GetPresignedURL generates a temporary presigned URL for accessing a private file
func (s *StorageService) GetPresignedURL(ctx context.Context, bucket, filename string, expiry time.Duration) (string, error) {
	// Generate presigned URL
	presignedURL, err := s.minioClient.PresignedGetObject(ctx, bucket, filename, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}

// GetFileURL returns the appropriate URL for a file based on storage type
// For public files (marketing), returns direct URL
// For private files (sensitive), generates a presigned URL valid for 1 hour
func (s *StorageService) GetFileURL(ctx context.Context, bucket, filename string, isPublic bool) (string, error) {
	if isPublic {
		// Return direct URL for public files
		protocol := "http"
		if s.minioUseSSL {
			protocol = "https"
		}
		return fmt.Sprintf("%s://%s/%s/%s", protocol, s.minioEndpoint, bucket, filename), nil
	}

	// Generate presigned URL for private files (valid for 1 hour)
	return s.GetPresignedURL(ctx, bucket, filename, time.Hour)
}

// FileInfo contains file metadata
type FileInfo struct {
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ContentType  string    `json:"content_type"`
}

// detectContentType determines content type from filename
func detectContentType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".mp3":
		return "audio/mpeg"
	case ".doc", ".docx":
		return "application/msword"
	case ".xls", ".xlsx":
		return "application/vnd.ms-excel"
	case ".zip":
		return "application/zip"
	case ".json":
		return "application/json"
	case ".txt":
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}
