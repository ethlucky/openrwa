package service

import (
	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
	"sync"
)

type OrderBook struct {
	repo *repository.OrderRepository
	mu   sync.RWMutex
}

func NewOrderBook(repo *repository.OrderRepository) *OrderBook {
	return &OrderBook{
		repo: repo,
	}
}

func (ob *OrderBook) AddOrder(order models.Order) error {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return ob.repo.Create(&order)
}

func (ob *OrderBook) GetOrders() ([]models.Order, error) {
	ob.mu.RLock()
	defer ob.mu.RUnlock()
	return ob.repo.FindOpenOrders()
}
