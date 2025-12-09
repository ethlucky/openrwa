package repository

import (
	"rwa-backend/internal/models"

	"gorm.io/gorm"
)

type AssetRepository struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

func (r *AssetRepository) Create(asset *models.Asset) error {
	return r.db.Create(asset).Error
}

func (r *AssetRepository) FindAll() ([]models.Asset, error) {
	var assets []models.Asset
	err := r.db.Preload("Tokenomics").Order("updated_at DESC").Find(&assets).Error
	return assets, err
}

func (r *AssetRepository) FindByID(id uint) (*models.Asset, error) {
	var asset models.Asset
	err := r.db.Preload("Tokenomics").First(&asset, id).Error
	return &asset, err
}

func (r *AssetRepository) FindByStatus(status string) ([]models.Asset, error) {
	var assets []models.Asset
	err := r.db.Preload("Tokenomics").Where("status = ?", status).Order("updated_at DESC").Find(&assets).Error
	return assets, err
}

func (r *AssetRepository) FindByOwner(ownerAddress string) ([]models.Asset, error) {
	var assets []models.Asset
	err := r.db.Preload("Tokenomics").Where("LOWER(owner_address) = LOWER(?)", ownerAddress).Order("updated_at DESC").Find(&assets).Error
	return assets, err
}

func (r *AssetRepository) FindPendingReviewAssets() ([]models.Asset, error) {
	var assets []models.Asset
	err := r.db.Preload("Tokenomics").Where("status IN ?", []string{"pending", "pending_admin"}).Order("updated_at DESC").Find(&assets).Error
	return assets, err
}

func (r *AssetRepository) UpdateStatus(id uint, status, adminNotes string) error {
	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":      status,
		"admin_notes": adminNotes,
	}).Error
}

func (r *AssetRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(updates).Error
}

func (r *AssetRepository) Delete(id uint) error {
	return r.db.Delete(&models.Asset{}, id).Error
}

// FindAllPaginated returns paginated assets with optional status filter
func (r *AssetRepository) FindAllPaginated(page, limit int, status, owner, search string) ([]models.Asset, int64, error) {
	var assets []models.Asset
	var total int64

	query := r.db.Model(&models.Asset{})

	// Apply filters
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if owner != "" {
		query = query.Where("owner_address = ?", owner)
	}
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Preload("Tokenomics").Offset(offset).Limit(limit).Order("updated_at DESC").Find(&assets).Error; err != nil {
		return nil, 0, err
	}

	return assets, total, nil
}

// FindCustodiedAssetsPaginated returns paginated assets that have been verified by custodian
func (r *AssetRepository) FindCustodiedAssetsPaginated(page, limit int) ([]models.Asset, int64, error) {
	var assets []models.Asset
	var total int64

	// Statuses that imply custody has been completed/verified
	// "live" = currently accepting investments, "verified"/"approved"/"deployed" = legacy statuses
	// "active" = old status for launched assets
	statuses := []string{"verified", "approved", "deployed", "live", "active"}

	query := r.db.Model(&models.Asset{}).Where("status IN ?", statuses)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Preload("Tokenomics").Offset(offset).Limit(limit).Order("updated_at DESC").Find(&assets).Error; err != nil {
		return nil, 0, err
	}

	return assets, total, nil
}

// AdminPreliminaryReview updates asset after admin review
func (r *AssetRepository) AdminPreliminaryReview(id uint, approved bool, notes string) error {
	updates := map[string]interface{}{
		"admin_notes": notes,
		"reviewed_at": gorm.Expr("NOW()"),
	}

	if approved {
		updates["status"] = "pending_custodian"
	} else {
		updates["status"] = "rejected"
	}

	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(updates).Error
}

// CustodianVerify updates asset after custodian verification
func (r *AssetRepository) CustodianVerify(id uint, attestationURL, hash, notes string) error {
	updates := map[string]interface{}{
		"status":           "verified",
		"custodian_notes":  notes,
		"attestation_url":  attestationURL,
		"attestation_hash": hash,
		"verified_at":      gorm.Expr("NOW()"),
	}

	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(updates).Error
}

// CustodianReject rejects asset during custodian review
func (r *AssetRepository) CustodianReject(id uint, notes string) error {
	updates := map[string]interface{}{
		"status":          "rejected",
		"custodian_notes": notes,
	}

	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(updates).Error
}

// AdminApprove updates asset after admin approval (pre-deployment)
func (r *AssetRepository) AdminApprove(id uint, arweaveTxID string) error {
	updates := map[string]interface{}{
		"status":        "approved",
		"arweave_tx_id": arweaveTxID,
	}

	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(updates).Error
}

// AdminDeploy updates asset after blockchain deployment
func (r *AssetRepository) AdminDeploy(id uint, tokenAddress string) error {
	updates := map[string]interface{}{
		"status":        "deployed",
		"token_address": tokenAddress,
		"deployed_at":   gorm.Expr("NOW()"),
		"sales_status":  "draft", // Initialize sales status as draft
	}

	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateSalesConfig updates the sales configuration for an asset
func (r *AssetRepository) UpdateSalesConfig(id uint, config map[string]interface{}) error {
	return r.db.Model(&models.Asset{}).Where("id = ?", id).Updates(config).Error
}

// PublishAsset updates the asset sales status to live or scheduled
func (r *AssetRepository) PublishAsset(id uint, status string) error {
	return r.db.Model(&models.Asset{}).Where("id = ?", id).Update("sales_status", status).Error
}

// UpdateTokenomics updates the tokenomics for an asset
func (r *AssetRepository) UpdateTokenomics(assetID uint, tokenomics *models.Tokenomics) error {
	// Check if tokenomics record exists
	var count int64
	r.db.Model(&models.Tokenomics{}).Where("asset_id = ?", assetID).Count(&count)

	if count == 0 {
		tokenomics.AssetID = assetID
		return r.db.Create(tokenomics).Error
	}

	return r.db.Model(&models.Tokenomics{}).Where("asset_id = ?", assetID).Updates(tokenomics).Error
}

// GetDividendDistributions returns all dividend distributions for a specific asset
func (r *AssetRepository) GetDividendDistributions(assetID uint) ([]models.DividendDistribution, error) {
	var dividends []models.DividendDistribution
	err := r.db.Where("asset_id = ?", assetID).Order("created_at DESC").Find(&dividends).Error
	return dividends, err
}

// CreateDividendDistribution creates a new dividend distribution record
func (r *AssetRepository) CreateDividendDistribution(distribution *models.DividendDistribution) error {
	return r.db.Create(distribution).Error
}
