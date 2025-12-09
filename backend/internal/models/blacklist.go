package models

import (
	"time"
)

// BlacklistType represents the type of blacklist entry
type BlacklistType string

const (
	BlacklistTypeWallet  BlacklistType = "wallet"
	BlacklistTypeCountry BlacklistType = "country"
)

// Blacklist represents a blocked entity (wallet address or country)
type Blacklist struct {
	ID        uint          `json:"id" gorm:"primaryKey"`
	Type      BlacklistType `json:"type" gorm:"not null"`  // "wallet" or "country"
	Value     string        `json:"value" gorm:"not null"` // wallet address or country code
	Reason    string        `json:"reason"`                // optional reason for blocking
	BlockedBy string        `json:"blocked_by"`            // admin who blocked
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}
