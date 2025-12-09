package service

import (
	"encoding/json"
	"fmt"
	"log"
	stdmath "math"
	"math/big"
	"rwa-backend/internal/blockchain"
	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
	"time"

	"gorm.io/datatypes"
)

type AssetService struct {
	repo       *repository.AssetRepository
	blockchain *blockchain.BlockchainService
}

func NewAssetService(repo *repository.AssetRepository, blockchain *blockchain.BlockchainService) *AssetService {
	return &AssetService{
		repo:       repo,
		blockchain: blockchain,
	}
}

func (s *AssetService) CreateAsset(
	name, description, symbol, location, assetType, ownerAddress, totalSupply, nav string,
	spvName, spvRegNo, hardCap, softCap, tokenPrice string, decimals int, tokenName, tokenSymbol string,
	issuerSignature string, documentHashes map[string]string,
	images, documents []string,
	// Property Specs
	sqft, beds, baths, yearBuilt, lotSize int,
	// Operations
	occupancyRate, tenantProfile, propertyManager string,
	// Financials
	projectedAPY float64,
	purchasePrice, renovationReserve, operatingReserve, annualRent, annualExpenses float64,
	// Settlement
	settlementAmount float64,
	beneficiaryName, bankName, accountNumber, routingNumber, reference string,
	psaDocURL, wireDocURL string,
) (*models.Asset, error) {
	docHashesBytes, err := json.Marshal(documentHashes)
	if err != nil {
		return nil, err
	}

	asset := &models.Asset{
		Name:         name,
		Description:  description,
		Symbol:       symbol,
		Location:     location,
		AssetType:    assetType,
		OwnerAddress: ownerAddress,
		Tokenomics: models.Tokenomics{
			TotalSupply: totalSupply,
			NAV:         nav,
			HardCap:     hardCap,
			SoftCap:     softCap,
			TokenPrice:  tokenPrice,
			Decimals:    decimals,
			TokenName:   tokenName,
			TokenSymbol: tokenSymbol,
		},

		// SPV Legal Information
		SPVName:  spvName,
		SPVRegNo: spvRegNo,

		IssuerSignature: issuerSignature,
		DocumentHashes:  datatypes.JSON(docHashesBytes),

		Status:    "pending_admin", // Initial status pending admin approval
		Images:    images,
		Documents: documents,

		// Property Specs
		Sqft:      sqft,
		Beds:      beds,
		Baths:     baths,
		YearBuilt: yearBuilt,
		LotSize:   lotSize,

		// Operations
		OccupancyRate:   occupancyRate,
		TenantProfile:   tenantProfile,
		PropertyManager: propertyManager,

		// Financials
		ProjectedAPY:      projectedAPY,
		PurchasePrice:     purchasePrice,
		RenovationReserve: renovationReserve,
		OperatingReserve:  operatingReserve,
		AnnualRent:        annualRent,
		AnnualExpenses:    annualExpenses,
		// NOI is calculated on frontend
	}

	// Add Settlement info if provided
	if settlementAmount > 0 {
		asset.Settlement = &models.Settlement{
			Amount:        settlementAmount,
			Beneficiary:   beneficiaryName,
			BankName:      bankName,
			AccountNumber: accountNumber,
			RoutingNumber: routingNumber,
			Reference:     reference,
			PSADocURL:     psaDocURL,
			WireDocURL:    wireDocURL,
		}
	}

	err = s.repo.Create(asset)
	return asset, err
}

func (s *AssetService) ListAssets() ([]models.Asset, error) {
	return s.repo.FindAll()
}

func (s *AssetService) GetAssetsByOwner(ownerAddress string) ([]models.Asset, error) {
	return s.repo.FindByOwner(ownerAddress)
}

func (s *AssetService) GetPendingAssets() ([]models.Asset, error) {
	return s.repo.FindPendingReviewAssets()
}

func (s *AssetService) GetPendingCustodianAssets() ([]models.Asset, error) {
	return s.repo.FindByStatus("pending_custodian")
}

func (s *AssetService) GetAssetByID(id uint) (*models.Asset, error) {
	return s.repo.FindByID(id)
}

func (s *AssetService) UpdateAssetStatus(id uint, status, adminNotes string) error {
	return s.repo.UpdateStatus(id, status, adminNotes)
}

