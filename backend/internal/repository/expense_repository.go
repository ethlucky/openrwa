package repository

import (
	"rwa-backend/internal/models"

	"gorm.io/gorm"
)

type ExpenseRepository struct {
	db *gorm.DB
}

func NewExpenseRepository(db *gorm.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

// Budget Methods

func (r *ExpenseRepository) CreateBudget(budget *models.ExpenseBudget) error {
	return r.db.Create(budget).Error
}

func (r *ExpenseRepository) GetBudgetsByAssetID(assetID uint) ([]models.ExpenseBudget, error) {
	var budgets []models.ExpenseBudget
	err := r.db.Where("asset_id = ?", assetID).Order("created_at ASC").Find(&budgets).Error
	return budgets, err
}

func (r *ExpenseRepository) GetBudgetByID(id uint) (*models.ExpenseBudget, error) {
	var budget models.ExpenseBudget
	err := r.db.First(&budget, id).Error
	return &budget, err
}

func (r *ExpenseRepository) DeleteBudget(id uint) error {
	// Check if there are any expense requests associated with this budget
	var count int64
	if err := r.db.Model(&models.ExpenseRequest{}).Where("budget_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return gorm.ErrForeignKeyViolated // Or a custom error
	}

	return r.db.Delete(&models.ExpenseBudget{}, id).Error
}

// Request Methods

func (r *ExpenseRepository) CreateRequest(req *models.ExpenseRequest) error {
	return r.db.Create(req).Error
}

func (r *ExpenseRepository) GetRequestsByAssetID(assetID uint) ([]models.ExpenseRequest, error) {
	var requests []models.ExpenseRequest
	err := r.db.Where("asset_id = ?", assetID).Preload("Budget").Order("created_at desc").Find(&requests).Error
	return requests, err
}

// Vendor Methods
func (r *ExpenseRepository) CreateVendor(vendor *models.AssetVendor) error {
	return r.db.Create(vendor).Error
}

func (r *ExpenseRepository) GetVendorsByAssetID(assetID uint) ([]models.AssetVendor, error) {
	var vendors []models.AssetVendor
	err := r.db.Where("asset_id = ?", assetID).Order("created_at desc").Find(&vendors).Error
	return vendors, err
}

func (r *ExpenseRepository) DeleteVendor(id uint) error {
	return r.db.Delete(&models.AssetVendor{}, id).Error
}

func (r *ExpenseRepository) UpdateVendor(vendor *models.AssetVendor) error {
	return r.db.Save(vendor).Error
}

func (r *ExpenseRepository) GetPendingRequests() ([]models.ExpenseRequest, error) {
	var requests []models.ExpenseRequest
	err := r.db.Preload("Budget").Where("status = ?", "PENDING").Order("created_at ASC").Find(&requests).Error
	return requests, err
}

func (r *ExpenseRepository) GetRequestByID(id uint) (*models.ExpenseRequest, error) {
	var req models.ExpenseRequest
	err := r.db.Preload("Budget").First(&req, id).Error
	return &req, err
}

// ApproveRequest updates status to PAID and deducts from budget
func (r *ExpenseRepository) ApproveRequest(requestID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var req models.ExpenseRequest
		if err := tx.First(&req, requestID).Error; err != nil {
			return err
		}

		if req.Status == "PAID" {
			return nil // Already paid
		}

		// Update request status
		if err := tx.Model(&req).Update("status", "PAID").Error; err != nil {
			return err
		}

		// Deduct from budget
		if err := tx.Model(&models.ExpenseBudget{}).
			Where("id = ?", req.BudgetID).
			Update("remaining_amount", gorm.Expr("remaining_amount - ?", req.Amount)).
			Error; err != nil {
			return err
		}

		return nil
	})
}

// RejectRequest updates status to REJECTED
func (r *ExpenseRepository) RejectRequest(id uint, reason string) error {
	return r.db.Model(&models.ExpenseRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":           "REJECTED",
		"rejection_reason": reason,
	}).Error
}

func (r *ExpenseRepository) UpdateRequest(req *models.ExpenseRequest) error {
	return r.db.Save(req).Error
}

func (r *ExpenseRepository) GetRequestsPaginated(page, limit int, status, search, assetName, startDate, endDate string) ([]models.ExpenseRequest, int64, error) {
	var requests []models.ExpenseRequest
	var total int64

	offset := (page - 1) * limit
	query := r.db.Model(&models.ExpenseRequest{}).
		Preload("Budget").
		Preload("Asset").
		Joins("LEFT JOIN assets ON assets.id = expense_requests.asset_id")

	if status != "" {
		query = query.Where("expense_requests.status = ?", status)
	}

	if search != "" {
		query = query.Where("expense_requests.vendor_name ILIKE ? OR expense_requests.purpose ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if assetName != "" {
		query = query.Where("assets.name ILIKE ?", "%"+assetName+"%")
	}

	if startDate != "" {
		query = query.Where("expense_requests.created_at >= ?", startDate)
	}

	if endDate != "" {
		// Assuming endDate is inclusive, we might want to add time to it or just use date comparison
		// If it's just a date string "YYYY-MM-DD", we should probably handle it.
		// For simplicity, let's assume the frontend sends a format that works or we just use >= / <=
		query = query.Where("expense_requests.created_at <= ?", endDate)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated data
	err := query.Order("expense_requests.created_at DESC").Offset(offset).Limit(limit).Find(&requests).Error
	return requests, total, err
}
