package service

import (
	"errors"
	"fmt"
	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
)

type ExpenseService struct {
	repo *repository.ExpenseRepository
}

func NewExpenseService(repo *repository.ExpenseRepository) *ExpenseService {
	return &ExpenseService{repo: repo}
}

func (s *ExpenseService) CreateBudget(assetID uint, category, itemName string, amount float64) (*models.ExpenseBudget, error) {
	budget := &models.ExpenseBudget{
		AssetID:         assetID,
		Category:        category,
		ItemName:        itemName,
		TotalAmount:     amount,
		RemainingAmount: amount,
	}
	err := s.repo.CreateBudget(budget)
	return budget, err
}

func (s *ExpenseService) GetBudgets(assetID uint) ([]models.ExpenseBudget, error) {
	return s.repo.GetBudgetsByAssetID(assetID)
}

func (s *ExpenseService) DeleteBudget(id uint) error {
	return s.repo.DeleteBudget(id)
}

func (s *ExpenseService) CreateRequest(req *models.ExpenseRequest) (*models.ExpenseRequest, error) {
	// 1. Validate Budget
	budget, err := s.repo.GetBudgetByID(req.BudgetID)
	if err != nil {
		return nil, errors.New("budget not found")
	}

	// Ensure the request's asset ID matches the budget's asset ID
	if budget.AssetID != req.AssetID {
		return nil, errors.New("budget does not belong to this asset")
	}

	if budget.RemainingAmount < req.Amount {
		return nil, errors.New("insufficient budget remaining")
	}

	// 2. Create Request
	if err := s.repo.CreateRequest(req); err != nil {
		return nil, err
	}

	return req, nil
}

func (s *ExpenseService) GetRequests(assetID uint) ([]models.ExpenseRequest, error) {
	return s.repo.GetRequestsByAssetID(assetID)
}

func (s *ExpenseService) GetPendingRequests() ([]models.ExpenseRequest, error) {
	return s.repo.GetPendingRequests()
}

func (s *ExpenseService) GetRequestsPaginated(page, limit int, status, search, assetName, startDate, endDate string) ([]models.ExpenseRequest, int64, error) {
	return s.repo.GetRequestsPaginated(page, limit, status, search, assetName, startDate, endDate)
}

func (s *ExpenseService) ApproveRequest(requestID uint) error {
	// 1. Get Request to verify
	req, err := s.repo.GetRequestByID(requestID)
	if err != nil {
		return err
	}

	if req.Status != "PENDING" {
		return fmt.Errorf("request is not pending (Status: %s)", req.Status)
	}

	// 2. Re-check budget before approval (Double check)
	budget, err := s.repo.GetBudgetByID(req.BudgetID)
	if err != nil {
		return err
	}
	if req.Amount > budget.RemainingAmount {
		return fmt.Errorf("insufficient budget at approval time")
	}

	return s.repo.ApproveRequest(requestID)
}

func (s *ExpenseService) RejectRequest(requestID uint, reason string) error {
	return s.repo.RejectRequest(requestID, reason)
}

func (s *ExpenseService) UpdateRequest(req *models.ExpenseRequest) error {
	// Verify request exists
	existing, err := s.repo.GetRequestByID(req.ID)
	if err != nil {
		return err
	}

	// Only allow updating if status is REJECTED or PENDING (though usually for rejected ones to resubmit)
	if existing.Status != "REJECTED" && existing.Status != "PENDING" {
		return fmt.Errorf("cannot update request with status %s", existing.Status)
	}

	// Update fields
	existing.BudgetID = req.BudgetID
	existing.Purpose = req.Purpose
	existing.Amount = req.Amount
	existing.VendorID = req.VendorID
	existing.VendorName = req.VendorName
	existing.VendorAccount = req.VendorAccount
	existing.InvoiceDocID = req.InvoiceDocID
	existing.ContractDocID = req.ContractDocID
	existing.Type = req.Type

	// Reset status to PENDING if it was REJECTED
	if existing.Status == "REJECTED" {
		existing.Status = "PENDING"
	}

	return s.repo.UpdateRequest(existing)
}

// Vendor Methods
func (s *ExpenseService) CreateVendor(vendor *models.AssetVendor) error {
	return s.repo.CreateVendor(vendor)
}

func (s *ExpenseService) GetVendors(assetID uint) ([]models.AssetVendor, error) {
	return s.repo.GetVendorsByAssetID(assetID)
}

func (s *ExpenseService) DeleteVendor(id uint) error {
	return s.repo.DeleteVendor(id)
}

func (s *ExpenseService) UpdateVendor(vendor *models.AssetVendor) error {
	return s.repo.UpdateVendor(vendor)
}
