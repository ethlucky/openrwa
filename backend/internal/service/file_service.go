package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type FileCategory string

const (
	CategoryMarketing FileCategory = "marketing"
	CategoryTrust     FileCategory = "trust"
	CategorySensitive FileCategory = "sensitive"
)

type StorageProvider interface {
	SaveFile(file *multipart.FileHeader) (string, error)
}

// StorageManager routes files to the correct provider based on category
type StorageManager struct {
	s3Public  StorageProvider
	s3Private StorageProvider
	arweave   StorageProvider
	local     *LocalFileStorage
}

func NewStorageManager(uploadDir, baseURL string) *StorageManager {
	// Base local storage for actually saving files to disk in MVP
	local := NewLocalFileStorage(uploadDir, baseURL)

	// Initialize MinIO Client
	// Hardcoded for MVP as per plan
	endpoint := "localhost:9000"
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin"
	useSSL := false

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})

	var s3PublicProvider StorageProvider
	var s3PrivateProvider StorageProvider

	if err != nil {
		fmt.Printf("Error initializing MinIO client: %v\n", err)
		// Fallback to local if MinIO fails
		s3PublicProvider = local
		s3PrivateProvider = local
	} else {
		s3PublicProvider = &MinIOProvider{client: minioClient, bucket: "rwa-public-assets", endpoint: endpoint, useSSL: useSSL}
		s3PrivateProvider = &MinIOProvider{client: minioClient, bucket: "rwa-private-docs", endpoint: endpoint, useSSL: useSSL}
	}

	return &StorageManager{
		s3Public:  s3PublicProvider,
		s3Private: s3PrivateProvider,
		arweave:   NewArweaveProvider(uploadDir),
		local:     local,
	}
}

func (m *StorageManager) SaveFile(file *multipart.FileHeader, category FileCategory) (string, error) {
	switch category {
	case CategoryMarketing:
		return m.s3Public.SaveFile(file)
	case CategoryTrust:
		return m.arweave.SaveFile(file)
	case CategorySensitive:
		return m.s3Private.SaveFile(file)
	default:
		return m.local.SaveFile(file)
	}
}

// --- MinIO Provider ---

type MinIOProvider struct {
	client   *minio.Client
	bucket   string
	endpoint string
	useSSL   bool
}

func (p *MinIOProvider) SaveFile(file *multipart.FileHeader) (string, error) {
	ctx := context.Background()

	// Ensure bucket exists
	err := p.client.MakeBucket(ctx, p.bucket, minio.MakeBucketOptions{})
	if err != nil {
		// Check to see if we already own this bucket (which happens if it exists)
		exists, errBucketExists := p.client.BucketExists(ctx, p.bucket)
		if errBucketExists == nil && exists {
			// Bucket already exists, we are good
		} else {
			return "", err
		}
	}

	// Set policy to public for public bucket
	if p.bucket == "rwa-public-assets" {
		policy := fmt.Sprintf(`{"Version": "2012-10-17","Statement": [{"Action": ["s3:GetObject"],"Effect": "Allow","Principal": {"AWS": ["*"]},"Resource": ["arn:aws:s3:::%s/*"],"Sid": ""}]}`, p.bucket)
		p.client.SetBucketPolicy(ctx, p.bucket, policy)
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	contentType := file.Header.Get("Content-Type")

	// Upload to MinIO
	info, err := p.client.PutObject(ctx, p.bucket, filename, src, file.Size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return "", err
	}

	// Return URL
	protocol := "http"
	if p.useSSL {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", protocol, p.endpoint, p.bucket, info.Key), nil
}

// --- Mock Providers ---

type ArweaveProvider struct {
	base *LocalFileStorage
}

func NewArweaveProvider(baseDir string) *ArweaveProvider {
	// Create a specific subdirectory for Arweave data to simulate a separate node storage
	arweaveDir := filepath.Join(baseDir, "arweave")
	return &ArweaveProvider{
		base: NewLocalFileStorage(arweaveDir, "http://localhost:1984"), // Simulating local Arweave gateway
	}
}

func (p *ArweaveProvider) SaveFile(file *multipart.FileHeader) (string, error) {
	// 1. Save to local "arweave" directory
	url, err := p.base.SaveFile(file)
	if err != nil {
		return "", err
	}

	// 2. Return a simulated Arweave URL (Transaction ID)
	// We extract the filename from the returned URL to use as the "TxID" for simulation
	// In reality, this would be the transaction ID from the Arweave network
	filename := filepath.Base(url)
	
	// If the user wants "Local Arweave", we can return a URL that points to our local gateway simulation
	// or strictly the ar:// protocol. Let's return the ar:// protocol as it's more "Arweave-native"
	// but we can also log the local HTTP path.
	
	return fmt.Sprintf("ar://%s", filename), nil
}

// --- Local Storage (Base Implementation) ---

type LocalFileStorage struct {
	UploadDir string
	BaseURL   string
}

func NewLocalFileStorage(uploadDir, baseURL string) *LocalFileStorage {
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}
	return &LocalFileStorage{
		UploadDir: uploadDir,
		BaseURL:   baseURL,
	}
}

func (s *LocalFileStorage) SaveFile(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Generate unique filename to prevent overwrites
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dstPath := filepath.Join(s.UploadDir, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s", s.BaseURL, filename), nil
}
