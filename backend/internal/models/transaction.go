package models

import (
	"time"
)

type Transaction struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TxHash       string    `gorm:"uniqueIndex;not null" json:"tx_hash"`
	FromAddress  string    `gorm:"not null" json:"from_address"`
	ToAddress    string    `gorm:"not null" json:"to_address"`
	TokenAddress string    `json:"token_address"`
	Amount       string    `json:"amount"` // Store as string to preserve precision
	Type         string    `json:"type"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}
