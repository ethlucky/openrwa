package handlers

import (
	"fmt"
	"net/http"
	"rwa-backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{service: s}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req struct {
		Address string `json:"address"`
		Email   string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.RegisterUser(req.Address, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	address := c.Param("address")
	user, err := h.service.GetUser(address)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.service.ListUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) VerifyKYC(c *gin.Context) {
	var req struct {
		Address string `json:"address"`
		Country uint16 `json:"country"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.VerifyKYC(c.Request.Context(), req.Address, req.Country); err != nil {
		// Log the actual error for debugging
		fmt.Printf("KYC Verification Error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "verified"})
}

// FreezeUser freezes a user account
// POST /admin/users/:address/freeze
func (h *UserHandler) FreezeUser(c *gin.Context) {
	address := c.Param("address")

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reason is optional, so we don't return error
		req.Reason = ""
	}

	if err := h.service.FreezeUser(address, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User account frozen"})
}

// UnfreezeUser unfreezes a user account
// POST /admin/users/:address/unfreeze
func (h *UserHandler) UnfreezeUser(c *gin.Context) {
	address := c.Param("address")

	if err := h.service.UnfreezeUser(address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User account unfrozen"})
}

// RecordDividendClaim records a user's dividend claim
// POST /users/claims
func (h *UserHandler) RecordDividendClaim(c *gin.Context) {
	var req struct {
		UserID         uint   `json:"userId" binding:"required"`
		AssetID        uint   `json:"assetId" binding:"required"`
		DistributionID uint   `json:"distributionId" binding:"required"`
		Amount         string `json:"amount" binding:"required"`
		TxHash         string `json:"txHash" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate user matches authenticated user? (MVP skip)

	if err := h.service.RecordUserClaim(req.UserID, req.AssetID, req.DistributionID, req.Amount, req.TxHash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Claim recorded successfully"})
}

// GetDividendHistory returns dividend claim history
// GET /users/claims?userId=...
func (h *UserHandler) GetDividendHistory(c *gin.Context) {
	userIdStr := c.Query("userId")
	if userIdStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId query parameter is required"})
		return
	}

	userID, err := strconv.ParseUint(userIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userId"})
		return
	}

	claims, err := h.service.GetUserClaims(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, claims)
}
