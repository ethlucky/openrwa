package handlers

import (
	"fmt"
	"net/http"
	"rwa-backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type InvestmentHandler struct {
	service *service.InvestmentService
}

func NewInvestmentHandler(s *service.InvestmentService) *InvestmentHandler {
	return &InvestmentHandler{service: s}
}

// SignDocs handles the request to sign legal documents
func (h *InvestmentHandler) SignDocs(c *gin.Context) {
	var req struct {
		AssetID uint `json:"assetId" binding:"required"`
		UserID  uint `json:"userId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.SignDocuments(req.UserID, req.AssetID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Documents signed successfully"})
}

// Mint handles the investment/minting request
func (h *InvestmentHandler) Mint(c *gin.Context) {
	var req struct {
		AssetID uint   `json:"assetId" binding:"required"`
		UserID  uint   `json:"userId" binding:"required"`
		Amount  string `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	investment, err := h.service.Invest(req.UserID, req.AssetID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Investment successful",
		"investment": investment,
	})
}

// CheckSignature checks if a user has signed documents
func (h *InvestmentHandler) CheckSignature(c *gin.Context) {
	assetID, _ := strconv.ParseUint(c.Query("assetId"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("userId"), 10, 32)

	if assetID == 0 || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "assetId and userId are required"})
		return
	}

	signed, err := h.service.HasSigned(uint(userID), uint(assetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"signed": signed})
}

// Validate handles the investment validation request
func (h *InvestmentHandler) Validate(c *gin.Context) {
	var req struct {
		AssetID uint   `json:"assetId" binding:"required"`
		UserID  uint   `json:"userId" binding:"required"`
		Amount  string `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.ValidateInvestment(req.UserID, req.AssetID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Permit handles the request to get an investment permit signature
func (h *InvestmentHandler) Permit(c *gin.Context) {
	var req struct {
		AssetID uint   `json:"assetId" binding:"required"`
		UserID  uint   `json:"userId" binding:"required"`
		Amount  string `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("Permit Binding Error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("Permit Request: AssetID=%d, UserID=%d, Amount=%s\n", req.AssetID, req.UserID, req.Amount)

	resp, err := h.service.PermitInvestment(req.UserID, req.AssetID, req.Amount)
	if err != nil {
		fmt.Printf("Permit Service Error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetEscrowDashboard returns aggregated data for the escrow dashboard
func (h *InvestmentHandler) GetEscrowDashboard(c *gin.Context) {
	data, err := h.service.GetEscrowDashboardData()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetPortfolio returns the investment portfolio for a user
func (h *InvestmentHandler) GetPortfolio(c *gin.Context) {
	address := c.Param("address")

	portfolio, err := h.service.GetPortfolio(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, portfolio)
}
