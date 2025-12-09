package models

import (
	"time"
)

type User struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	PrivyDID      string     `json:"privy_did" gorm:"column:privy_did;unique;not null"`
	WalletAddress string     `json:"wallet_address" gorm:"unique"`
	Email         string     `json:"email"`
	Role          string     `json:"role" gorm:"not null;default:'investor'"` // investor, issuer, admin, custodian
	KYCStatus     string     `json:"kyc_status" gorm:"not null;default:'pending'"`
	KYCVerifiedAt *time.Time `json:"kyc_verified_at"`
	Country       string     `json:"country"`
	IdentityHash  string     `json:"identity_hash"`
	IsWhitelisted bool       `json:"is_whitelisted" gorm:"default:false"`
	IsFrozen      bool       `json:"is_frozen" gorm:"default:false"`
	FrozenReason  string     `json:"frozen_reason"`
	LastLoginAt   time.Time  `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	// Investment Stats
	TotalInvested string `json:"total_invested" gorm:"default:'0'"` // Total amount invested in USDC
	TotalEarnings string `json:"total_earnings" gorm:"default:'0'"` // Total dividends claimed in USDC
}
