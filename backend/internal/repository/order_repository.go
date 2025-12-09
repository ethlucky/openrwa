package repository

import (
	"rwa-backend/internal/models"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) FindOpenOrders() ([]models.Order, error) {
	var orders []models.Order
	err := r.db.Where("status = ?", "open").Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) UpdateStatus(id string, status string) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}
