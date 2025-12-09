package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"rwa-backend/internal/api/handlers"
	"rwa-backend/internal/api/routes"
	"rwa-backend/internal/blockchain"
	"rwa-backend/internal/blockchain/services"
	"rwa-backend/internal/config"
	"rwa-backend/internal/models"
	"rwa-backend/internal/repository"
	"rwa-backend/internal/service"
	"rwa-backend/internal/storage"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(
		&models.User{},
		&models.Asset{},
		&models.Order{},
		&models.Transaction{},
		&models.FileUpload{},
		&models.Investment{},
		&models.UserAssetSignature{},
		&models.Tokenomics{},
		&models.ExpenseBudget{},
		&models.ExpenseRequest{},
		&models.AssetVendor{},
		&models.Settlement{},
		&models.Blacklist{},
		&models.DividendDistribution{},
		&models.DividendClaim{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	fileUploadRepo := repository.NewFileUploadRepository(db)
	expenseRepo := repository.NewExpenseRepository(db)
	blacklistRepo := repository.NewBlacklistRepository(db)

	// Initialize blockchain service
	blockchainService, err := blockchain.NewBlockchainService(cfg)
	if err != nil {
		log.Printf("⚠️  Blockchain service initialization failed: %v", err)
		// We continue without blockchain service, but deployment will fail if attempted
	} else {
		log.Println("✓ Blockchain service initialized successfully")
	}

	// Initialize Admin Service for KYC
	var adminService *services.AdminService
	if blockchainService != nil {
		// Re-dial client for AdminService (or expose it from blockchainService if possible, but re-dial is safer for now)
		rpcURL := getEnv("RPC_URL", "http://localhost:8545")
		client, err := ethclient.Dial(rpcURL)
		if err != nil {
			log.Printf("⚠️  Failed to dial ethclient for AdminService: %v", err)
		} else {
			chainID, _ := client.ChainID(context.Background())
			signer, err := blockchain.NewSigner(os.Getenv("ADMIN_PRIVATE_KEY"), chainID)
			if err != nil {
				log.Printf("⚠️  Failed to create signer: %v", err)
			} else {
				nonceManager := blockchain.NewNonceManager(client, nil) // No Redis for MVP
				gasEstimator := blockchain.NewGasEstimator(client)

				contracts := services.ContractAddresses{
					IdentityRegistry: common.HexToAddress(os.Getenv("IDENTITY_REGISTRY_ADDRESS")),
					Factory:          common.HexToAddress(os.Getenv("FACTORY_ADDRESS")),
					// Add others if needed
				}

				adminService = services.NewAdminService(client, signer, nonceManager, gasEstimator, contracts)
				log.Println("✓ Admin service initialized successfully")
			}
		}
	}

	// Initialize services
	assetService := service.NewAssetService(assetRepo, blockchainService)
	authService := service.NewAuthService(userRepo, os.Getenv("PRIVY_APP_ID"))
	userService := service.NewUserService(userRepo, adminService, blockchainService, assetRepo)
	orderService := service.NewOrderBook(orderRepo)
	investmentService := service.NewInvestmentService(db, blockchainService)
	expenseService := service.NewExpenseService(expenseRepo)
	blacklistService := service.NewBlacklistService(blacklistRepo)

	// Initialize storage service
	storageService, err := storage.NewStorageService(&storage.Config{
		MinIOEndpoint:    getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinIOAccessKey:   getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey:   getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinIOUseSSL:      getEnv("MINIO_USE_SSL", "false") == "true",
		ArweaveGateway:   getEnv("ARWEAVE_GATEWAY", "https://arweave.net"),
		ArweaveWalletJWK: os.Getenv("ARWEAVE_WALLET_JWK"),
	})
	if err != nil {
		log.Printf("❌ CRITICAL: Failed to initialize storage service: %v", err)
		log.Println("⚠️  File uploads will fail. Please check MinIO configuration.")
		storageService = nil // Ensure it's nil
	} else {
		log.Println("✓ Storage service initialized successfully")
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	assetHandler := handlers.NewAssetHandler(assetService)
	userHandler := handlers.NewUserHandler(userService)
	orderHandler := handlers.NewOrderHandler(orderService)
	dashboardHandler := handlers.NewDashboardHandler(assetService, userService)
	uploadHandler := handlers.NewUploadHandler(storageService, fileUploadRepo)
	expenseHandler := handlers.NewExpenseHandler(expenseService)
	blacklistHandler := handlers.NewBlacklistHandler(blacklistService)
	merkleService := service.NewMerkleService(db)
	merkleHandler := handlers.NewMerkleHandler(merkleService)
	escrowService := service.NewEscrowService(db)
	escrowHandler := handlers.NewEscrowHandler(escrowService)
	complianceService := service.NewComplianceService(blockchainService, assetRepo)
	complianceHandler := handlers.NewComplianceHandler(complianceService)

	handlersStruct := &routes.Handlers{
		Auth:       authHandler,
		Asset:      assetHandler,
		User:       userHandler,
		Order:      orderHandler,
		Dashboard:  dashboardHandler,
		Upload:     uploadHandler,
		Investment: handlers.NewInvestmentHandler(investmentService),
		Expense:    expenseHandler,
		Blacklist:  blacklistHandler,
		Merkle:     merkleHandler,
		Escrow:     escrowHandler,
		Compliance: complianceHandler,
	}

	// Start Event Listeners (Background)
	go func() {
		if blockchainService == nil {
			return
		}
		// Fetch active assets from DB to listen to
		var assets []models.Asset
		if err := db.Where("status = ?", "live").Find(&assets).Error; err != nil {
			log.Printf("Failed to fetch assets for event listening: %v", err)
			return
		}

		for _, asset := range assets {
			if asset.TokenAddress != "" {
				log.Printf("Starting listener for asset %s (%s)", asset.Name, asset.TokenAddress)
				go blockchainService.ListenForInvestedEvents(
					common.HexToAddress(asset.TokenAddress),
					investmentService.ProcessInvestmentEvent,
				)
			}
		}
	}()

	// Setup router
	router := gin.Default()
	routes.SetupRoutes(router, handlersStruct)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func initDB() (*gorm.DB, error) {
	// Get database configuration from environment
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "rwa")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
