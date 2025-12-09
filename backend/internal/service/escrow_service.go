package service

import (
	"fmt"
	"math/big"
	"time"

	"rwa-backend/internal/models"

	"gorm.io/gorm"
)

// EscrowService handles escrow-related business logic
type EscrowService struct {
	db *gorm.DB
}

func NewEscrowService(db *gorm.DB) *EscrowService {
	return &EscrowService{db: db}
}

// EscrowConfig represents the configuration for an asset's escrow
type EscrowConfig struct {
	AssetID       uint      `json:"asset_id"`
	SoftCap       string    `json:"soft_cap"`
	HardCap       string    `json:"hard_cap"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	MinInvestment string    `json:"min_investment"`
	MaxInvestment string    `json:"max_investment"`
}

// EscrowStatus represents the current state of an escrow
type EscrowStatus struct {
	Status         string    `json:"status"` // not_started, active, soft_cap_reached, finalized, cancelled
	TotalRaised    string    `json:"total_raised"`
	SoftCap        string    `json:"soft_cap"`
	HardCap        string    `json:"hard_cap"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	InvestorCount  int       `json:"investor_count"`
	Progress       float64   `json:"progress"` // 0-100 percentage
	SoftCapReached bool      `json:"soft_cap_reached"`
	CanFinalize    bool      `json:"can_finalize"`
	CanRefund      bool      `json:"can_refund"`
}

// GetEscrowStatus returns the current escrow status for an asset
func (s *EscrowService) GetEscrowStatus(assetID uint) (*EscrowStatus, error) {
	var asset models.Asset
	if err := s.db.Preload("Tokenomics").First(&asset, assetID).Error; err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	// Get investment stats
	var stats struct {
		TotalRaised   float64
		InvestorCount int64
	}

	s.db.Table("investments").
		Select("COALESCE(SUM(CAST(amount AS numeric)), 0) as total_raised, COUNT(DISTINCT user_id) as investor_count").
		Where("asset_id = ? AND status IN ?", assetID, []string{"pending", "completed"}).
		Scan(&stats)

	// Calculate targets from tokenomics
	softCap := 0.0
	hardCap := 0.0
	if asset.Tokenomics.TotalSupply != "" && asset.Tokenomics.TokenPrice != "" {
		// Soft cap = 70% of total supply * token price (example)
		totalSupply, _ := new(big.Float).SetString(asset.Tokenomics.TotalSupply)
		tokenPrice, _ := new(big.Float).SetString(asset.Tokenomics.TokenPrice)
		if totalSupply != nil && tokenPrice != nil {
			total, _ := new(big.Float).Mul(totalSupply, tokenPrice).Float64()
			hardCap = total
			softCap = total * 0.7 // 70% soft cap
		}
	}

	// Determine status
	status := "active"
	now := time.Now()

	if asset.SalesStatus == "not_started" || asset.SalesStatus == "draft" {
		status = "not_started"
	} else if asset.SalesStatus == "cancelled" {
		status = "cancelled"
	} else if asset.SalesStatus == "finalized" || asset.SalesStatus == "closed" {
		status = "finalized"
	} else if stats.TotalRaised >= softCap {
		status = "soft_cap_reached"
	}

	// Calculate progress
	progress := 0.0
	if hardCap > 0 {
		progress = (stats.TotalRaised / hardCap) * 100
		if progress > 100 {
			progress = 100
		}
	}

	// Determine if refund is available
	canRefund := false
	if status == "cancelled" {
		canRefund = true
	} else if asset.EndDate != nil && now.After(*asset.EndDate) && stats.TotalRaised < softCap {
		canRefund = true
	}

	// Determine if can finalize
	canFinalize := false
	if status == "soft_cap_reached" || (asset.EndDate != nil && now.After(*asset.EndDate) && stats.TotalRaised >= softCap) {
		canFinalize = true
	}

	return &EscrowStatus{
		Status:         status,
		TotalRaised:    fmt.Sprintf("%.2f", stats.TotalRaised),
		SoftCap:        fmt.Sprintf("%.2f", softCap),
		HardCap:        fmt.Sprintf("%.2f", hardCap),
		StartTime:      getTimeOrZero(asset.StartDate),
		EndTime:        getTimeOrZero(asset.EndDate),
		InvestorCount:  int(stats.InvestorCount),
		Progress:       progress,
		SoftCapReached: stats.TotalRaised >= softCap,
		CanFinalize:    canFinalize,
		CanRefund:      canRefund,
	}, nil
}

// ConfigureEscrow configures the escrow parameters for an asset
func (s *EscrowService) ConfigureEscrow(config EscrowConfig) error {
	var asset models.Asset
	if err := s.db.First(&asset, config.AssetID).Error; err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	// Update asset with escrow config
	updates := map[string]interface{}{
		"start_date":   config.StartTime,
		"end_date":     config.EndTime,
		"sales_status": "fundraising",
	}

	return s.db.Model(&asset).Updates(updates).Error
}

// CancelSale cancels the sale, allowing refunds
func (s *EscrowService) CancelSale(assetID uint) error {
	return s.db.Model(&models.Asset{}).Where("id = ?", assetID).Update("sales_status", "cancelled").Error
}

// FinalizeSale marks the sale as finalized
func (s *EscrowService) FinalizeSale(assetID uint) error {
	return s.db.Model(&models.Asset{}).Where("id = ?", assetID).Update("sales_status", "closed").Error
}

// GetUserDeposit returns user's total deposit in an escrow
func (s *EscrowService) GetUserDeposit(assetID uint, userAddress string) (string, error) {
	var total struct {
		Amount float64
	}

	err := s.db.Table("investments").
		Select("COALESCE(SUM(CAST(amount AS numeric)), 0) as amount").
		Joins("JOIN users ON users.id = investments.user_id").
		Where("investments.asset_id = ? AND LOWER(users.wallet_address) = LOWER(?) AND investments.status IN ?",
			assetID, userAddress, []string{"pending", "completed"}).
		Scan(&total).Error

	if err != nil {
		return "0", err
	}

	return fmt.Sprintf("%.2f", total.Amount), nil
}

func getTimeOrZero(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
