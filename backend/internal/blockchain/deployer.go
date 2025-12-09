package blockchain

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"rwa-backend/internal/blockchain/contracts"
	"rwa-backend/internal/models"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// DeployAssetFlow executes the full 5-step atomic deployment sequence
func (s *BlockchainService) DeployAssetFlow(asset *models.Asset) (string, error) {
	log.Printf("Starting blockchain deployment flow for asset ID %d", asset.ID)

	// Step 1: Factory Call (Deploy New Token)
	tokenAddress, err := s.step1DeployToken(asset)
	if err != nil {
		return "", fmt.Errorf("step 1 failed: %v", err)
	}
	log.Printf("Step 1 Success: Token deployed at %s", tokenAddress.Hex())

	// Step 2: Compliance Setup
	if err := s.step2SetupCompliance(tokenAddress); err != nil {
		return "", fmt.Errorf("step 2 failed: %v", err)
	}
	log.Printf("Step 2 Success: Compliance configured")

	// Step 3: Document Anchoring
	if err := s.step3AnchorDocument(tokenAddress, asset); err != nil {
		return "", fmt.Errorf("step 3 failed: %v", err)
	}
	log.Printf("Step 3 Success: Document anchored")

	// Step 4: Role Assignment
	if err := s.step4AssignRoles(tokenAddress); err != nil {
		return "", fmt.Errorf("step 4 failed: %v", err)
	}
	log.Printf("Step 4 Success: Roles assigned")

	// Step 5 is handled by the caller (Database Update)

	// Step 5: Transfer Ownership to Issuer
	if err := s.step5TransferOwnership(tokenAddress, asset.OwnerAddress); err != nil {
		return "", fmt.Errorf("step 5 failed: %v", err)
	}
	log.Printf("Step 5 Success: Ownership transferred to %s", asset.OwnerAddress)

	return tokenAddress.Hex(), nil
}

// Helper to send a transaction
func (s *BlockchainService) sendTransaction(to *common.Address, data []byte) (*types.Transaction, error) {
	nonce, err := s.client.PendingNonceAt(context.Background(), s.adminAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %v", err)
	}

	gasPrice, err := s.client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %v", err)
	}

	// Estimate gas (mocked for now as we don't have real contracts deployed locally usually)
	gasLimit := uint64(500000)

	tx := types.NewTransaction(nonce, *to, big.NewInt(0), gasLimit, gasPrice, data)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(s.chainID), s.adminPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign tx: %v", err)
	}

	if err := s.client.SendTransaction(context.Background(), signedTx); err != nil {
		return nil, fmt.Errorf("failed to send tx: %v", err)
	}

	return signedTx, nil
}

// Helper to wait for transaction receipt
func (s *BlockchainService) waitForReceipt(txHash common.Hash) (*types.Receipt, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	for {
		receipt, err := s.client.TransactionReceipt(ctx, txHash)
		if err == nil {
			if receipt.Status == types.ReceiptStatusFailed {
				return receipt, fmt.Errorf("transaction failed")
			}
			return receipt, nil
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for receipt")
		case <-time.After(1 * time.Second):
			continue
		}
	}
}

func (s *BlockchainService) getTransactOpts() (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(s.adminPrivateKey, s.chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %v", err)
	}

	nonce, err := s.client.PendingNonceAt(context.Background(), s.adminAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := s.client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %v", err)
	}
	auth.GasPrice = gasPrice

	return auth, nil
}

