package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	stdmath "math"
	"math/big"
	"os"
	"strings"

	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"

	"rwa-backend/internal/blockchain/contracts"
	"rwa-backend/internal/config"
)

type BlockchainService struct {
	client          *ethclient.Client
	adminPrivateKey *ecdsa.PrivateKey
	adminAddress    common.Address
	factoryAddress  common.Address
	chainID         *big.Int
	config          *config.Config
}

func NewBlockchainService(cfg *config.Config) (*BlockchainService, error) {
	rpcURL := cfg.RPCEndpoint
	if rpcURL == "" {
		rpcURL = "http://localhost:8545" // Default to local hardhat/anvil
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ethereum client: %v", err)
	}

	// Load Admin Private Key
	privateKeyHex := os.Getenv("ADMIN_PRIVATE_KEY")
	if privateKeyHex == "" {
		log.Println("WARNING: ADMIN_PRIVATE_KEY not set. Blockchain operations will fail.")
		return &BlockchainService{client: client, config: cfg}, nil
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %v", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("error casting public key to ECDSA")
	}

	adminAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// Get Chain ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %v", err)
	}

	factoryAddrStr := os.Getenv("FACTORY_ADDRESS")
	var factoryAddress common.Address
	if factoryAddrStr != "" {
		factoryAddress = common.HexToAddress(factoryAddrStr)
	}

	return &BlockchainService{
		client:          client,
		adminPrivateKey: privateKey,
		adminAddress:    adminAddress,
		factoryAddress:  factoryAddress,
		chainID:         chainID,
		config:          cfg,
	}, nil
}

// MintToken mints tokens to a user using the admin wallet
func (s *BlockchainService) MintToken(assetAddress, userAddress, amount string) (string, error) {
	// 1. Parse addresses and amount
	tokenAddr := common.HexToAddress(assetAddress)
	recipient := common.HexToAddress(userAddress)

	// Convert amount string to big.Int (assuming 18 decimals for now, should match token decimals)
	// For MVP, we assume amount is already in wei or handle conversion here.
	// Let's assume input is "1000" (USDC/Tokens) and we need to multiply by 10^18
	amountFloat, ok := new(big.Float).SetString(amount)
	if !ok {
		return "", fmt.Errorf("invalid amount format")
	}

	// 10^18
	multiplier := new(big.Float).SetFloat64(1e18)
	amountWeiFloat := new(big.Float).Mul(amountFloat, multiplier)

	amountInt := new(big.Int)
	amountWeiFloat.Int(amountInt)

	// 2. Create TransactOpts
	auth, err := bind.NewKeyedTransactorWithChainID(s.adminPrivateKey, s.chainID)
	if err != nil {
		return "", fmt.Errorf("failed to create transactor: %v", err)
	}

	// 3. Instantiate Token Contract
	// We need the RWA Token ABI/Binding here.
	// Since we don't have the binding generated in this file, we'll use a generic approach or need to import the binding.
	// For this implementation, let's assume we have a binding or use raw transaction if binding is missing.
	// Ideally: token, err := contracts.NewRWAToken(tokenAddr, s.client)

	// CHECK: Do we have the contract binding?
	// Let's check the imports or file structure.
	// Assuming we have `rwa-backend/internal/blockchain/contracts` package.

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return "", fmt.Errorf("failed to bind token contract: %v", err)
	}

	// 4. Call Mint
	tx, err := token.Mint(auth, recipient, amountInt)
	if err != nil {
		return "", fmt.Errorf("failed to send mint transaction: %v", err)
	}

	return tx.Hash().Hex(), nil
}

