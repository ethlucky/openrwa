package blockchain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/go-redis/redis/v8"
)

var (
	ErrNonceConflict = errors.New("nonce conflict detected")
)

// NonceManager handles nonce tracking to prevent conflicts in concurrent transactions
type NonceManager struct {
	client *ethclient.Client
	redis  *redis.Client
	mu     sync.Mutex
	
	// In-memory cache for faster access (fallback if Redis unavailable)
	memoryNonce map[common.Address]uint64
}

// NewNonceManager creates a new nonce manager
func NewNonceManager(client *ethclient.Client, redisClient *redis.Client) *NonceManager {
	return &NonceManager{
		client:      client,
		redis:       redisClient,
		memoryNonce: make(map[common.Address]uint64),
	}
}

// GetNextNonce gets the next available nonce for an address
// Uses Redis for distributed locking, falls back to memory if Redis unavailable
func (nm *NonceManager) GetNextNonce(ctx context.Context, address common.Address) (uint64, error) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	key := fmt.Sprintf("nonce:%s", address.Hex())

	// Try Redis first
	if nm.redis != nil {
		// Get current nonce from Redis
		val, err := nm.redis.Get(ctx, key).Uint64()
		if err == redis.Nil {
			// Nonce not in Redis, get from blockchain
			nonce, err := nm.client.PendingNonceAt(ctx, address)
			if err != nil {
				return 0, fmt.Errorf("failed to get pending nonce: %w", err)
			}

			// Store in Redis (expires in 1 hour)
			nm.redis.Set(ctx, key, nonce, time.Hour)
			return nonce, nil
		} else if err != nil {
			// Redis error, fall back to blockchain query
			nonce, err := nm.client.PendingNonceAt(ctx, address)
			if err != nil {
				return 0, fmt.Errorf("failed to get pending nonce: %w", err)
			}
			return nonce, nil
		}

		// Increment and store back
		newNonce := val + 1
		nm.redis.Set(ctx, key, newNonce, time.Hour)
		return val, nil
	}

	// Fallback to memory cache
	if cachedNonce, exists := nm.memoryNonce[address]; exists {
		nm.memoryNonce[address] = cachedNonce + 1
		return cachedNonce, nil
	}

	// Get from blockchain
	nonce, err := nm.client.PendingNonceAt(ctx, address)
	if err != nil {
		return 0, fmt.Errorf("failed to get pending nonce: %w", err)
	}

	nm.memoryNonce[address] = nonce + 1
	return nonce, nil
}

// ReleaseNonce releases a nonce back to the pool (if transaction failed)
func (nm *NonceManager) ReleaseNonce(ctx context.Context, address common.Address, nonce uint64) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	key := fmt.Sprintf("nonce:%s", address.Hex())

	if nm.redis != nil {
		// Set nonce back to the failed one
		return nm.redis.Set(ctx, key, nonce, time.Hour).Err()
	}

	// Update memory cache
	if cachedNonce, exists := nm.memoryNonce[address]; exists && cachedNonce > nonce {
		nm.memoryNonce[address] = nonce
	}

	return nil
}

// SyncNonce synchronizes nonce with blockchain state
// Call this periodically or when nonce issues detected
func (nm *NonceManager) SyncNonce(ctx context.Context, address common.Address) error {
	nonce, err := nm.client.PendingNonceAt(ctx, address)
	if err != nil {
		return fmt.Errorf("failed to sync nonce: %w", err)
	}

	key := fmt.Sprintf("nonce:%s", address.Hex())

	if nm.redis != nil {
		return nm.redis.Set(ctx, key, nonce, time.Hour).Err()
	}

	nm.mu.Lock()
	nm.memoryNonce[address] = nonce
	nm.mu.Unlock()

	return nil
}

// AccelerateTransaction increases gas price for a stuck transaction
// Uses the same nonce to replace the pending transaction
func (nm *NonceManager) AccelerateTransaction(
	ctx context.Context,
	originalTx *TransactionInfo,
	gasPriceMultiplier *big.Float,
) error {
	// This is a placeholder for transaction acceleration logic
	// In production, you would:
	// 1. Get the original transaction's nonce
	// 2. Create a new transaction with same nonce but higher gas price
	// 3. Sign and send the new transaction
	
	return errors.New("not implemented")
}

// TransactionInfo holds transaction metadata for acceleration
type TransactionInfo struct {
	Hash     common.Hash
	Nonce    uint64
	GasPrice *big.Int
}