func (s *AssetService) UpdateAsset(id uint, updates map[string]interface{}) error {
	// Get existing asset to verify status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Only allow updates for rejected or pending_changes status
	if asset.Status != "rejected" && asset.Status != "pending_changes" {
		return fmt.Errorf("asset can only be updated when status is rejected or pending_changes")
	}

	// Reset status to pending when resubmitting
	updates["status"] = "pending"
	updates["admin_notes"] = "" // Clear previous admin notes

	return s.repo.Update(id, updates)
}

func (s *AssetService) DeleteAsset(id uint) error {
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Allow delete only if not in advanced stages
	// Allowed: pending, pending_admin, rejected, pending_changes
	// Not Allowed: pending_custodian, verified, approved, deployed
	allowedStatuses := map[string]bool{
		"pending":         true,
		"pending_admin":   true,
		"rejected":        true,
		"pending_changes": true,
	}

	if !allowedStatuses[asset.Status] {
		return fmt.Errorf("cannot delete asset in status: %s", asset.Status)
	}

	return s.repo.Delete(id)
}

func (s *AssetService) UpdateTokenomics(id uint, tokenomics *models.Tokenomics) error {
	return s.repo.UpdateTokenomics(id, tokenomics)
}

// GetAssetDividends returns all dividends for a specific asset
func (s *AssetService) GetAssetDividends(assetID uint) ([]models.DividendDistribution, error) {
	return s.repo.GetDividendDistributions(assetID)
}

// RecordDividendDistribution creates a new dividend record
func (s *AssetService) RecordDividendDistribution(assetID uint, title, amount, txHash string) error {
	// Calculating per-token amount requires total supply.
	// We can fetch asset to get total supply or just let frontend send it?
	// For simplicity, let's calculate it here if possible.
	asset, err := s.repo.FindByID(assetID)
	if err != nil {
		return err
	}

	totalSupplyStr := asset.Tokenomics.TotalSupply
	amountPerToken := "0"

	// Simple float calculation for display/record purpose (not precise on-chain logic)
	// Using big.Float for better precision if needed, or just float64 for MVP
	if totalSupplyStr != "" && totalSupplyStr != "0" {
		totalSupplyF, _ := new(big.Float).SetString(totalSupplyStr)
		amountF, _ := new(big.Float).SetString(amount)
		if totalSupplyF != nil && amountF != nil {
			perToken := new(big.Float).Quo(amountF, totalSupplyF)
			amountPerToken = perToken.Text('f', 6) // formatted string
		}
	}

	dist := &models.DividendDistribution{
		AssetID:        assetID,
		Title:          title,
		TotalAmount:    amount,
		TxHash:         txHash,
		Status:         "completed", // Assuming frontend calls this after success
		AmountPerToken: amountPerToken,
		CreatedAt:      time.Now(),
	}

	return s.repo.CreateDividendDistribution(dist)
}

func (s *AssetService) ListAssetsPaginated(page, limit int, status, owner, search string) ([]models.Asset, int64, error) {
	return s.repo.FindAllPaginated(page, limit, status, owner, search)
}

func (s *AssetService) GetCustodiedAssets(page, limit int) ([]models.Asset, int64, error) {
	return s.repo.FindCustodiedAssetsPaginated(page, limit)
}

// AdminPreliminaryReview handles admin preliminary review
func (s *AssetService) AdminPreliminaryReview(id uint, approved bool, notes string) error {
	// Get asset to verify current status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Only allow review for pending_admin status (or legacy pending)
	if asset.Status != "pending_admin" && asset.Status != "pending" {
		return fmt.Errorf("asset can only be reviewed when status is pending_admin, current status: %s", asset.Status)
	}

	return s.repo.AdminPreliminaryReview(id, approved, notes)
}

// CustodianVerify handles custodian verification
func (s *AssetService) CustodianVerify(id uint, attestationURL, hash, notes string) error {
	// Get asset to verify current status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Only allow verification for pending_custodian status
	if asset.Status != "pending_custodian" {
		return fmt.Errorf("asset can only be verified when status is pending_custodian, current status: %s", asset.Status)
	}

	// Require attestation
	if attestationURL == "" || hash == "" {
		return fmt.Errorf("attestation document and hash are required")
	}

	return s.repo.CustodianVerify(id, attestationURL, hash, notes)
}