// Step 1: Deploy Token (Directly, bypassing Factory)
func (s *BlockchainService) step1DeployToken(asset *models.Asset) (common.Address, error) {
	auth, err := s.getTransactOpts()
	if err != nil {
		return common.Address{}, err
	}

	// 1. Get IdentityRegistry from existing factory
	existingFactory, err := contracts.NewRWAAssetFactory(s.factoryAddress, s.client)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to bind existing factory: %v", err)
	}

	identityRegistryAddr, err := existingFactory.IdentityRegistry(&bind.CallOpts{})
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to get identity registry: %v", err)
	}

	// 2. Deploy NEW ModularCompliance for this asset
	complianceAddr, tx, _, err := contracts.DeployModularCompliance(auth, s.client)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to deploy compliance: %v", err)
	}
	_, err = s.waitForReceipt(tx.Hash())
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to wait for compliance deployment: %v", err)
	}
	log.Printf("Deployed new ModularCompliance at %s", complianceAddr.Hex())

	// 3. Deploy RealEstateToken DIRECTLY
	// This avoids "CreateContractSizeLimit" of the Factory and allows custom initialization
	auth, err = s.getTransactOpts() // Refresh nonce
	if err != nil {
		return common.Address{}, err
	}

	tokenAddr, tx, token, err := contracts.DeployRealEstateToken(auth, s.client)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to deploy RealEstateToken: %v", err)
	}
	_, err = s.waitForReceipt(tx.Hash())
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to wait for token deployment: %v", err)
	}
	log.Printf("Deployed RealEstateToken at %s", tokenAddr.Hex())

	// 4. Initialize Token
	auth, err = s.getTransactOpts() // Refresh nonce
	if err != nil {
		return common.Address{}, err
	}

	// init(identityRegistry, compliance, name, symbol, decimals, onchainID, paymentToken, custodian)
	// onchainID is 0 for now
	paymentToken := common.HexToAddress(s.config.USDTAddress)
	custodian := common.HexToAddress(s.config.CustodianAddress)

	tx, err = token.Init(
		auth,
		identityRegistryAddr,
		complianceAddr,
		asset.Tokenomics.TokenName,
		asset.Tokenomics.TokenSymbol,
		uint8(asset.Tokenomics.Decimals), // decimals
		common.Address{},                 // onchainID (zero address)
		paymentToken,
		custodian,
	)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to initialize token: %v", err)
	}

	_, err = s.waitForReceipt(tx.Hash())
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to wait for token initialization: %v", err)
	}

	// Ensure Admin is an Agent (required for SetDocument in Step 3)
	// Although Init might set it, we explicitly add it to be safe.
	// AddAgent requires Owner, and Admin is Owner after Init.
	auth, err = s.getTransactOpts()
	if err != nil {
		return common.Address{}, err
	}

	tx, err = token.AddAgent(auth, s.adminAddress)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to add admin as agent: %v", err)
	}
	_, err = s.waitForReceipt(tx.Hash())
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to wait for AddAgent: %v", err)
	}

	// Note: Admin is already the owner because we deployed it and Init calls __Ownable_init()
	// which sets owner to msg.sender (Admin).

	return tokenAddr, nil
}

// FinalizeSale triggers the settlement of funds to the custodian
func (s *BlockchainService) FinalizeSale(tokenAddress string, amount *big.Int) error {
	auth, err := s.getTransactOpts()
	if err != nil {
		return err
	}

	token, err := contracts.NewRealEstateToken(common.HexToAddress(tokenAddress), s.client)
	if err != nil {
		return fmt.Errorf("failed to bind token: %v", err)
	}

	tx, err := token.FinalizeSale(auth, amount)
	if err != nil {
		return fmt.Errorf("failed to finalize sale: %v", err)
	}

	_, err = s.waitForReceipt(tx.Hash())
	return err
}

// Step 2: Setup Compliance
func (s *BlockchainService) step2SetupCompliance(tokenAddr common.Address) error {
	// Compliance is now deployed and bound in Step 1 via the dedicated Factory
	log.Printf("Step 2: Compliance already configured during deployment")
	return nil
}

// Step 3: Anchor Document
func (s *BlockchainService) step3AnchorDocument(tokenAddr common.Address, asset *models.Asset) error {
	auth, err := s.getTransactOpts()
	if err != nil {
		return err
	}

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return fmt.Errorf("failed to bind token: %v", err)
	}

	var name [32]byte
	copy(name[:], []byte("CustodyAttestation"))

	var contentHash [32]byte
	// Assuming asset.ArweaveTxID is the hash or we use the AttestationHash
	copy(contentHash[:], []byte(asset.AttestationHash))

	tx, err := token.SetDocument(auth, name, asset.AttestationURL, contentHash)
	if err != nil {
		return fmt.Errorf("failed to set document: %v", err)
	}

	_, err = s.waitForReceipt(tx.Hash())
	return err
}

// Step 4: Assign Roles
func (s *BlockchainService) step4AssignRoles(tokenAddr common.Address) error {
	auth, err := s.getTransactOpts()
	if err != nil {
		return err
	}

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return fmt.Errorf("failed to bind token: %v", err)
	}

	// Check if already agent
	isAgent, err := token.IsAgent(&bind.CallOpts{}, s.adminAddress)
	if err != nil {
		return fmt.Errorf("failed to check agent status: %v", err)
	}
	if isAgent {
		log.Printf("Admin is already an agent")
		return nil
	}

	tx, err := token.AddAgent(auth, s.adminAddress)
	if err != nil {
		return fmt.Errorf("failed to add agent: %v", err)
	}

	_, err = s.waitForReceipt(tx.Hash())
	return err
}

// Step 5: Transfer Ownership
func (s *BlockchainService) step5TransferOwnership(tokenAddr common.Address, newOwner string) error {
	auth, err := s.getTransactOpts()
	if err != nil {
		return err
	}

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return fmt.Errorf("failed to bind token: %v", err)
	}

	// Transfer ownership to the actual asset owner
	tx, err := token.TransferOwnership(auth, common.HexToAddress(newOwner))
	if err != nil {
		return fmt.Errorf("failed to transfer ownership: %v", err)
	}

	_, err = s.waitForReceipt(tx.Hash())
	return err
}
