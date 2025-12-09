package handlers

import (
	"net/http"
	"strconv"

	"rwa-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type MerkleHandler struct {
	merkleService *service.MerkleService
	// Cache of generated distributions (in production, store in DB)
	distributions map[uint]*service.MerkleDistribution
}

func NewMerkleHandler(merkleService *service.MerkleService) *MerkleHandler {
	return &MerkleHandler{
		merkleService: merkleService,
		distributions: make(map[uint]*service.MerkleDistribution),
	}
}

// PrepareDividend generates the Merkle tree for a dividend distribution
// POST /dividends/:assetId/prepare
func (h *MerkleHandler) PrepareDividend(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	var req struct {
		TotalAmount string `json:"total_amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dist, err := h.merkleService.GenerateMerkleDistribution(uint(assetID), req.TotalAmount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Cache the distribution
	h.distributions[uint(assetID)] = dist

	c.JSON(http.StatusOK, gin.H{
		"merkle_root":  dist.MerkleRoot,
		"total_amount": dist.TotalAmount,
		"holder_count": len(dist.Allocations),
		"allocations":  dist.Allocations,
	})
}

// GetProof returns the Merkle proof for a user to claim dividends
// GET /dividends/:assetId/proof/:address
func (h *MerkleHandler) GetProof(c *gin.Context) {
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

	dist, ok := h.distributions[uint(assetID)]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "distribution not found, please prepare it first"})
		return
	}

	proof, err := h.merkleService.GetUserProof(dist, userAddress)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, proof)
}

// GetMerkleRoot returns just the Merkle root for an asset's distribution
// GET /dividends/:assetId/root
func (h *MerkleHandler) GetMerkleRoot(c *gin.Context) {
	assetIDStr := c.Param("assetId")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset ID"})
		return
	}

	dist, ok := h.distributions[uint(assetID)]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "distribution not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"merkle_root":  dist.MerkleRoot,
		"holder_count": len(dist.Allocations),
	})
}
