package models

import (
	"time"
)

type Order struct {
	ID           string    `gorm:"primaryKey" json:"id"`
	Maker        string    `gorm:"not null" json:"maker"`
	TokenAddress string    `gorm:"not null" json:"token_address"`
	Amount       float64   `gorm:"type:numeric" json:"amount"` // Simplified for MVP
	Price        float64   `gorm:"type:numeric" json:"price"`
	IsBuy        bool      `gorm:"not null" json:"is_buy"`
	Signature    string    `gorm:"not null" json:"signature"`
	Status       string    `gorm:"default:open" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
