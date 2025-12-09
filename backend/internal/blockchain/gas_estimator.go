package blockchain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/ethclient"
)

// GasEstimator handles gas price suggestions and estimation
type GasEstimator struct {
	client *ethclient.Client
}

// NewGasEstimator creates a new gas estimator
func NewGasEstimator(client *ethclient.Client) *GasEstimator {
	return &GasEstimator{
		client: client,
	}
}

// SuggestGasPrice returns suggested gas price
// For EIP-1559 chains, use SuggestGasTipCap instead
func (ge *GasEstimator) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	gasPrice, err := ge.client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to suggest gas price: %w", err)
	}

	return gasPrice, nil
}

// SuggestGasTipCap returns suggested gas tip cap for EIP-1559 transactions
func (ge *GasEstimator) SuggestGasTipCap(ctx context.Context) (*big.Int, error) {
	gasTipCap, err := ge.client.SuggestGasTipCap(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to suggest gas tip cap: %w", err)
	}

	return gasTipCap, nil
}

// ApplyMultiplier applies a multiplier to gas price for faster confirmation
func (ge *GasEstimator) ApplyMultiplier(basePrice *big.Int, multiplier float64) *big.Int {
	if multiplier <= 0 {
		multiplier = 1.0
	}

	// Convert to big.Float for precise calculation
	basePriceFloat := new(big.Float).SetInt(basePrice)
	multiplierFloat := big.NewFloat(multiplier)

	result := new(big.Float).Mul(basePriceFloat, multiplierFloat)

	// Convert back to big.Int
	resultInt, _ := result.Int(nil)
	return resultInt
}
