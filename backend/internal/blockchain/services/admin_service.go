package services

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	"rwa-backend/internal/blockchain"
	"rwa-backend/internal/blockchain/contracts"
	// Contract bindings will be imported here after generation
	// "rwa-backend/internal/blockchain/contracts"
)

// AdminService handles all admin write operations
type AdminService struct {
	client       *ethclient.Client
	signer       *blockchain.Signer
	nonceManager *blockchain.NonceManager
	gasEstimator *blockchain.GasEstimator

	// Contract addresses
	identityRegistryAddr common.Address
	factoryAddr          common.Address
	priceOracleAddr      common.Address
	dividendAddr         common.Address
}

// NewAdminService creates a new admin service
func NewAdminService(
	client *ethclient.Client,
	signer *blockchain.Signer,
	nonceManager *blockchain.NonceManager,
	gasEstimator *blockchain.GasEstimator,
	contracts ContractAddresses,
) *AdminService {
	return &AdminService{
		client:               client,
		signer:               signer,
		nonceManager:         nonceManager,
		gasEstimator:         gasEstimator,
		identityRegistryAddr: contracts.IdentityRegistry,
		factoryAddr:          contracts.Factory,
		priceOracleAddr:      contracts.PriceOracle,
		dividendAddr:         contracts.Dividend,
	}
}

// ContractAddresses holds deployed contract addresses
type ContractAddresses struct {
	IdentityRegistry common.Address
	Factory          common.Address
	PriceOracle      common.Address
	Dividend         common.Address
	USDC             common.Address
}

// AddToWhitelist adds a user to the identity registry whitelist
func (s *AdminService) AddToWhitelist(
	ctx context.Context,
	userAddress common.Address,
	country uint16,
	identityHash [32]byte,
) (*types.Transaction, error) {
	// Get transaction options
	auth, err := s.signer.GetTransactOpts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction options: %w", err)
	}

	// Get nonce
	nonce, err := s.nonceManager.GetNextNonce(ctx, s.signer.GetAddress())
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	// Suggest gas price
	gasPrice, err := s.gasEstimator.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to estimate gas price: %w", err)
	}
	auth.GasPrice = s.gasEstimator.ApplyMultiplier(gasPrice, 1.2) // 20% buffer

	// Call contract using generated bindings
	registry, err := contracts.NewRWAIdentityRegistry(s.identityRegistryAddr, s.client)
	if err != nil {
		return nil, fmt.Errorf("failed to bind identity registry: %w", err)
	}

	tx, err := registry.AddVerifiedUser(auth, userAddress, country, identityHash, common.Address{})
	if err != nil {
		return nil, fmt.Errorf("failed to add verified user: %w", err)
	}

	return tx, nil
}

// UpdateNAV updates the net asset value for a token
func (s *AdminService) UpdateNAV(
	ctx context.Context,
	tokenAddress common.Address,
	newPrice *big.Int,
) (*types.Transaction, error) {
	auth, err := s.signer.GetTransactOpts(ctx)
	if err != nil {
		return nil, err
	}

	nonce, err := s.nonceManager.GetNextNonce(ctx, s.signer.GetAddress())
	if err != nil {
		return nil, err
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := s.gasEstimator.SuggestGasPrice(ctx)
	if err != nil {
		return nil, err
	}
	auth.GasPrice = s.gasEstimator.ApplyMultiplier(gasPrice, 1.2)

	// Call price oracle contract
	oracle, err := contracts.NewRWAPriceOracle(s.priceOracleAddr, s.client)
	if err != nil {
		return nil, fmt.Errorf("failed to bind price oracle: %w", err)
	}

	tx, err := oracle.UpdatePrice(auth, tokenAddress, newPrice)
	if err != nil {
		return nil, fmt.Errorf("failed to update price: %w", err)
	}

	return tx, nil
}

// SetDocument anchors a document hash on-chain
func (s *AdminService) SetDocument(
	ctx context.Context,
	tokenAddress common.Address,
	name [32]byte,
	uri string,
	contentHash [32]byte,
) (*types.Transaction, error) {
	auth, err := s.signer.GetTransactOpts(ctx)
	if err != nil {
		return nil, err
	}

	nonce, err := s.nonceManager.GetNextNonce(ctx, s.signer.GetAddress())
	if err != nil {
		return nil, err
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := s.gasEstimator.SuggestGasPrice(ctx)
	if err != nil {
		return nil, err
	}
	auth.GasPrice = s.gasEstimator.ApplyMultiplier(gasPrice, 1.2)

	// Call token contract
	token, err := contracts.NewRealEstateToken(tokenAddress, s.client)
	if err != nil {
		return nil, fmt.Errorf("failed to bind token contract: %w", err)
	}

	tx, err := token.SetDocument(auth, name, uri, contentHash)
	if err != nil {
		return nil, fmt.Errorf("failed to set document: %w", err)
	}

	return tx, nil
}

// DeployAsset deploys a new real estate token via factory
func (s *AdminService) DeployAsset(
	ctx context.Context,
	name, symbol string,
	decimals uint8,
	owner common.Address,
) (common.Address, *types.Transaction, error) {
	auth, err := s.signer.GetTransactOpts(ctx)
	if err != nil {
		return common.Address{}, nil, err
	}

	nonce, err := s.nonceManager.GetNextNonce(ctx, s.signer.GetAddress())
	if err != nil {
		return common.Address{}, nil, err
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := s.gasEstimator.SuggestGasPrice(ctx)
	if err != nil {
		return common.Address{}, nil, err
	}
	auth.GasPrice = s.gasEstimator.ApplyMultiplier(gasPrice, 1.2)

	// Call factory contract
	factory, err := contracts.NewRWAAssetFactory(s.factoryAddr, s.client)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("failed to bind factory: %w", err)
	}

	tx, err := factory.DeployAsset(auth, name, symbol, decimals, owner)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("failed to deploy asset: %w", err)
	}

	// Note: In a real implementation, we would need to parse the logs from the receipt
	// to get the deployed address. For now, we return a zero address or need to wait for receipt.
	// The caller should handle waiting for receipt and event parsing.

	return common.Address{}, tx, nil
}
