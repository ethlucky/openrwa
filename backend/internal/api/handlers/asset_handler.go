package handlers

import (
	"fmt"
	"log"
	"net/http"
	"rwa-backend/internal/models"
	"rwa-backend/internal/service"
	"strconv"

	"time"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"gorm.io/datatypes"
)

type AssetHandler struct {
	service *service.AssetService
}

func NewAssetHandler(s *service.AssetService) *AssetHandler {
	return &AssetHandler{service: s}
}

func (h *AssetHandler) Create(c *gin.Context) {
	var req struct {
		Name         string `json:"name" binding:"required"`
		Description  string `json:"description"`
		Symbol       string `json:"symbol"`
		Location     string `json:"location"`
		AssetType    string `json:"assetType"`
		OwnerAddress string `json:"ownerAddress" binding:"required"`
		TotalSupply  string `json:"totalSupply"`
		NAV          string `json:"nav"`

		// SPV Legal Information
		SpvName  string `json:"spvName"`
		SpvRegNo string `json:"spvRegNo"`

		// Tokenomics
		HardCap     string `json:"hardCap"`
		SoftCap     string `json:"softCap"`
		TokenPrice  string `json:"tokenPrice"`
		Decimals    int    `json:"decimals"`
		TokenName   string `json:"tokenName"`
		TokenSymbol string `json:"tokenSymbol"`

		// Approval
		IssuerSignature string            `json:"issuerSignature"`
		DocumentHashes  map[string]string `json:"documentHashes"`

		Images    []string `json:"images"`
		Documents []string `json:"documents"`

		// Property Specs
		Sqft      int `json:"sqft"`
		Beds      int `json:"beds"`
		Baths     int `json:"baths"`
		YearBuilt int `json:"yearBuilt"`
		LotSize   int `json:"lotSize"`

		// Operations
		OccupancyRate   string `json:"occupancyRate"`
		TenantProfile   string `json:"tenantProfile"`
		PropertyManager string `json:"propertyManager"`

		// Financials
		ProjectedAPY      float64 `json:"projectedAPY"`
		PurchasePrice     float64 `json:"purchasePrice"`
		RenovationReserve float64 `json:"renovationReserve"`
		OperatingReserve  float64 `json:"operatingReserve"`
		AnnualRent        float64 `json:"annualRent"`
		AnnualExpenses    float64 `json:"annualExpenses"`

		// Settlement
		SettlementAmount float64 `json:"settlementAmount"`
		BeneficiaryName  string  `json:"beneficiaryName"`
		BankName         string  `json:"bankName"`
		AccountNumber    string  `json:"accountNumber"`
		RoutingNumber    string  `json:"routingNumber"`
		Reference        string  `json:"reference"`
		PSADocURL        string  `json:"psaDocURL"`
		WireDocURL       string  `json:"wireDocURL"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Debug logging
	log.Printf("CreateAsset Request Parsed: %+v", req)
	log.Printf("SPV: %s, %s", req.SpvName, req.SpvRegNo)
	log.Printf("Financials: Price=%f, Rent=%f", req.PurchasePrice, req.AnnualRent)

	asset, err := h.service.CreateAsset(
		req.Name, req.Description, req.Symbol, req.Location, req.AssetType, req.OwnerAddress,
		req.TotalSupply, req.NAV,
		req.SpvName, req.SpvRegNo,
		req.HardCap, req.SoftCap, req.TokenPrice, req.Decimals, req.TokenName, req.TokenSymbol,
		req.IssuerSignature, req.DocumentHashes,
		req.Images, req.Documents,
		// Property Specs
		req.Sqft, req.Beds, req.Baths, req.YearBuilt, req.LotSize,
		// Operations
		req.OccupancyRate, req.TenantProfile, req.PropertyManager,
		// Financials
		req.ProjectedAPY,
		req.PurchasePrice, req.RenovationReserve, req.OperatingReserve, req.AnnualRent, req.AnnualExpenses,
		// Settlement
		req.SettlementAmount,
		req.BeneficiaryName, req.BankName, req.AccountNumber, req.RoutingNumber, req.Reference,
		req.PSADocURL, req.WireDocURL,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

func (h *AssetHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	var assetID uint
	if _, err := fmt.Sscan(id, &assetID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	if err := h.service.DeleteAsset(assetID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset deleted successfully"})
}

func (h *AssetHandler) List(c *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	owner := c.Query("owner")
	search := c.Query("search")

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Check if pagination is requested (if page or limit params exist)
	if c.Query("page") != "" || c.Query("limit") != "" {
		// Use paginated query
		assets, total, err := h.service.ListAssetsPaginated(page, limit, status, owner, search)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		totalPages := int(total) / limit
		if int(total)%limit > 0 {
			totalPages++
		}

		c.JSON(http.StatusOK, gin.H{
			"data": assets,
			"pagination": gin.H{
				"page":       page,
				"limit":      limit,
				"total":      total,
				"totalPages": totalPages,
			},
		})
		return
	}

	// Fallback to old behavior for backward compatibility
	var assets []models.Asset
	var err error

	if owner != "" {
		// Filter by owner using DB query (case-insensitive)
		assets, err = h.service.GetAssetsByOwner(owner)
	} else {
		assets, err = h.service.ListAssets()
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assets)
}

func (h *AssetHandler) GetPendingAssets(c *gin.Context) {
	assets, err := h.service.GetPendingAssets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assets)
}

func (h *AssetHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	var assetID uint
	_, err := fmt.Sscan(id, &assetID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	asset, err := h.service.GetAssetByID(assetID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Asset not found"})
		return
	}
	c.JSON(http.StatusOK, asset)
}

func (h *AssetHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var assetID uint
	_, err := fmt.Sscan(id, &assetID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Status     string `json:"status" binding:"required"`
		AdminNotes string `json:"adminNotes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateAssetStatus(assetID, req.Status, req.AdminNotes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset status updated successfully"})
}

