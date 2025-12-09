package repository

import (
	"rwa-backend/internal/models"
	"strings"

	"gorm.io/gorm"
)

type BlacklistRepository interface {
	Create(entry *models.Blacklist) error
	FindAll() ([]models.Blacklist, error)
	FindByValue(value string) (*models.Blacklist, error)
	Delete(id uint) error
	IsBlocked(value string) (bool, error)
}

type blacklistRepository struct {
	db *gorm.DB
}

func NewBlacklistRepository(db *gorm.DB) BlacklistRepository {
	return &blacklistRepository{db: db}
}

func (r *blacklistRepository) Create(entry *models.Blacklist) error {
	// Normalize value (lowercase for wallets, uppercase for country codes)
	if entry.Type == models.BlacklistTypeWallet {
		entry.Value = strings.ToLower(entry.Value)
	} else {
		entry.Value = strings.ToUpper(entry.Value)
	}
	return r.db.Create(entry).Error
}

func (r *blacklistRepository) FindAll() ([]models.Blacklist, error) {
	var entries []models.Blacklist
	if err := r.db.Order("created_at DESC").Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *blacklistRepository) FindByValue(value string) (*models.Blacklist, error) {
	var entry models.Blacklist
	// Case-insensitive search
	if err := r.db.Where("LOWER(value) = LOWER(?)", value).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *blacklistRepository) Delete(id uint) error {
	return r.db.Delete(&models.Blacklist{}, id).Error
}

func (r *blacklistRepository) IsBlocked(value string) (bool, error) {
	var count int64
	if err := r.db.Model(&models.Blacklist{}).Where("LOWER(value) = LOWER(?)", value).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
