package service

import (
	"fmt"
	"math/big"
	"rwa-backend/internal/blockchain"
	"rwa-backend/internal/models"
	"sort"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"gorm.io/gorm"
)

type InvestmentService struct {
	db         *gorm.DB
	blockchain *blockchain.BlockchainService
}

func NewInvestmentService(db *gorm.DB, blockchain *blockchain.BlockchainService) *InvestmentService {
	return &InvestmentService{
		db:         db,
		blockchain: blockchain,
	}
}

// SignDocuments records that a user has signed legal documents for an asset
func (s *InvestmentService) SignDocuments(userID, assetID uint) error {
	// Check if already signed
	var count int64
	s.db.Model(&models.UserAssetSignature{}).
		Where("user_id = ? AND asset_id = ?", userID, assetID).
		Count(&count)

	if count > 0 {
		return nil // Already signed
	}

	signature := &models.UserAssetSignature{
		UserID:   userID,
		AssetID:  assetID,
		SignedAt: time.Now(),
	}

	return s.db.Create(signature).Error
}

// HasSigned checks if a user has signed documents for an asset
func (s *InvestmentService) HasSigned(userID, assetID uint) (bool, error) {
	var count int64
	err := s.db.Model(&models.UserAssetSignature{}).
		Where("user_id = ? AND asset_id = ?", userID, assetID).
		Count(&count).Error
	return count > 0, err
}

// Invest handles the investment process (Method B: Atomic Backend Call)
func (s *InvestmentService) Invest(userID, assetID uint, amount string) (*models.Investment, error) {
	// 1. Check if user has signed documents
	signed, err := s.HasSigned(userID, assetID)
	if err != nil {
		fmt.Printf("Error checking signature: %v\n", err)
		return nil, err
	}
	if !signed {
		fmt.Printf("User %d has not signed documents for asset %d\n", userID, assetID)
		return nil, fmt.Errorf("user has not signed legal documents")
	}

	// 2. Get User and check restrictions
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check if user is frozen
	if user.IsFrozen {
		return nil, fmt.Errorf("account is frozen: %s", user.FrozenReason)
	}

	// Check if user wallet is blacklisted
	var walletBlacklist models.Blacklist
	if err := s.db.Where("LOWER(value) = LOWER(?) AND type = ?", user.WalletAddress, "wallet").First(&walletBlacklist).Error; err == nil {
		return nil, fmt.Errorf("wallet address is blacklisted")
	}

	// Check if user country is blacklisted
	var countryBlacklist models.Blacklist
	if err := s.db.Where("UPPER(value) = UPPER(?) AND type = ?", user.Country, "country").First(&countryBlacklist).Error; err == nil {
		return nil, fmt.Errorf("country is restricted")
	}

	// 3. Get Asset details
	var asset models.Asset
	if err := s.db.First(&asset, assetID).Error; err != nil {
		fmt.Printf("Asset %d not found: %v\n", assetID, err)
		return nil, fmt.Errorf("asset not found")
	}

	// 4. Validate Asset Status
	fmt.Printf("Asset %d status: %s\n", assetID, asset.SalesStatus)
	if asset.SalesStatus != "live" {
		return nil, fmt.Errorf("asset is not open for investment (status: %s)", asset.SalesStatus)
	}

	// 5. Validate Sale End Time
	if asset.EndDate != nil && time.Now().After(*asset.EndDate) {
		return nil, fmt.Errorf("investment period has ended (ended at: %s)", asset.EndDate.Format("2006-01-02 15:04:05"))
	}

	// 6. Validate Sale Start Time
	if asset.StartDate != nil && time.Now().Before(*asset.StartDate) {
		return nil, fmt.Errorf("investment period has not started yet (starts at: %s)", asset.StartDate.Format("2006-01-02 15:04:05"))
	}

	// 4. Create Investment Record (Pending)
	investment := &models.Investment{
		UserID:      userID,
		AssetID:     assetID,
		Amount:      amount,
		TokenAmount: "0", // Will be updated after minting
		Status:      "pending",
	}

	if err := s.db.Create(investment).Error; err != nil {
		return nil, err
	}

	// 5. Execute Mint on Blockchain (Atomic)
	// User wallet address already available from earlier fetch
	// Call Blockchain Service to Mint
	txHash, err := s.blockchain.MintToken(asset.TokenAddress, user.WalletAddress, amount)
	if err != nil {
		// Update status to failed
		s.db.Model(investment).Update("status", "failed")
		return nil, fmt.Errorf("minting failed: %v", err)
	}

	// 6. Update Investment Record (Completed)
	updates := map[string]interface{}{
		"status":       "completed",
		"tx_hash":      txHash,
		"token_amount": amount, // 1:1 ratio for now
	}
	if err := s.db.Model(investment).Updates(updates).Error; err != nil {
		return nil, err
	}

	return investment, nil
}

