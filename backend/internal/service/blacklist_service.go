package service

import (
	"errors"
	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
	"strings"
)

var (
	ErrAlreadyBlocked = errors.New("entity is already blocked")
	ErrNotBlocked     = errors.New("entity is not blocked")
)

type BlacklistService struct {
	repo repository.BlacklistRepository
}

func NewBlacklistService(repo repository.BlacklistRepository) *BlacklistService {
	return &BlacklistService{repo: repo}
}

// AddToBlacklist adds a wallet address or country code to the blacklist
func (s *BlacklistService) AddToBlacklist(value, reason, blockedBy string) (*models.Blacklist, error) {
	// Check if already blocked
	existing, _ := s.repo.FindByValue(value)
	if existing != nil {
		return nil, ErrAlreadyBlocked
	}

	// Determine type based on value format
	var entryType models.BlacklistType
	if strings.HasPrefix(strings.ToLower(value), "0x") && len(value) == 42 {
		entryType = models.BlacklistTypeWallet
	} else if len(value) == 2 {
		entryType = models.BlacklistTypeCountry
	} else {
		return nil, errors.New("invalid value: must be a 42-character wallet address or 2-letter country code")
	}

	entry := &models.Blacklist{
		Type:      entryType,
		Value:     value,
		Reason:    reason,
		BlockedBy: blockedBy,
	}

	if err := s.repo.Create(entry); err != nil {
		return nil, err
	}

	return entry, nil
}

// RemoveFromBlacklist removes an entry from the blacklist
func (s *BlacklistService) RemoveFromBlacklist(id uint) error {
	return s.repo.Delete(id)
}

// ListBlacklist returns all blacklisted entries
func (s *BlacklistService) ListBlacklist() ([]models.Blacklist, error) {
	return s.repo.FindAll()
}

// IsBlocked checks if a wallet address or country is blocked
func (s *BlacklistService) IsBlocked(value string) (bool, error) {
	return s.repo.IsBlocked(value)
}