func (h *AssetHandler) UpdateAsset(c *gin.Context) {
	id := c.Param("id")

	var assetID uint
	_, err := fmt.Sscan(id, &assetID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Name           string   `json:"name"`
		Description    string   `json:"description"`
		Symbol         string   `json:"symbol"`
		Location       string   `json:"location"`
		AssetType      string   `json:"assetType"`
		TotalSupply    string   `json:"total_supply"`
		NAV            string   `json:"nav"`
		SPVName        string   `json:"spv_name"`
		SPVRegNo       string   `json:"spv_reg_no"`
		HardCap        string   `json:"hard_cap"`
		SoftCap        string   `json:"soft_cap"`
		TokenPrice     string   `json:"token_price"`
		Decimals       int      `json:"decimals"`
		TokenName      string   `json:"token_name"`
		TokenSymbol    string   `json:"token_symbol"`
		Images         []string `json:"images"`
		Documents      []string `json:"documents"`
		DocumentHashes string   `json:"document_hashes"`

		// Property Specs
		Sqft      int `json:"sqft"`
		Beds      int `json:"beds"`
		Baths     int `json:"baths"`
		YearBuilt int `json:"yearBuilt"`
		LotSize   int `json:"lotSize"`

		// Operations
		OccupancyRate   string `json:"occupancyRate"`
		TenantProfile   string `json:"tenantProfile"`
		PropertyManager string `json:"propertyManager"`

		// Financials
		ProjectedAPY      float64 `json:"projectedAPY"`
		PurchasePrice     float64 `json:"purchasePrice"`
		RenovationReserve float64 `json:"renovationReserve"`
		OperatingReserve  float64 `json:"operatingReserve"`
		AnnualRent        float64 `json:"annualRent"`
		AnnualExpenses    float64 `json:"annualExpenses"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"symbol":      req.Symbol,
		"location":    req.Location,
		"asset_type":  req.AssetType,
		// TotalSupply and NAV moved to Tokenomics
		"spv_name":   req.SPVName,
		"spv_reg_no": req.SPVRegNo,
		// Tokenomics removed from general asset update
		"images":          pq.Array(req.Images),
		"documents":       pq.Array(req.Documents),
		"document_hashes": datatypes.JSON([]byte(req.DocumentHashes)),
		// Property Specs
		"sqft":       req.Sqft,
		"beds":       req.Beds,
		"baths":      req.Baths,
		"year_built": req.YearBuilt,
		"lot_size":   req.LotSize,
		// Operations
		"occupancy_rate":   req.OccupancyRate,
		"tenant_profile":   req.TenantProfile,
		"property_manager": req.PropertyManager,
		// Financials
		"projected_apy":      req.ProjectedAPY,
		"purchase_price":     req.PurchasePrice,
		"renovation_reserve": req.RenovationReserve,
		"operating_reserve":  req.OperatingReserve,
		"annual_rent":        req.AnnualRent,
		"annual_expenses":    req.AnnualExpenses,
	}

	if err := h.service.UpdateAsset(assetID, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update Tokenomics if fields are present
	// We check if at least one tokenomics field is provided to avoid overwriting with empty values if not intended
	// However, for a full update form, we might want to update even if empty?
	// Let's assume if they are in the JSON, they are meant to be updated.
	// Since we bind to a struct, missing fields are zero values.
	// We should probably check if they are non-zero or if we want to support partial updates.
	// For now, let's construct the tokenomics object and update it.
	// Note: This might overwrite existing values with empty strings if the frontend sends empty strings.
	// But the frontend form usually sends all current values.

	tokenomics := &models.Tokenomics{
		TotalSupply: req.TotalSupply,
		NAV:         req.NAV,
		HardCap:     req.HardCap,
		SoftCap:     req.SoftCap,
		TokenPrice:  req.TokenPrice,
		Decimals:    req.Decimals,
		TokenName:   req.TokenName,
		TokenSymbol: req.TokenSymbol,
	}

	// Only update if at least one field is non-empty (simple heuristic)
	// Or better, just call UpdateTokenomics, which handles create/update.
	// But we need to be careful about zero values.
	// If the user sends an update WITHOUT tokenomics fields (e.g. just updating description),
	// req.TotalSupply will be empty string. We don't want to wipe out existing TotalSupply.
	// So we should only update if we have data.
	// But how do we distinguish "not sent" from "sent empty"?
	// Gin's ShouldBindJSON with a struct doesn't distinguish.
	// We would need a map[string]interface{} to know for sure, or pointers in the struct.
	// Given the struct uses value types, we can't know.
	// However, for the Issuer Edit Page, we will ensure we send ALL data.
	// But for other updates?
	// If we just want to support the Issuer Edit Page, we can assume if "token_symbol" or "total_supply" is set, we update.

	if req.TokenSymbol != "" || req.TotalSupply != "" || req.TokenName != "" {
		if err := h.service.UpdateTokenomics(assetID, tokenomics); err != nil {
			// Log error but don't fail the whole request? Or fail?
			// Let's fail to be safe.
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tokenomics: " + err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset updated and resubmitted successfully"})
}

func (h *AssetHandler) UpdateTokenomics(c *gin.Context) {
	id := c.Param("id")
	var assetID uint
	if _, err := fmt.Sscan(id, &assetID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		TotalSupply string `json:"total_supply"`
		NAV         string `json:"nav"`
		HardCap     string `json:"hard_cap"`
		SoftCap     string `json:"soft_cap"`
		TokenPrice  string `json:"token_price"`
		Decimals    int    `json:"decimals"`
		TokenName   string `json:"token_name"`
		TokenSymbol string `json:"token_symbol"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokenomics := &models.Tokenomics{
		TotalSupply: req.TotalSupply,
		NAV:         req.NAV,
		HardCap:     req.HardCap,
		SoftCap:     req.SoftCap,
		TokenPrice:  req.TokenPrice,
		Decimals:    req.Decimals,
		TokenName:   req.TokenName,
		TokenSymbol: req.TokenSymbol,
	}

	if err := h.service.UpdateTokenomics(assetID, tokenomics); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tokenomics updated successfully"})
}

// AdminPreliminaryReview handles admin preliminary review
func (h *AssetHandler) AdminPreliminaryReview(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Approved bool   `json:"approved"`
		Notes    string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.AdminPreliminaryReview(uint(id), req.Approved, req.Notes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Preliminary review completed successfully"})
}

// CustodianVerify handles custodian verification
func (h *AssetHandler) CustodianVerify(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		AttestationURL string `json:"attestationURL"`
		Hash           string `json:"hash"`
		Notes          string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CustodianVerify(uint(id), req.AttestationURL, req.Hash, req.Notes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset verified successfully"})
}

// CustodianReject handles custodian rejection
func (h *AssetHandler) CustodianReject(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CustodianReject(uint(id), req.Notes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset rejected successfully"})
}

// AdminApprove handles admin approval
func (h *AssetHandler) AdminApprove(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	if err := h.service.AdminApprove(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset approved and documents uploaded to Arweave"})
}

// AdminDeploy handles final admin deployment
func (h *AssetHandler) AdminDeploy(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	// Execute blockchain deployment (no manual address needed)
	if err := h.service.AdminDeploy(uint(id)); err != nil {
		log.Printf("ERROR: AdminDeploy failed for asset %d: %v", id, err) // Added logging
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Return updated asset with deployed address
	asset, err := h.service.GetAssetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "Asset deployed successfully"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Asset deployed successfully",
		"token_address": asset.TokenAddress,
		"asset":         asset,
	})
}

// GetPendingCustodianAssets returns assets pending custodian verification
func (h *AssetHandler) GetPendingCustodianAssets(c *gin.Context) {
	assets, err := h.service.GetPendingCustodianAssets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assets)
}

// UpdateSalesConfig handles sales configuration updates
func (h *AssetHandler) UpdateSalesConfig(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		StartDate     time.Time `json:"startDate" binding:"required"`
		EndDate       time.Time `json:"endDate" binding:"required"`
		MinInvestment string    `json:"minInvestment" binding:"required"`
		MaxInvestment string    `json:"maxInvestment" binding:"required"`
		PaymentToken  string    `json:"paymentToken" binding:"required"`
		ChainID       int       `json:"chainID" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateSalesConfig(uint(id), req.StartDate, req.EndDate, req.MinInvestment, req.MaxInvestment, req.PaymentToken, req.ChainID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sales configuration updated successfully"})
}

// PublishAsset handles asset publishing
func (h *AssetHandler) PublishAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	if err := h.service.PublishAsset(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset published successfully"})
}

// GetCustodiedAssets returns assets that have been verified by custodian (history)
func (h *AssetHandler) GetCustodiedAssets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	assets, total, err := h.service.GetCustodiedAssets(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, gin.H{
		"data": assets,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

// FinalizeSale handles the request to finalize the asset sale
func (h *AssetHandler) FinalizeSale(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Amount string `json:"amount" binding:"required"`
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log the reason (in a real app, we might store this in an audit log)
	log.Printf("Finalizing sale for asset %d. Amount: %s, Reason: %s", id, req.Amount, req.Reason)

	if err := h.service.FinalizeSale(uint(id), req.Amount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sale finalized successfully"})
}

// PauseAsset handles pausing the asset
func (h *AssetHandler) PauseAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	txHash, err := h.service.PauseAsset(uint(id))
	if err != nil {
		fmt.Printf("PauseAsset Error: %v\n", err) // Add this log
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset paused successfully", "tx_hash": txHash})
}

// UnpauseAsset handles asset unpausing
func (h *AssetHandler) UnpauseAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	txHash, err := h.service.UnpauseAsset(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset unpaused successfully", "txHash": txHash})
}

// GetAssetBalance handles the request to get the asset contract balance
func (h *AssetHandler) GetAssetBalance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	balance, err := h.service.GetAssetBalance(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"balance": balance})
}

// GetAssetDividends handles request to get asset dividend history
func (h *AssetHandler) GetAssetDividends(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	dividends, err := h.service.GetAssetDividends(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dividends)
}

// RecordDividendDistribution handles request to record a new dividend distribution
func (h *AssetHandler) RecordDividendDistribution(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Title  string `json:"title" binding:"required"`
		Amount string `json:"amount" binding:"required"`
		TxHash string `json:"tx_hash" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.RecordDividendDistribution(uint(id), req.Title, req.Amount, req.TxHash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dividend recorded successfully"})
}