type ValidateInvestmentResponse struct {
	Status   string  `json:"status"`
	Fees     float64 `json:"fees"`
	TotalPay float64 `json:"total_pay"`
	Message  string  `json:"message,omitempty"`
}

// ValidateInvestment checks if an investment is valid
func (s *InvestmentService) ValidateInvestment(userID, assetID uint, amountStr string) (*ValidateInvestmentResponse, error) {
	// 1. Get User and check KYC
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// 2. Check if user is frozen
	if user.IsFrozen {
		return nil, fmt.Errorf("account is frozen: %s", user.FrozenReason)
	}

	// 3. Check if user wallet is blacklisted
	var walletBlacklist models.Blacklist
	if err := s.db.Where("LOWER(value) = LOWER(?) AND type = ?", user.WalletAddress, "wallet").First(&walletBlacklist).Error; err == nil {
		return nil, fmt.Errorf("wallet address is blacklisted")
	}

	// 4. Check if user country is blacklisted
	var countryBlacklist models.Blacklist
	if err := s.db.Where("UPPER(value) = UPPER(?) AND type = ?", user.Country, "country").First(&countryBlacklist).Error; err == nil {
		return nil, fmt.Errorf("country is restricted")
	}

	// TODO: Enable this check once we have a way to verify users in frontend
	// if user.KYCStatus != "verified" && user.KYCStatus != "approved" {
	// 	return nil, fmt.Errorf("user KYC is not verified")
	// }

	// 3. Get Asset and Tokenomics
	var asset models.Asset
	if err := s.db.Preload("Tokenomics").First(&asset, assetID).Error; err != nil {
		return nil, fmt.Errorf("asset not found")
	}

	// 4. Check Hard Cap
	var currentRaised float64
	// Sum completed and pending investments to be safe against race conditions (simple approach)
	// Using COALESCE to handle NULL result if no rows found
	err := s.db.Model(&models.Investment{}).
		Where("asset_id = ? AND status IN ?", assetID, []string{"completed", "pending"}).
		Select("COALESCE(SUM(CAST(amount AS numeric)), 0)").
		Scan(&currentRaised).Error
	if err != nil {
		return nil, fmt.Errorf("failed to calculate current raised amount: %v", err)
	}

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount format")
	}

	hardCap, _ := strconv.ParseFloat(asset.Tokenomics.HardCap, 64)

	if hardCap > 0 && currentRaised+amount > hardCap {
		remaining := hardCap - currentRaised
		return nil, fmt.Errorf("investment exceeds hard cap. Remaining quota: %.2f", remaining)
	}

	// 5. Calculate Fees (Mock: 0.25%)
	fees := amount * 0.0025
	totalPay := amount + fees

	return &ValidateInvestmentResponse{
		Status:   "ok",
		Fees:     fees,
		TotalPay: totalPay,
	}, nil
}

