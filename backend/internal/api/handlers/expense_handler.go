package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rwa-backend/internal/models"
	"rwa-backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ExpenseHandler struct {
	service *service.ExpenseService
}

func NewExpenseHandler(s *service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{service: s}
}

func (h *ExpenseHandler) CreateBudget(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var req struct {
		Category    string  `json:"category" binding:"required"`
		ItemName    string  `json:"itemName" binding:"required"`
		TotalAmount float64 `json:"totalAmount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	budget, err := h.service.CreateBudget(uint(assetID), req.Category, req.ItemName, req.TotalAmount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, budget)
}

func (h *ExpenseHandler) GetBudgets(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	budgets, err := h.service.GetBudgets(uint(assetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, budgets)
}

func (h *ExpenseHandler) DeleteBudget(c *gin.Context) {
	budgetID, err := strconv.ParseUint(c.Param("budgetId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget ID"})
		return
	}

	if err := h.service.DeleteBudget(uint(budgetID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Budget deleted successfully"})
}

func (h *ExpenseHandler) CreateRequest(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var input struct { // Renamed from 'req' to 'input' as per instruction
		BudgetID      uint            `json:"budget_id" binding:"required"`
		Purpose       string          `json:"purpose" binding:"required"`
		Amount        float64         `json:"amount" binding:"required"`
		VendorID      uint            `json:"vendor_id"`
		VendorName    string          `json:"vendor_name" binding:"required"`
		VendorAccount json.RawMessage `json:"vendor_account"`  // Changed type and removed binding:"required"
		InvoiceDocID  string          `json:"invoice_doc_id"`  // Removed binding:"required"
		ContractDocID string          `json:"contract_doc_id"` // Removed binding:"required"
		Type          string          `json:"type"`            // Added new field
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Printf("Error binding expense request: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	request := &models.ExpenseRequest{
		AssetID:       uint(assetID),
		BudgetID:      uint(input.BudgetID),
		Purpose:       input.Purpose,
		Amount:        input.Amount,
		VendorID:      input.VendorID,
		VendorName:    input.VendorName,
		VendorAccount: input.VendorAccount,
		InvoiceDocID:  input.InvoiceDocID,
		ContractDocID: input.ContractDocID,
		Type:          input.Type,
		Status:        "PENDING",
	}

	if request.Type == "" {
		request.Type = "OPERATIONAL"
	}

	// The instruction implies a change in the service method signature.
	// Assuming the service now takes a models.ExpenseRequest object.
	createdRequest, err := h.service.CreateRequest(request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdRequest)
}

func (h *ExpenseHandler) GetRequests(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	requests, err := h.service.GetRequests(uint(assetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, requests)
}

// Vendor Handlers
func (h *ExpenseHandler) CreateVendor(c *gin.Context) {
	assetIDStr := c.Param("id")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	var vendor models.AssetVendor
	if err := c.ShouldBindJSON(&vendor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vendor.AssetID = uint(assetID)
	if err := h.service.CreateVendor(&vendor); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create vendor"})
		return
	}

	c.JSON(http.StatusCreated, vendor)
}

func (h *ExpenseHandler) GetVendors(c *gin.Context) {
	assetIDStr := c.Param("id")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	vendors, err := h.service.GetVendors(uint(assetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch vendors"})
		return
	}

	c.JSON(http.StatusOK, vendors)
}

func (h *ExpenseHandler) DeleteVendor(c *gin.Context) {
	vendorIDStr := c.Param("vendorId")
	vendorID, err := strconv.ParseUint(vendorIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid vendor ID"})
		return
	}

	if err := h.service.DeleteVendor(uint(vendorID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete vendor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Vendor deleted"})
}

func (h *ExpenseHandler) UpdateVendor(c *gin.Context) {
	assetIDStr := c.Param("id")
	assetID, err := strconv.ParseUint(assetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	vendorIDStr := c.Param("vendorId")
	vendorID, err := strconv.ParseUint(vendorIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid vendor ID"})
		return
	}

	var vendor models.AssetVendor
	if err := c.ShouldBindJSON(&vendor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vendor.ID = uint(vendorID)
	vendor.AssetID = uint(assetID)

	if err := h.service.UpdateVendor(&vendor); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update vendor"})
		return
	}

	c.JSON(http.StatusOK, vendor)
}

func (h *ExpenseHandler) GetPendingRequests(c *gin.Context) {
	requests, err := h.service.GetPendingRequests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, requests)
}

func (h *ExpenseHandler) GetRequestsPaginated(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	search := c.Query("search")
	assetName := c.Query("assetName")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	requests, total, err := h.service.GetRequestsPaginated(page, limit, status, search, assetName, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": requests,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (h *ExpenseHandler) ApproveRequest(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
		return
	}

	if err := h.service.ApproveRequest(uint(requestID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Request approved and funds released"})
}

func (h *ExpenseHandler) RejectRequest(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
		return
	}

	var input struct {
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		// Just log error but continue with empty reason if binding fails (e.g. no body)
		// Or strictly validation:
		// fmt.Println("No reason provided body:", err)
		// Ignoring error allows rejecting without body if needed, but we prefer body.
	}

	if err := h.service.RejectRequest(uint(requestID), input.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Request rejected"})
}

func (h *ExpenseHandler) UpdateRequest(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("requestId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
		return
	}

	var input struct {
		BudgetID      uint            `json:"budget_id" binding:"required"`
		Purpose       string          `json:"purpose" binding:"required"`
		Amount        float64         `json:"amount" binding:"required"`
		VendorID      uint            `json:"vendor_id"`
		VendorName    string          `json:"vendor_name" binding:"required"`
		VendorAccount json.RawMessage `json:"vendor_account"`
		InvoiceDocID  string          `json:"invoice_doc_id"`
		ContractDocID string          `json:"contract_doc_id"`
		Type          string          `json:"type"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	request := &models.ExpenseRequest{
		ID:            uint(requestID),
		BudgetID:      uint(input.BudgetID),
		Purpose:       input.Purpose,
		Amount:        input.Amount,
		VendorID:      input.VendorID,
		VendorName:    input.VendorName,
		VendorAccount: input.VendorAccount,
		InvoiceDocID:  input.InvoiceDocID,
		ContractDocID: input.ContractDocID,
		Type:          input.Type,
	}

	if request.Type == "" {
		request.Type = "OPERATIONAL"
	}

	if err := h.service.UpdateRequest(request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Request updated successfully"})
}
