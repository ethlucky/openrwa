package handlers

import (
	"net/http"
	"strconv"

	"rwa-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type BlacklistHandler struct {
	service *service.BlacklistService
}

func NewBlacklistHandler(service *service.BlacklistService) *BlacklistHandler {
	return &BlacklistHandler{service: service}
}

type AddToBlacklistRequest struct {
	Value  string `json:"value" binding:"required"`
	Reason string `json:"reason"`
}

// AddToBlacklist handles adding a wallet or country to the blacklist
// POST /admin/blacklist
func (h *BlacklistHandler) AddToBlacklist(c *gin.Context) {
	var req AddToBlacklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// TODO: Get blockedBy from auth context
	blockedBy := "admin"

	entry, err := h.service.AddToBlacklist(req.Value, req.Reason, blockedBy)
	if err != nil {
		if err == service.ErrAlreadyBlocked {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, entry)
}

// RemoveFromBlacklist handles removing an entry from the blacklist
// DELETE /admin/blacklist/:id
func (h *BlacklistHandler) RemoveFromBlacklist(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := h.service.RemoveFromBlacklist(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Entry removed from blacklist"})
}

// ListBlacklist returns all blacklisted entries
// GET /admin/blacklist
func (h *BlacklistHandler) ListBlacklist(c *gin.Context) {
	entries, err := h.service.ListBlacklist()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, entries)
}

// CheckBlacklist checks if a value is blacklisted
// GET /admin/blacklist/check/:value
func (h *BlacklistHandler) CheckBlacklist(c *gin.Context) {
	value := c.Param("value")

	blocked, err := h.service.IsBlocked(value)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"blocked": blocked})
}