// CustodianReject handles custodian rejection
func (s *AssetService) CustodianReject(id uint, notes string) error {
	// Get asset to verify current status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Only allow rejection for pending_custodian status
	if asset.Status != "pending_custodian" {
		return fmt.Errorf("asset can only be rejected when status is pending_custodian, current status: %s", asset.Status)
	}

	return s.repo.CustodianReject(id, notes)
}

// AdminApprove handles admin approval and Arweave upload
func (s *AssetService) AdminApprove(id uint) error {
	// Get asset to verify current status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Only allow approval for verified status
	if asset.Status != "verified" {
		return fmt.Errorf("asset can only be approved when status is verified, current status: %s", asset.Status)
	}

	// Mock Arweave Upload
	// In a real implementation, we would upload the documents here
	mockArweaveTxID := fmt.Sprintf("arweave_tx_%d_%d", id, time.Now().Unix())

	return s.repo.AdminApprove(id, mockArweaveTxID)
}

// AdminDeploy handles final admin deployment to blockchain
func (s *AssetService) AdminDeploy(id uint) error {
	// Get asset to verify current status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Only allow deployment for approved status
	if asset.Status != "approved" {
		return fmt.Errorf("asset can only be deployed when status is approved, current status: %s", asset.Status)
	}

	// Blockchain service is required for deployment
	if s.blockchain == nil {
		return fmt.Errorf("blockchain service not configured - cannot deploy")
	}

	// Execute real blockchain deployment (5-step flow)
	log.Printf("Starting blockchain deployment for asset ID %d", id)
	tokenAddress, err := s.blockchain.DeployAssetFlow(asset)
	if err != nil {
		return fmt.Errorf("blockchain deployment failed: %v", err)
	}

	log.Printf("Asset %d successfully deployed to address: %s", id, tokenAddress)

	// Update database with deployed address and status
	return s.repo.AdminDeploy(id, tokenAddress)
}

// UpdateSalesConfig updates sales configuration
func (s *AssetService) UpdateSalesConfig(id uint, startDate, endDate time.Time, minInv, maxInv, paymentToken string, chainID int) error {
	// Get asset to verify status
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if asset.Status != "deployed" {
		return fmt.Errorf("sales config can only be updated for deployed assets")
	}

	config := map[string]interface{}{
		"start_date":     startDate,
		"end_date":       endDate,
		"min_investment": minInv,
		"max_investment": maxInv,
		"payment_token":  paymentToken,
		"chain_id":       chainID,
	}

	return s.repo.UpdateSalesConfig(id, config)
}

// PublishAsset publishes the asset to the marketplace
func (s *AssetService) PublishAsset(id uint) error {
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if asset.Status != "deployed" {
		return fmt.Errorf("only deployed assets can be published")
	}

	if asset.StartDate == nil || asset.EndDate == nil {
		return fmt.Errorf("sales configuration incomplete: missing dates")
	}

	status := "fundraising"
	if asset.StartDate.After(time.Now()) {
		status = "scheduled"
	}

	return s.repo.PublishAsset(id, status)
}

// FinalizeSale triggers the settlement of funds
func (s *AssetService) FinalizeSale(id uint, amountStr string) error {
	asset, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if s.blockchain == nil {
		return fmt.Errorf("blockchain service not configured")
	}

	// Get decimals to convert amount string to big.Int
	decimals, err := s.blockchain.GetPaymentTokenDecimals(asset.TokenAddress)
	if err != nil {
		return fmt.Errorf("failed to get decimals: %v", err)
	}

	// Convert amount string to big.Float then to big.Int
	fAmount, _, err := big.ParseFloat(amountStr, 10, 0, big.ToNearestEven)
	if err != nil {
		return fmt.Errorf("invalid amount format: %v", err)
	}

	fDecimals := new(big.Float).SetFloat64(stdmath.Pow10(int(decimals)))
	fWei := new(big.Float).Mul(fAmount, fDecimals)

	amount := new(big.Int)
	fWei.Int(amount)

	return s.blockchain.FinalizeSale(asset.TokenAddress, amount)
}