// SignInvestmentPermit generates an EIP-712 signature for investment permission
func (s *BlockchainService) SignInvestmentPermit(userAddress common.Address, assetID uint, amount *big.Int, assetAddress common.Address) (string, uint64, uint64, error) {
	nonce := uint64(time.Now().Unix())
	deadline := uint64(time.Now().Add(1 * time.Hour).Unix())

	types := apitypes.Types{
		"EIP712Domain": {
			{Name: "name", Type: "string"},
			{Name: "version", Type: "string"},
			{Name: "chainId", Type: "uint256"},
			{Name: "verifyingContract", Type: "address"},
		},
		"InvestmentPermit": {
			{Name: "user", Type: "address"},
			{Name: "assetId", Type: "uint256"},
			{Name: "amount", Type: "uint256"},
			{Name: "nonce", Type: "uint256"},
			{Name: "deadline", Type: "uint256"},
		},
	}

	domain := apitypes.TypedDataDomain{
		Name:              "RWA Platform",
		Version:           "1",
		ChainId:           math.NewHexOrDecimal256(s.chainID.Int64()),
		VerifyingContract: assetAddress.Hex(),
	}

	message := apitypes.TypedDataMessage{
		"user":     userAddress.Hex(),
		"assetId":  math.NewHexOrDecimal256(int64(assetID)),
		"amount":   (*math.HexOrDecimal256)(amount),
		"nonce":    math.NewHexOrDecimal256(int64(nonce)),
		"deadline": math.NewHexOrDecimal256(int64(deadline)),
	}

	typedData := apitypes.TypedData{
		Types:       types,
		PrimaryType: "InvestmentPermit",
		Domain:      domain,
		Message:     message,
	}

	// Hash the data
	sighash, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return "", 0, 0, fmt.Errorf("failed to hash typed data: %v", err)
	}

	// Sign the hash
	signature, err := crypto.Sign(sighash, s.adminPrivateKey)
	if err != nil {
		return "", 0, 0, fmt.Errorf("failed to sign data: %v", err)
	}

	// Adjust V value for Ethereum (add 27)
	if signature[64] < 27 {
		signature[64] += 27
	}

	return hexutil.Encode(signature), nonce, deadline, nil
}

// ListenForInvestedEvents polls for Invested events
func (s *BlockchainService) ListenForInvestedEvents(assetAddress common.Address, callback func(user common.Address, amount *big.Int, timestamp uint64)) {
	contractAbi, err := abi.JSON(strings.NewReader(contracts.RealEstateTokenABI))
	if err != nil {
		fmt.Printf("Failed to parse ABI: %v\n", err)
		return
	}

	query := ethereum.FilterQuery{
		Addresses: []common.Address{assetAddress},
		Topics: [][]common.Hash{{
			contractAbi.Events["Invested"].ID,
		}},
	}

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	var lastBlock uint64
	// Start from current block
	header, _ := s.client.HeaderByNumber(context.Background(), nil)
	if header != nil {
		lastBlock = header.Number.Uint64()
	}

	for range ticker.C {
		currentHeader, err := s.client.HeaderByNumber(context.Background(), nil)
		if err != nil {
			continue
		}
		currentBlock := currentHeader.Number.Uint64()

		if currentBlock <= lastBlock {
			continue
		}

		query.FromBlock = new(big.Int).SetUint64(lastBlock + 1)
		query.ToBlock = new(big.Int).SetUint64(currentBlock)

		logs, err := s.client.FilterLogs(context.Background(), query)
		if err != nil {
			fmt.Printf("Failed to filter logs: %v\n", err)
			continue
		}

		for _, vLog := range logs {
			event := struct {
				User      common.Address
				Amount    *big.Int
				Timestamp *big.Int
			}{}

			err := contractAbi.UnpackIntoInterface(&event, "Invested", vLog.Data)
			if err != nil {
				fmt.Printf("Failed to unpack event: %v\n", err)
				continue
			}

			// Indexed fields are in Topics
			event.User = common.HexToAddress(vLog.Topics[1].Hex())

			callback(event.User, event.Amount, event.Timestamp.Uint64())
		}

		lastBlock = currentBlock
	}
}

// PauseAsset pauses the asset contract
func (s *BlockchainService) PauseAsset(assetAddress string) (string, error) {
	log.Printf("PauseAsset: attempting to pause asset at %s", assetAddress)
	tokenAddr := common.HexToAddress(assetAddress)

	auth, err := bind.NewKeyedTransactorWithChainID(s.adminPrivateKey, s.chainID)
	if err != nil {
		log.Printf("PauseAsset: failed to create transactor: %v", err)
		return "", fmt.Errorf("failed to create transactor: %v", err)
	}

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		log.Printf("PauseAsset: failed to bind token: %v", err)
		return "", fmt.Errorf("failed to bind token contract: %v", err)
	}

	// Check if already paused
	paused, err := token.Paused(nil)
	if err != nil {
		log.Printf("PauseAsset: failed to check pause status: %v", err)
		return "", fmt.Errorf("failed to check pause status: %v", err)
	}
	if paused {
		log.Printf("Asset %s is already paused", assetAddress)
		return "", nil // Already paused, treat as success
	}

	tx, err := token.Pause(auth)
	if err != nil {
		log.Printf("PauseAsset: failed to pause asset: %v", err)
		return "", fmt.Errorf("failed to pause asset: %v", err)
	}

	log.Printf("PauseAsset: transaction sent: %s", tx.Hash().Hex())
	return tx.Hash().Hex(), nil
}