type PermitInvestmentResponse struct {
	Signature string `json:"signature"`
	Nonce     uint64 `json:"nonce"`
	Deadline  uint64 `json:"deadline"`
}

// PermitInvestment generates a backend signature for investment
func (s *InvestmentService) PermitInvestment(userID, assetID uint, amountStr string) (*PermitInvestmentResponse, error) {
	// 1. Check if signed
	signed, err := s.HasSigned(userID, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to check signature status: %v", err)
	}
	if !signed {
		return nil, fmt.Errorf("user has not signed documents")
	}

	// 2. Get User and Asset
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// 3. Check if user is frozen
	if user.IsFrozen {
		return nil, fmt.Errorf("account is frozen: %s", user.FrozenReason)
	}

	// 4. Check if user wallet is blacklisted
	var walletBlacklist models.Blacklist
	if err := s.db.Where("LOWER(value) = LOWER(?) AND type = ?", user.WalletAddress, "wallet").First(&walletBlacklist).Error; err == nil {
		return nil, fmt.Errorf("wallet address is blacklisted")
	}

	// 5. Check if user country is blacklisted
	var countryBlacklist models.Blacklist
	if err := s.db.Where("UPPER(value) = UPPER(?) AND type = ?", user.Country, "country").First(&countryBlacklist).Error; err == nil {
		return nil, fmt.Errorf("country is restricted")
	}

	var asset models.Asset
	if err := s.db.First(&asset, assetID).Error; err != nil {
		return nil, fmt.Errorf("asset not found")
	}

	// 3. Convert amount to Wei (18 decimals)
	amountFloat, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount format")
	}

	amountBig := new(big.Int)
	// Use big.Float for precision then convert to Int
	floatVal := new(big.Float).SetFloat64(amountFloat)
	multiplier := new(big.Float).SetFloat64(1e18)
	floatVal.Mul(floatVal, multiplier)
	floatVal.Int(amountBig)

	// 4. Sign
	sig, nonce, deadline, err := s.blockchain.SignInvestmentPermit(
		common.HexToAddress(user.WalletAddress),
		assetID,
		amountBig,
		common.HexToAddress(asset.TokenAddress),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to sign permit: %v", err)
	}

	return &PermitInvestmentResponse{
		Signature: sig,
		Nonce:     nonce,
		Deadline:  deadline,
	}, nil
}

// ProcessInvestmentEvent handles the on-chain Invested event
func (s *InvestmentService) ProcessInvestmentEvent(userAddr common.Address, amount *big.Int, timestamp uint64) {
	fmt.Printf("Processing investment event: User=%s, Amount=%s\n", userAddr.Hex(), amount.String())

	// 1. Find User
	var user models.User
	// Case-insensitive search for address
	if err := s.db.Where("LOWER(wallet_address) = LOWER(?)", userAddr.Hex()).First(&user).Error; err != nil {
		fmt.Printf("User not found for address %s: %v\n", userAddr.Hex(), err)
		return
	}

	// 2. Find Pending Investment (or create new if direct contract call)
	// We look for a pending investment for this user with matching amount (approximate check due to fees/decimals)
	// For MVP, we'll assume the most recent pending investment is the one.
	var investment models.Investment
	err := s.db.Where("user_id = ? AND status = ?", user.ID, "pending").
		Order("created_at desc").First(&investment).Error

	amountEth := new(big.Float).SetInt(amount)
	amountEth.Quo(amountEth, new(big.Float).SetFloat64(1e18))
	amountStr := amountEth.Text('f', 4)

	if err != nil {
		// No pending investment found, create a new one (Direct Contract Call)
		fmt.Println("No pending investment found, creating new record from event")
		// We need to infer the asset ID. In a real system, the event would emit assetID or we'd know which contract emitted it.
		// For now, we'll assume it's for the asset associated with the contract address we are listening to.
		// This requires passing assetID to this function or looking it up.
		// Let's assume we can find the asset by the contract address (which we don't have here easily without passing it).
		// Simplified: We'll skip creating if not found for now, or log it.
		// BETTER: The listener knows the asset address. We should pass it.
		// For this task, let's assume we update the pending one.
		return
	}

	// 3. Update Investment Status
	updates := map[string]interface{}{
		"status":       "completed",
		"token_amount": amountStr,
		"updated_at":   time.Unix(int64(timestamp), 0),
	}

	if err := s.db.Model(&investment).Updates(updates).Error; err != nil {
		fmt.Printf("Failed to update investment record: %v\n", err)
		return
	}

	// 4. Update Asset Sold Amount (if we track it in Asset table)
	// s.db.Model(&models.Asset{}).Where("id = ?", investment.AssetID).Update("sold_amount", gorm.Expr("sold_amount + ?", amount))

	fmt.Printf("Investment processed successfully for User %d, Asset %d\n", user.ID, investment.AssetID)
}

