package blockchain

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	ErrInvalidPrivateKey = errors.New("invalid private key")
	ErrSigningFailed     = errors.New("transaction signing failed")
)

// Signer handles transaction signing for admin operations
type Signer struct {
	privateKey *ecdsa.PrivateKey
	address    common.Address
	chainID    *big.Int
}

// NewSigner creates a new transaction signer
// For production: implement KMS/Vault integration
func NewSigner(privateKeyHex string, chainID *big.Int) (*Signer, error) {
	if privateKeyHex == "" {
		return nil, errors.New("private key is required")
	}

	// Remove "0x" prefix if present
	if len(privateKeyHex) > 2 && privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPrivateKey, err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("failed to cast public key to ECDSA")
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA)

	return &Signer{
		privateKey: privateKey,
		address:    address,
		chainID:    chainID,
	}, nil
}

// GetAddress returns the signer's Ethereum address
func (s *Signer) GetAddress() common.Address {
	return s.address
}

// GetTransactOpts creates transaction options for contract calls
func (s *Signer) GetTransactOpts(ctx context.Context) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(s.privateKey, s.chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}

	auth.Context = ctx
	// Note: Nonce will be managed by NonceManager
	// auth.Nonce is intentionally left nil for automatic management

	return auth, nil
}

// SignTransaction signs a raw transaction
func (s *Signer) SignTransaction(tx *types.Transaction) (*types.Transaction, error) {
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(s.chainID), s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSigningFailed, err)
	}

	return signedTx, nil
}

// TODO: Production Implementation with AWS KMS
// type KMSSigner struct {
//     kmsClient *kms.Client
//     keyID     string
//     chainID   *big.Int
//     address   common.Address
// }
//
// func NewKMSSigner(keyID string, chainID *big.Int) (*KMSSigner, error) {
//     // Initialize AWS KMS client
//     // Get public key from KMS
//     // Derive Ethereum address
// }
//
// func (s *KMSSigner) SignTransaction(tx *types.Transaction) (*types.Transaction, error) {
//     // Get transaction hash
//     // Call KMS to sign the hash
//     // Reconstruct signed transaction
// }