// UnpauseAsset unpauses the asset contract
func (s *BlockchainService) UnpauseAsset(assetAddress string) (string, error) {
	tokenAddr := common.HexToAddress(assetAddress)

	auth, err := bind.NewKeyedTransactorWithChainID(s.adminPrivateKey, s.chainID)
	if err != nil {
		return "", fmt.Errorf("failed to create transactor: %v", err)
	}

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return "", fmt.Errorf("failed to bind token contract: %v", err)
	}

	// Check if already unpaused
	paused, err := token.Paused(nil)
	if err != nil {
		return "", fmt.Errorf("failed to check pause status: %v", err)
	}
	if !paused {
		log.Printf("Asset %s is already unpaused", assetAddress)
		return "", nil // Already unpaused, treat as success
	}

	tx, err := token.Unpause(auth)
	if err != nil {
		return "", fmt.Errorf("failed to unpause asset: %v", err)
	}

	return tx.Hash().Hex(), nil
}

// GetAssetContractBalance returns the balance of the payment token held by the asset contract
func (s *BlockchainService) GetAssetContractBalance(assetAddress string) (string, error) {
	tokenAddr := common.HexToAddress(assetAddress)
	log.Printf("GetAssetContractBalance: checking balance for %s", assetAddress)

	// 1. Get Payment Token Address from Asset Contract
	assetToken, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return "", fmt.Errorf("failed to bind asset contract: %v", err)
	}

	paymentTokenAddr, err := assetToken.PaymentToken(nil)
	if err != nil {
		if strings.Contains(err.Error(), "no contract code at given address") {
			log.Printf("GetAssetContractBalance: no contract code at %s, returning 0", assetAddress)
			return "0", nil
		}
		log.Printf("GetAssetContractBalance: failed to get payment token: %v", err)
		return "", fmt.Errorf("failed to get payment token address: %v", err)
	}
	log.Printf("GetAssetContractBalance: payment token is %s", paymentTokenAddr.Hex())

	// Check if payment token is zero address (not configured)
	if paymentTokenAddr.Hex() == "0x0000000000000000000000000000000000000000" {
		log.Printf("GetAssetContractBalance: payment token is zero address, returning 0")
		return "0", nil
	}

	// 2. Get Balance of Payment Token for Asset Contract
	// We can reuse RealEstateToken binding as it implements ERC20 interface (BalanceOf)
	paymentToken, err := contracts.NewRealEstateToken(paymentTokenAddr, s.client)
	if err != nil {
		return "", fmt.Errorf("failed to bind payment token contract: %v", err)
	}

	balance, err := paymentToken.BalanceOf(nil, tokenAddr)
	if err != nil {
		if strings.Contains(err.Error(), "no contract code at given address") {
			log.Printf("GetAssetContractBalance: no contract code for payment token, returning 0")
			return "0", nil
		}
		log.Printf("GetAssetContractBalance: failed to get balance: %v", err)
		return "", fmt.Errorf("failed to get balance: %v", err)
	}
	log.Printf("GetAssetContractBalance: raw balance is %s", balance.String())

	// 3. Get Decimals
	decimals, err := paymentToken.Decimals(nil)
	if err != nil {
		// If failed to get decimals, default to 18 or just return raw
		log.Printf("Failed to get decimals for %s: %v", paymentTokenAddr.Hex(), err)
		return balance.String(), nil
	}

	// 4. Format Balance
	fBalance := new(big.Float).SetInt(balance)
	fDecimals := new(big.Float).SetFloat64(stdmath.Pow10(int(decimals)))
	fResult := new(big.Float).Quo(fBalance, fDecimals)

	return fResult.Text('f', 2), nil // Return with 2 decimal places
}

