package handlers

import (
	"net/http"
	"strconv"

	"rwa-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type EscrowHandler struct {
	escrowService *service.EscrowService
}

func NewEscrowHandler(escrowService *service.EscrowService) *EscrowHandler {
	return &EscrowHandler{
		escrowService: escrowService,
	}
}

// GetEscrowStatus returns the current escrow status for an asset
// GET /escrow/:assetId/status
func (h *EscrowHandler) GetEscrowStatus(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	status, err := h.escrowService.GetEscrowStatus(uint(assetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// ConfigureEscrow sets up the escrow parameters for an asset
// POST /escrow/:assetId/configure
func (h *EscrowHandler) ConfigureEscrow(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	var config service.EscrowConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.AssetID = uint(assetID)

	if err := h.escrowService.ConfigureEscrow(config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Escrow configured successfully"})
}

// CancelSale cancels the sale, enabling refunds
// POST /escrow/:assetId/cancel
func (h *EscrowHandler) CancelSale(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	if err := h.escrowService.CancelSale(uint(assetID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sale cancelled"})
}

// FinalizeSale finalizes the sale after soft cap is reached
// POST /escrow/:assetId/finalize
func (h *EscrowHandler) FinalizeSale(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	if err := h.escrowService.FinalizeSale(uint(assetID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sale finalized"})
}

// GetUserDeposit returns user's deposit amount in an escrow
// GET /escrow/:assetId/deposit/:address
func (h *EscrowHandler) GetUserDeposit(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	userAddress := c.Param("address")
	if userAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "address is required"})
		return
	}

	amount, err := h.escrowService.GetUserDeposit(uint(assetID), userAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"asset_id": assetID,
		"address":  userAddress,
		"amount":   amount,
	})
}
