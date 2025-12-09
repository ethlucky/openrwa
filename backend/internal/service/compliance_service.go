package service

import (
	"context"
	"fmt"
	"math/big"

	"rwa-backend/internal/blockchain"
	"rwa-backend/internal/repository"
)

// ComplianceService handles on-chain compliance module configuration
type ComplianceService struct {
	blockchainService *blockchain.BlockchainService
	assetRepo         *repository.AssetRepository
}

// NewComplianceService creates a new compliance service
func NewComplianceService(bc *blockchain.BlockchainService, assetRepo *repository.AssetRepository) *ComplianceService {
	return &ComplianceService{
		blockchainService: bc,
		assetRepo:         assetRepo,
	}
}

// RestrictedCountriesRequest represents the request to set restricted countries
type RestrictedCountriesRequest struct {
	Countries []uint16 `json:"countries"` // ISO 3166-1 numeric country codes
}

// MaxBalanceRequest represents the request to set max balance
type MaxBalanceRequest struct {
	MaxBalance string `json:"max_balance"` // Max token balance as string (to handle large numbers)
}

// ComplianceConfig represents the current compliance configuration for an asset
type ComplianceConfig struct {
	AssetID             int      `json:"asset_id"`
	RestrictedCountries []uint16 `json:"restricted_countries"`
	MaxBalance          string   `json:"max_balance"`
}

// SetRestrictedCountries adds country restrictions for an asset's token
// Countries are specified by ISO 3166-1 numeric codes
// Special case: assetID == 0 means apply to ALL deployed assets (global restriction)
func (s *ComplianceService) SetRestrictedCountries(ctx context.Context, assetID int, countries []uint16) error {
	if s.blockchainService == nil {
		return fmt.Errorf("blockchain service not available")
	}

	if assetID == 0 {
		// Global restriction - apply to all deployed assets
		assets, err := s.assetRepo.FindByStatus("deployed")
		if err != nil {
			return fmt.Errorf("failed to get deployed assets: %w", err)
		}

		for _, asset := range assets {
			if asset.TokenAddress != "" {
				if err := s.blockchainService.BatchRestrictCountries(asset.TokenAddress, countries); err != nil {
					// Log error but continue with other assets
					fmt.Printf("Warning: failed to restrict countries for asset %d: %v\n", asset.ID, err)
				}
			}
		}
		return nil
	}

	// Single asset restriction
	asset, err := s.assetRepo.FindByID(uint(assetID))
	if err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	if asset.TokenAddress == "" {
		return fmt.Errorf("asset has no deployed token")
	}

	// Call blockchain to set restricted countries
	err = s.blockchainService.BatchRestrictCountries(asset.TokenAddress, countries)
	if err != nil {
		return fmt.Errorf("failed to restrict countries: %w", err)
	}

	return nil
}

// RemoveRestrictedCountries removes country restrictions for an asset's token
func (s *ComplianceService) RemoveRestrictedCountries(ctx context.Context, assetID int, countries []uint16) error {
	asset, err := s.assetRepo.FindByID(uint(assetID))
	if err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	if asset.TokenAddress == "" {
		return fmt.Errorf("asset has no deployed token")
	}

	err = s.blockchainService.BatchUnrestrictCountries(asset.TokenAddress, countries)
	if err != nil {
		return fmt.Errorf("failed to unrestrict countries: %w", err)
	}

	return nil
}

// SetMaxBalance sets the maximum token balance limit for an asset
func (s *ComplianceService) SetMaxBalance(ctx context.Context, assetID int, maxBalance *big.Int) error {
	asset, err := s.assetRepo.FindByID(uint(assetID))
	if err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	if asset.TokenAddress == "" {
		return fmt.Errorf("asset has no deployed token")
	}

	err = s.blockchainService.SetMaxBalance(asset.TokenAddress, maxBalance)
	if err != nil {
		return fmt.Errorf("failed to set max balance: %w", err)
	}

	return nil
}

// GetComplianceConfig retrieves current compliance configuration for an asset
func (s *ComplianceService) GetComplianceConfig(ctx context.Context, assetID int) (*ComplianceConfig, error) {
	asset, err := s.assetRepo.FindByID(uint(assetID))
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	config := &ComplianceConfig{
		AssetID:             assetID,
		RestrictedCountries: []uint16{},
		MaxBalance:          "0",
	}

	if asset.TokenAddress != "" {
		// Get max balance from blockchain
		maxBalance, err := s.blockchainService.GetMaxBalance(asset.TokenAddress)
		if err == nil && maxBalance != nil {
			config.MaxBalance = maxBalance.String()
		}
	}

	return config, nil
}
