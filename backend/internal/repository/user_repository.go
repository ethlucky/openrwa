package repository

import (
	"rwa-backend/internal/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *models.User) error
	FindByID(id uint) (*models.User, error)
	FindByWallet(address string) (*models.User, error)
	FindByPrivyDID(privyDID string) (*models.User, error)
	FindByAddress(address string) (*models.User, error)
	Update(user *models.User) error
	UpdateEmail(userID uint, email string) error
	UpdateKYCStatus(userID uint, status, country string, identityHash string) error
	FindAll() ([]models.User, error)
	// Dividend Claims
	CreateDividendClaim(claim *models.DividendClaim) error
	FindClaimsByUserID(userID uint) ([]models.DividendClaim, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByWallet(address string) (*models.User, error) {
	var user models.User
	// Use LOWER() for case-insensitive comparison of wallet addresses
	if err := r.db.Where("LOWER(wallet_address) = LOWER(?)", address).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByAddress(address string) (*models.User, error) {
	return r.FindByWallet(address)
}

func (r *userRepository) FindByPrivyDID(privyDID string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("privy_did = ?", privyDID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) UpdateEmail(userID uint, email string) error {
	return r.db.Model(&models.User{}).Where("id = ?", userID).Update("email", email).Error
}

func (r *userRepository) UpdateKYCStatus(userID uint, status, country string, identityHash string) error {
	return r.db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"kyc_status":    status,
		"country":       country,
		"identity_hash": identityHash,
	}).Error
}

func (r *userRepository) FindAll() ([]models.User, error) {
	var users []models.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) CreateDividendClaim(claim *models.DividendClaim) error {
	return r.db.Create(claim).Error
}

func (r *userRepository) FindClaimsByUserID(userID uint) ([]models.DividendClaim, error) {
	var claims []models.DividendClaim
	if err := r.db.Preload("Asset").Where("user_id = ?", userID).Order("claimed_at desc").Find(&claims).Error; err != nil {
		return nil, err
	}
	return claims, nil
}