// GetPaymentTokenDecimals returns the decimals of the payment token for an asset
func (s *BlockchainService) GetPaymentTokenDecimals(assetAddress string) (uint8, error) {
	tokenAddr := common.HexToAddress(assetAddress)
	assetToken, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return 0, fmt.Errorf("failed to bind asset contract: %v", err)
	}

	paymentTokenAddr, err := assetToken.PaymentToken(nil)
	if err != nil {
		return 0, fmt.Errorf("failed to get payment token address: %v", err)
	}

	paymentToken, err := contracts.NewRealEstateToken(paymentTokenAddr, s.client)
	if err != nil {
		return 0, fmt.Errorf("failed to bind payment token contract: %v", err)
	}

	return paymentToken.Decimals(nil)
}

// AddToWhitelist adds a user to the token whitelist
func (s *BlockchainService) AddToWhitelist(assetAddress, userAddress string) (string, error) {
	tokenAddr := common.HexToAddress(assetAddress)
	userAddr := common.HexToAddress(userAddress)

	log.Printf("AddToWhitelist: Adding %s to whitelist of %s", userAddress, assetAddress)

	// Check if already whitelisted
	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return "", fmt.Errorf("failed to bind token contract: %v", err)
	}

	isWhitelisted, err := token.IsWhitelisted(nil, userAddr)
	if err != nil {
		log.Printf("AddToWhitelist: failed to check whitelist status: %v", err)
		// Continue anyway, maybe contract not deployed yet
	} else if isWhitelisted {
		log.Printf("AddToWhitelist: %s already whitelisted on %s", userAddress, assetAddress)
		return "", nil // Already whitelisted
	}

	auth, err := bind.NewKeyedTransactorWithChainID(s.adminPrivateKey, s.chainID)
	if err != nil {
		return "", fmt.Errorf("failed to create transactor: %v", err)
	}

	tx, err := token.AddAddressToWhitelist(auth, userAddr)
	if err != nil {
		return "", fmt.Errorf("failed to add to whitelist: %v", err)
	}

	log.Printf("AddToWhitelist: transaction sent: %s", tx.Hash().Hex())
	return tx.Hash().Hex(), nil
}

// IsWhitelisted checks if a user is on the token whitelist
func (s *BlockchainService) IsWhitelisted(assetAddress, userAddress string) (bool, error) {
	tokenAddr := common.HexToAddress(assetAddress)
	userAddr := common.HexToAddress(userAddress)

	token, err := contracts.NewRealEstateToken(tokenAddr, s.client)
	if err != nil {
		return false, fmt.Errorf("failed to bind token contract: %v", err)
	}

	return token.IsWhitelisted(nil, userAddr)
}

// BatchRestrictCountries adds multiple countries to the restriction list
// Note: This requires the CountryRestrictModule to be deployed and bound to compliance
func (s *BlockchainService) BatchRestrictCountries(tokenAddress string, countries []uint16) error {
	// For now, log the operation - actual implementation requires CountryRestrictModule binding
	log.Printf("BatchRestrictCountries called for token %s with countries: %v", tokenAddress, countries)
	// TODO: Call CountryRestrictModule.batchRestrictCountries through compliance contract
	return nil
}

// BatchUnrestrictCountries removes multiple countries from the restriction list
func (s *BlockchainService) BatchUnrestrictCountries(tokenAddress string, countries []uint16) error {
	log.Printf("BatchUnrestrictCountries called for token %s with countries: %v", tokenAddress, countries)
	// TODO: Call CountryRestrictModule.batchUnrestrictCountries through compliance contract
	return nil
}

// SetMaxBalance sets the maximum token balance per investor
// Note: This requires the MaxBalanceModule to be deployed and bound to compliance
func (s *BlockchainService) SetMaxBalance(tokenAddress string, maxBalance *big.Int) error {
	log.Printf("SetMaxBalance called for token %s with max: %s", tokenAddress, maxBalance.String())
	// TODO: Call MaxBalanceModule.setMaxBalance through compliance contract
	return nil
}

// GetMaxBalance retrieves the current max balance setting for a token
func (s *BlockchainService) GetMaxBalance(tokenAddress string) (*big.Int, error) {
	log.Printf("GetMaxBalance called for token %s", tokenAddress)
	// TODO: Query MaxBalanceModule for max balance
	return big.NewInt(0), nil
}
