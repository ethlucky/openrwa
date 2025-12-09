package models

import (
	"time"
)

// FileUpload represents an uploaded file with integrity verification
type FileUpload struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	Filename         string    `json:"filename" gorm:"not null"`
	OriginalFilename string    `json:"original_filename" gorm:"not null"`
	URL              string    `json:"url" gorm:"type:text;not null"`
	StorageType      string    `json:"storage_type" gorm:"not null"` // marketing, trust, sensitive
	ContentType      string    `json:"content_type"`
	FileSize         int64     `json:"file_size" gorm:"not null"`
	SHA256Hash       string    `json:"sha256_hash" gorm:"size:64;not null;index"` // For integrity verification
	TxID             string    `json:"tx_id,omitempty"`                            // Arweave TX ID
	Bucket           string    `json:"bucket,omitempty"`                           // MinIO bucket
	UploadedBy       string    `json:"uploaded_by"`                                // Wallet address
	AssetID          *uint     `json:"asset_id,omitempty"`                         // Optional link to asset
	Category         string    `json:"category"`                                   // audit_report, legal_contract, etc.
	Metadata         string    `json:"metadata" gorm:"type:jsonb"`                 // Additional metadata
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
