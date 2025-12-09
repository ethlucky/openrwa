package handlers

import (
	"math/big"
	"net/http"
	"strconv"

	"rwa-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// ComplianceHandler handles compliance-related API requests
type ComplianceHandler struct {
	complianceService *service.ComplianceService
}

// NewComplianceHandler creates a new compliance handler
func NewComplianceHandler(cs *service.ComplianceService) *ComplianceHandler {
	return &ComplianceHandler{
		complianceService: cs,
	}
}

// SetRestrictedCountriesRequest represents the request body
type SetRestrictedCountriesRequest struct {
	Countries []uint16 `json:"countries" binding:"required"`
	Action    string   `json:"action"` // "add" or "remove", default "add"
}

// SetMaxBalanceRequest represents the request body
type SetMaxBalanceRequest struct {
	MaxBalance string `json:"max_balance" binding:"required"`
}

// SetRestrictedCountries handles POST /admin/compliance/:assetId/countries
// @Summary Set restricted countries for an asset
// @Description Add or remove country restrictions for token transfers
// @Tags Compliance
// @Accept json
// @Produce json
// @Param assetId path int true "Asset ID"
// @Param request body SetRestrictedCountriesRequest true "Countries to restrict"
// @Success 200 {object} map[string]interface{}
// @Router /admin/compliance/{assetId}/countries [post]
func (h *ComplianceHandler) SetRestrictedCountries(c *gin.Context) {
	assetID, err := strconv.Atoi(c.Param("assetId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req SetRestrictedCountriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	if req.Action == "remove" {
		err = h.complianceService.RemoveRestrictedCountries(ctx, assetID, req.Countries)
	} else {
		err = h.complianceService.SetRestrictedCountries(ctx, assetID, req.Countries)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"message":   "Countries restriction updated successfully",
		"asset_id":  assetID,
		"countries": req.Countries,
		"action":    req.Action,
	})
}

// SetMaxBalance handles PUT /admin/compliance/:assetId/max-balance
// @Summary Set maximum token balance for an asset
// @Description Set the maximum amount of tokens a single address can hold
// @Tags Compliance
// @Accept json
// @Produce json
// @Param assetId path int true "Asset ID"
// @Param request body SetMaxBalanceRequest true "Max balance to set"
// @Success 200 {object} map[string]interface{}
// @Router /admin/compliance/{assetId}/max-balance [put]
func (h *ComplianceHandler) SetMaxBalance(c *gin.Context) {
	assetID, err := strconv.Atoi(c.Param("assetId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req SetMaxBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	maxBalance, ok := new(big.Int).SetString(req.MaxBalance, 10)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid max_balance value"})
		return
	}

	ctx := c.Request.Context()
	err = h.complianceService.SetMaxBalance(ctx, assetID, maxBalance)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"message":     "Max balance updated successfully",
		"asset_id":    assetID,
		"max_balance": req.MaxBalance,
	})
}

// GetComplianceConfig handles GET /admin/compliance/:assetId
// @Summary Get compliance configuration for an asset
// @Description Retrieve current compliance settings including restricted countries and max balance
// @Tags Compliance
// @Produce json
// @Param assetId path int true "Asset ID"
// @Success 200 {object} service.ComplianceConfig
// @Router /admin/compliance/{assetId} [get]
func (h *ComplianceHandler) GetComplianceConfig(c *gin.Context) {
	assetID, err := strconv.Atoi(c.Param("assetId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	ctx := c.Request.Context()
	config, err := h.complianceService.GetComplianceConfig(ctx, assetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, config)
}