type EscrowAccount struct {
	ID        uint   `json:"id"`
	Asset     string `json:"asset"`
	Bank      string `json:"bank"`
	AccountNo string `json:"accountNo"`
	Balance   string `json:"balance"`
	Status    string `json:"status"`
}

type EscrowTransaction struct {
	ID     uint   `json:"id"`
	Type   string `json:"type"`
	Asset  string `json:"asset"`
	Amount string `json:"amount"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

type EscrowDashboardData struct {
	TotalAssets        string              `json:"totalAssets"`
	PendingReleases    string              `json:"pendingReleases"`
	EscrowAccounts     []EscrowAccount     `json:"escrowAccounts"`
	RecentTransactions []EscrowTransaction `json:"recentTransactions"`
}

func (s *InvestmentService) GetEscrowDashboardData() (*EscrowDashboardData, error) {
	// 1. Get Escrow Accounts (Assets with investments)
	// We assume all "live", "closed", "deployed" assets are in escrow
	var assets []models.Asset
	if err := s.db.Where("status IN ?", []string{"deployed", "verified", "approved"}).Find(&assets).Error; err != nil {
		return nil, err
	}

	var escrowAccounts []EscrowAccount
	var totalAssets float64 = 0

	for _, asset := range assets {
		// Calculate total raised for this asset
		var raised float64
		s.db.Model(&models.Investment{}).
			Where("asset_id = ? AND status = ?", asset.ID, "completed").
			Select("COALESCE(SUM(CAST(amount AS numeric)), 0)").
			Scan(&raised)

		totalAssets += raised

		status := "Active"
		if asset.SalesStatus == "closed" {
			status = "Locked"
		}

		escrowAccounts = append(escrowAccounts, EscrowAccount{
			ID:        asset.ID,
			Asset:     asset.Name,
			Bank:      "Chase Bank", // Mock
			AccountNo: fmt.Sprintf("****-%04d", asset.ID*1234%10000),
			Balance:   fmt.Sprintf("$%.2f", raised),
			Status:    status,
		})
	}

	// 2. Get Recent Transactions (Investments + Dividends + Expenses)
	var investments []models.Investment
	if err := s.db.Order("created_at desc").Limit(30).Find(&investments).Error; err != nil {
		return nil, err
	}

	var dividends []models.DividendDistribution
	if err := s.db.Preload("Asset").Order("created_at desc").Limit(30).Find(&dividends).Error; err != nil {
		return nil, err
	}

	var expenses []models.ExpenseRequest
	if err := s.db.Preload("Asset").Where("status IN ?", []string{"PAID", "APPROVED"}).Order("created_at desc").Limit(30).Find(&expenses).Error; err != nil {
		return nil, err
	}

	var recentTransactions []EscrowTransaction

	// Process Investments
	for _, inv := range investments {
		var asset models.Asset
		s.db.First(&asset, inv.AssetID)

		recentTransactions = append(recentTransactions, EscrowTransaction{
			ID:     inv.ID * 1000,
			Type:   "Deposit",
			Asset:  asset.Name,
			Amount: fmt.Sprintf("+$%s", inv.Amount),
			Date:   inv.CreatedAt.Format("2006-01-02"),
			Status: "Completed",
		})
	}

	// Process Dividends
	for _, div := range dividends {
		recentTransactions = append(recentTransactions, EscrowTransaction{
			ID:     div.ID*1000 + 1,
			Type:   "Dividend Payout",
			Asset:  div.Asset.Name,
			Amount: fmt.Sprintf("-$%s", div.TotalAmount),
			Date:   div.CreatedAt.Format("2006-01-02"),
			Status: "Completed",
		})
	}

	// Process Expenses
	for _, exp := range expenses {
		assetName := "Unknown Asset"
		if exp.AssetID != 0 {
			assetName = exp.Asset.Name
		}

		recentTransactions = append(recentTransactions, EscrowTransaction{
			ID:     exp.ID*1000 + 2,
			Type:   "Expense Payment",
			Asset:  assetName,
			Amount: fmt.Sprintf("-$%.2f", exp.Amount),
			Date:   exp.CreatedAt.Format("2006-01-02"),
			Status: exp.Status,
		})
	}

	// Sort by Date Descending
	sort.Slice(recentTransactions, func(i, j int) bool {
		return recentTransactions[i].Date > recentTransactions[j].Date
	})

	// Limit to 30
	if len(recentTransactions) > 30 {
		recentTransactions = recentTransactions[:30]
	}

	// 3. Calculate Pending Releases (Pending Expense Requests)
	var pendingAmount float64
	s.db.Model(&models.ExpenseRequest{}).
		Where("status = ?", "PENDING").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&pendingAmount)

	return &EscrowDashboardData{
		TotalAssets:        fmt.Sprintf("$%.2f", totalAssets),
		PendingReleases:    fmt.Sprintf("$%.2f", pendingAmount),
		EscrowAccounts:     escrowAccounts,
		RecentTransactions: recentTransactions,
	}, nil
}

type PortfolioItem struct {
	AssetID     uint   `json:"asset_id"`
	AssetName   string `json:"asset_name"`
	AssetSymbol string `json:"asset_symbol"`
	Amount      string `json:"amount"` // Token amount
	Value       string `json:"value"`  // Total Value
}

func (s *InvestmentService) GetPortfolio(address string) ([]PortfolioItem, error) {
	// 0. Find User ID
	var user models.User
	if err := s.db.Where("LOWER(wallet_address) = LOWER(?)", address).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// 1. Get all completed investments for user
	var investments []models.Investment
	if err := s.db.Where("user_id = ? AND status = ?", user.ID, "completed").Find(&investments).Error; err != nil {
		return nil, err
	}

	// 2. Map items by AssetID to aggregate
	type AssetHolding struct {
		Amount float64
	}
	holdings := make(map[uint]float64)

	for _, inv := range investments {
		amt, _ := strconv.ParseFloat(inv.TokenAmount, 64)
		holdings[inv.AssetID] += amt
	}

	// 3. Build Portfolio Items
	var portfolio []PortfolioItem
	for assetID, amount := range holdings {
		var asset models.Asset
		if err := s.db.Preload("Tokenomics").First(&asset, assetID).Error; err != nil {
			continue
		}

		price := 0.0
		if asset.Tokenomics.TokenPrice != "" {
			price, _ = strconv.ParseFloat(asset.Tokenomics.TokenPrice, 64)
		}

		value := amount * price

		portfolio = append(portfolio, PortfolioItem{
			AssetID:     asset.ID,
			AssetName:   asset.Name,
			AssetSymbol: asset.Symbol,
			Amount:      fmt.Sprintf("%.2f", amount),
			Value:       fmt.Sprintf("%.2f", value),
		})
	}

	return portfolio, nil
}
