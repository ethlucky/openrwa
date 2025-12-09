package repository

import (
	"rwa-backend/internal/models"

	"gorm.io/gorm"
)

type FileUploadRepository struct {
	db *gorm.DB
}

func NewFileUploadRepository(db *gorm.DB) *FileUploadRepository {
	return &FileUploadRepository{db: db}
}

func (r *FileUploadRepository) Create(file *models.FileUpload) error {
	return r.db.Create(file).Error
}

func (r *FileUploadRepository) FindByHash(hash string) (*models.FileUpload, error) {
	var file models.FileUpload
	err := r.db.Where("sha256_hash = ?", hash).First(&file).Error
	return &file, err
}

func (r *FileUploadRepository) FindByFilename(filename string) (*models.FileUpload, error) {
	var file models.FileUpload
	err := r.db.Where("filename = ?", filename).First(&file).Error
	return &file, err
}

func (r *FileUploadRepository) FindByStorageType(storageType string) ([]models.FileUpload, error) {
	var files []models.FileUpload
	err := r.db.Where("storage_type = ?", storageType).Find(&files).Error
	return files, err
}

func (r *FileUploadRepository) FindByAssetID(assetID uint) ([]models.FileUpload, error) {
	var files []models.FileUpload
	err := r.db.Where("asset_id = ?", assetID).Find(&files).Error
	return files, err
}

func (r *FileUploadRepository) DeleteByFilename(filename string) error {
	return r.db.Where("filename = ?", filename).Delete(&models.FileUpload{}).Error
}
