package models

import (
	"time"
)

// Investment represents a user's investment in an asset
type Investment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	AssetID     uint      `gorm:"not null" json:"asset_id"`
	Amount      string    `gorm:"type:numeric;not null" json:"amount"` // Amount in payment token (e.g. USDC)
	TokenAmount string    `gorm:"type:numeric" json:"token_amount"`    // Amount of asset tokens minted
	Status      string    `gorm:"default:pending" json:"status"`       // pending, completed, failed
	TxHash      string    `json:"tx_hash"`                             // Blockchain transaction hash
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserAssetSignature tracks if a user has signed legal documents for an asset
type UserAssetSignature struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_asset" json:"user_id"`
	AssetID   uint      `gorm:"not null;uniqueIndex:idx_user_asset" json:"asset_id"`
	SignedAt  time.Time `gorm:"not null" json:"signed_at"`
	Signature string    `json:"signature"` // Digital signature or reference ID
	CreatedAt time.Time `json:"created_at"`
}
