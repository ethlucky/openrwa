package service

import (
	"errors"
	"time"

	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrTokenExpired     = errors.New("token expired")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidSignature = errors.New("invalid signature")
)

type AuthService struct {
	userRepo   repository.UserRepository
	privyAppID string
}

func NewAuthService(userRepo repository.UserRepository, privyAppID string) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		privyAppID: privyAppID,
	}
}

// PrivyTokenClaims represents the JWT claims from Privy
type PrivyTokenClaims struct {
	Sub        string `json:"sub"` // Privy DID
	Iss        string `json:"iss"` // Issuer (Privy)
	Aud        string `json:"aud"` // App ID
	Exp        int64  `json:"exp"` //Expiration time
	Iat        int64  `json:"iat"` // Issued at
	WalletAddr string `json:"wallet_address,omitempty"`
	jwt.RegisteredClaims
}

// VerifyPrivyToken verifies a Privy JWT token and returns the associated user
// For MVP, we skip actual verification
func (s *AuthService) VerifyPrivyToken(tokenString string) (*models.User, error) {
	// For MVP: Simple JWT parsing without signature verification
	// In production, verify with Privy's public key

	token, _, err := jwt.NewParser().ParseUnverified(tokenString, &PrivyTokenClaims{})
	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*PrivyTokenClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	// Get or create user
	return s.GetOrCreateUser(claims.Sub, claims.WalletAddr)
}

// GetOrCreateUser retrieves an existing user or creates a new one
func (s *AuthService) GetOrCreateUser(privyDID, walletAddr string) (*models.User, error) {
	// Try to find existing user by wallet address
	if walletAddr != "" {
		user, err := s.userRepo.FindByWallet(walletAddr)
		if err == nil {
			// User exists, update last login
			user.LastLoginAt = time.Now()
			if err := s.userRepo.Update(user); err != nil {
				return nil, err
			}
			return user, nil
		}
	}

	// Try to find by Privy DID
	user, err := s.userRepo.FindByPrivyDID(privyDID)
	if err == nil {
		// User exists, maybe update wallet if it changed
		if walletAddr != "" && user.WalletAddress != walletAddr {
			user.WalletAddress = walletAddr
		}
		user.LastLoginAt = time.Now()
		if err := s.userRepo.Update(user); err != nil {
			return nil, err
		}
		return user, nil
	}

	// Create new user
	newUser := &models.User{
		PrivyDID:      privyDID,
		WalletAddress: walletAddr,
		KYCStatus:     "pending",
		Role:          "investor", // Default role
		LastLoginAt:   time.Now(),
	}

	if err := s.userRepo.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// LoginWithWallet logs in or registers a user by wallet address (bypassing Privy for MVP)
func (s *AuthService) LoginWithWallet(walletAddr string) (*models.User, error) {
	// Reuse GetOrCreateUser with empty PrivyDID
	return s.GetOrCreateUser("", walletAddr)
}

// UpdateEmail updates the user's notification email
func (s *AuthService) UpdateEmail(userID uint, email string) error {
	return s.userRepo.UpdateEmail(userID, email)
}

// GetUserProfile retrieves user profile with KYC status
func (s *AuthService) GetUserProfile(userID uint) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}
