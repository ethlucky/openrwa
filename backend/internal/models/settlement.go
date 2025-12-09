package models

import (
	"time"

	"gorm.io/gorm"
)

type Settlement struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	AssetID uint `json:"asset_id"`

	Amount        float64 `json:"amount"`
	Beneficiary   string  `json:"beneficiary"`
	BankName      string  `json:"bank_name"`
	AccountNumber string  `json:"account_number"`
	RoutingNumber string  `json:"routing_number"`
	Reference     string  `json:"reference"`

	PSADocURL  string `json:"psa_doc_url"`
	WireDocURL string `json:"wire_doc_url"`
}
