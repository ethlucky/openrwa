package models

import (
	"time"

	"gorm.io/gorm"
)

type DividendDistribution struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	AssetID uint  `json:"asset_id"`
	Asset   Asset `json:"asset" gorm:"foreignKey:AssetID"`

	DistributionID uint   `json:"distribution_id"` // On-chain ID
	Title          string `json:"title"`           // Title of the distribution (e.g. "Q4 2024 Dividends")
	TotalAmount    string `json:"total_amount"`    // In USDC units (e.g. 6 decimals)
	AmountPerToken string `json:"amount_per_token"`
	SnapshotTime   uint64 `json:"snapshot_time"`

	TxHash string `json:"tx_hash"`
	Status string `json:"status"` // pending, completed, failed
}

type DividendClaim struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `json:"user_id" gorm:"index"`
	AssetID        uint      `json:"asset_id" gorm:"index"`
	Asset          Asset     `json:"asset" gorm:"foreignKey:AssetID"`
	DistributionID uint      `json:"distribution_id"` // DB ID of the distribution
	Amount         string    `json:"amount"`          // Claimed amount in USDC
	TxHash         string    `json:"tx_hash"`         // Claim transaction hash
	ClaimedAt      time.Time `json:"claimed_at"`
}
