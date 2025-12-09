package models

import (
	"encoding/json"
	"time"
)

type ExpenseBudget struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	AssetID         uint      `json:"asset_id"`
	Category        string    `json:"category"`
	ItemName        string    `json:"item_name"`
	TotalAmount     float64   `json:"total_amount"`
	RemainingAmount float64   `json:"remaining_amount"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ExpenseRequest struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	AssetID         uint            `json:"asset_id"`
	BudgetID        uint            `json:"budget_id"`
	Purpose         string          `json:"purpose"`
	Amount          float64         `json:"amount"`
	VendorID        uint            `json:"vendor_id"`
	VendorName      string          `json:"vendor_name"`
	VendorAccount   json.RawMessage `json:"vendor_account" gorm:"type:jsonb"` // Changed to json.RawMessage
	InvoiceDocID    string          `json:"invoice_doc_id"`
	ContractDocID   string          `json:"contract_doc_id"`
	Type            string          `json:"type" gorm:"default:'OPERATIONAL'"` // 'OPERATIONAL' or 'SETTLEMENT'
	Status          string          `json:"status" gorm:"default:'PENDING'"`   // PENDING, APPROVED, REJECTED, PAID
	RejectionReason string          `json:"rejection_reason"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	// Relations
	Budget ExpenseBudget `gorm:"foreignKey:BudgetID" json:"budget"`
	Asset  Asset         `gorm:"foreignKey:AssetID" json:"asset"`
}

type AssetVendor struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AssetID       uint      `json:"asset_id"`
	Name          string    `json:"name"` // Vendor Name
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"`
	RoutingNumber string    `json:"routing_number"`
	CreatedAt     time.Time `json:"created_at"`
}
