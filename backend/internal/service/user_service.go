package service

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"rwa-backend/internal/blockchain"
	"rwa-backend/internal/blockchain/services"
	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
)

type UserService struct {
	repo              repository.UserRepository
	adminService      *services.AdminService
	blockchainService *blockchain.BlockchainService
	assetRepo         *repository.AssetRepository
}

func NewUserService(repo repository.UserRepository, adminService *services.AdminService, blockchainService *blockchain.BlockchainService, assetRepo *repository.AssetRepository) *UserService {
	return &UserService{
		repo:              repo,
		adminService:      adminService,
		blockchainService: blockchainService,
		assetRepo:         assetRepo,
	}
}

func (s *UserService) RegisterUser(address string, email string) (*models.User, error) {
	user := &models.User{
		WalletAddress: address,
		Email:         email,
		KYCStatus:     "pending",
	}
	err := s.repo.Create(user)
	return user, err
}

func (s *UserService) GetUser(address string) (*models.User, error) {
	return s.repo.FindByAddress(address)
}

func (s *UserService) ListUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) UpdateKYC(address string, status string) error {
	user, err := s.repo.FindByAddress(address)
	if err != nil {
		return err
	}
	user.KYCStatus = status
	return s.repo.Update(user)
}

func (s *UserService) VerifyKYC(ctx context.Context, address string, country uint16) error {
	// 1. Ensure user exists in DB (create if not)
	user, err := s.repo.FindByAddress(address)
	if err != nil {
		fmt.Printf("[DEBUG] User not found for address %s, creating new user...\n", address)
		// User doesn't exist, create them
		user = &models.User{
			WalletAddress: address,
			KYCStatus:     "pending",
			// Generate a mock Privy DID for this user since they are being created via KYC flow
			// In production, user should already exist from login
			// Use timestamp to ensure uniqueness if multiple tests run
			PrivyDID: fmt.Sprintf("did:privy:mock:%s:%d", address, time.Now().UnixNano()),
		}
		if err := s.repo.Create(user); err != nil {
			fmt.Printf("[ERROR] Failed to create user: %v\n", err)
			return fmt.Errorf("failed to create user: %w", err)
		}
		fmt.Printf("[DEBUG] User created successfully: ID=%d\n", user.ID)
	} else {
		fmt.Printf("[DEBUG] User found: ID=%d, Current Status=%s\n", user.ID, user.KYCStatus)
	}

	// 2. Update KYC status and set verified timestamp
	now := time.Now()
	user.KYCStatus = "verified"
	user.KYCVerifiedAt = &now
	user.Country = fmt.Sprintf("%d", country)
	if err := s.repo.Update(user); err != nil {
		fmt.Printf("[ERROR] Failed to update KYC status: %v\n", err)
		return fmt.Errorf("failed to update KYC status in DB: %w", err)
	}
	fmt.Printf("[DEBUG] User KYC status updated to verified\n")

	// 3. Register on Blockchain (only if adminService is available)
	if s.adminService != nil {
		// Use a mock identity hash for now (in real world this comes from KYC provider)
		var identityHash [32]byte
		copy(identityHash[:], []byte("mock-identity-hash"))

		tx, err := s.adminService.AddToWhitelist(ctx, common.HexToAddress(address), country, identityHash)
		if err != nil {
			// SOFT ERROR: In dev/MVP, we might not have the blockchain running or contracts deployed.
			// We log the error but DO NOT fail the request, so the user is still marked as verified in DB.
			fmt.Printf("[WARNING] Failed to whitelist user on-chain (ignoring for MVP): %v\n", err)
		} else {
			fmt.Printf("User %s whitelisted on-chain. Tx: %s\n", address, tx.Hash().Hex())
		}
	} else {
		fmt.Printf("User %s KYC verified (blockchain service unavailable, skipped on-chain registration)\n", address)
	}

	// 4. Sync user to all deployed asset token whitelists
	if s.blockchainService != nil && s.assetRepo != nil {
		s.SyncUserToAssetWhitelists(address)
	}

	return nil
}

// SyncUserToAssetWhitelists adds a user to the whitelist of all deployed asset tokens
func (s *UserService) SyncUserToAssetWhitelists(userAddress string) {
	// Get all deployed assets
	assets, err := s.assetRepo.FindByStatus("deployed")
	if err != nil {
		fmt.Printf("[WARNING] Failed to get deployed assets for whitelist sync: %v\n", err)
		return
	}

	for _, asset := range assets {
		if asset.TokenAddress == "" {
			continue
		}

		txHash, err := s.blockchainService.AddToWhitelist(asset.TokenAddress, userAddress)
		if err != nil {
			fmt.Printf("[WARNING] Failed to whitelist user %s on asset %s: %v\n", userAddress, asset.Name, err)
		} else if txHash != "" {
			fmt.Printf("[INFO] User %s whitelisted on asset %s, tx: %s\n", userAddress, asset.Name, txHash)
		}
	}
}

// FreezeUser freezes a user account
func (s *UserService) FreezeUser(address string, reason string) error {
	user, err := s.repo.FindByAddress(address)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	user.IsFrozen = true
	user.FrozenReason = reason
	return s.repo.Update(user)
}

// UnfreezeUser unfreezes a user account
func (s *UserService) UnfreezeUser(address string) error {
	user, err := s.repo.FindByAddress(address)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	user.IsFrozen = false
	user.FrozenReason = ""
	return s.repo.Update(user)
}

// RecordUserClaim records a dividend claim and updates user stats
func (s *UserService) RecordUserClaim(userID uint, assetID uint, distributionID uint, amount string, txHash string) error {
	// 1. Create Claim Record
	claim := &models.DividendClaim{
		UserID:         userID,
		AssetID:        assetID,
		DistributionID: distributionID,
		Amount:         amount,
		TxHash:         txHash,
		ClaimedAt:      time.Now(),
	}

	if err := s.repo.CreateDividendClaim(claim); err != nil {
		return fmt.Errorf("failed to create claim record: %w", err)
	}

	// 2. Update User Total Earnings
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	currentEarnings := new(big.Float)
	// Check empty string before SetString to check valid float
	if user.TotalEarnings == "" {
		currentEarnings.SetFloat64(0)
	} else {
		_, ok := currentEarnings.SetString(user.TotalEarnings)
		if !ok {
			// If invalid, reset to 0
			currentEarnings.SetFloat64(0)
		}
	}

	claimAmount := new(big.Float)
	_, ok := claimAmount.SetString(amount)
	if !ok {
		return fmt.Errorf("invalid claim amount format: %s", amount)
	}

	newEarnings := new(big.Float).Add(currentEarnings, claimAmount)
	user.TotalEarnings = newEarnings.Text('f', 6) // 6 decimals precision

	if err := s.repo.Update(user); err != nil {
		return fmt.Errorf("failed to update user earnings: %w", err)
	}

	return nil
}

// GetUserClaims returns claim history for a user
func (s *UserService) GetUserClaims(userID uint) ([]models.DividendClaim, error) {
	return s.repo.FindClaimsByUserID(userID)
}