// PauseAsset pauses the asset fundraising
func (s *AssetService) PauseAsset(id uint) (string, error) {
	log.Printf("PauseAsset: starting for asset ID %d", id)
	asset, err := s.repo.FindByID(id)
	if err != nil {
		log.Printf("PauseAsset: failed to find asset %d: %v", id, err)
		return "", err
	}

	if s.blockchain == nil {
		log.Printf("PauseAsset: blockchain service not configured")
		return "", fmt.Errorf("blockchain service not configured")
	}

	// Call blockchain pause
	log.Printf("PauseAsset: calling blockchain.PauseAsset for %s", asset.TokenAddress)
	txHash, err := s.blockchain.PauseAsset(asset.TokenAddress)
	if err != nil {
		log.Printf("PauseAsset: blockchain pause failed: %v", err)
		return "", fmt.Errorf("failed to pause asset on blockchain: %v", err)
	}

	// Update sales_status to paused (NOT status field)
	log.Printf("PauseAsset: updating sales_status to 'paused' for asset %d", id)
	if err := s.repo.PublishAsset(id, "paused"); err != nil {
		log.Printf("PauseAsset: failed to update sales_status: %v", err)
		return txHash, fmt.Errorf("blockchain pause succeeded but failed to update sales_status: %v", err)
	}

	log.Printf("PauseAsset: successfully paused asset %d, txHash=%s", id, txHash)
	return txHash, nil
}

// UnpauseAsset unpauses the asset fundraising
func (s *AssetService) UnpauseAsset(id uint) (string, error) {
	log.Printf("UnpauseAsset: starting for asset ID %d", id)
	asset, err := s.repo.FindByID(id)
	if err != nil {
		log.Printf("UnpauseAsset: failed to find asset %d: %v", id, err)
		return "", err
	}

	if s.blockchain == nil {
		log.Printf("UnpauseAsset: blockchain service not configured")
		return "", fmt.Errorf("blockchain service not configured")
	}

	// Call blockchain unpause
	log.Printf("UnpauseAsset: calling blockchain.UnpauseAsset for %s", asset.TokenAddress)
	txHash, err := s.blockchain.UnpauseAsset(asset.TokenAddress)
	if err != nil {
		log.Printf("UnpauseAsset: blockchain unpause failed: %v", err)
		return "", fmt.Errorf("failed to unpause asset on blockchain: %v", err)
	}

	// Determine the appropriate sales_status based on start date
	var newSalesStatus string
	if asset.StartDate != nil && asset.StartDate.After(time.Now()) {
		newSalesStatus = "scheduled"
		log.Printf("UnpauseAsset: setting sales_status to 'scheduled' (start date in future)")
	} else {
		newSalesStatus = "fundraising"
		log.Printf("UnpauseAsset: setting sales_status to 'fundraising'")
	}

	// Update sales_status (NOT status field - status should remain 'deployed')
	if err := s.repo.PublishAsset(id, newSalesStatus); err != nil {
		log.Printf("UnpauseAsset: failed to update sales_status to %s: %v", newSalesStatus, err)
		return txHash, fmt.Errorf("blockchain unpause succeeded but failed to update sales_status: %v", err)
	}

	log.Printf("UnpauseAsset: successfully unpaused asset %d, txHash=%s, sales_status=%s", id, txHash, newSalesStatus)
	return txHash, nil
}

// GetAssetBalance returns the balance of the asset contract
func (s *AssetService) GetAssetBalance(id uint) (string, error) {
	asset, err := s.repo.FindByID(id)
	if err != nil {
		log.Printf("GetAssetBalance: failed to find asset %d: %v", id, err)
		return "", err
	}

	if asset.TokenAddress == "" {
		log.Printf("GetAssetBalance: asset %d has no token address", id)
		return "0", nil
	}

	log.Printf("GetAssetBalance: getting balance for asset %d at %s", id, asset.TokenAddress)
	balance, err := s.blockchain.GetAssetContractBalance(asset.TokenAddress)
	if err != nil {
		log.Printf("GetAssetBalance: blockchain error for asset %d: %v", id, err)
		return "", err
	}
	return balance, nil
}
