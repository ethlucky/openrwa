package routes

import (
	"rwa-backend/internal/api/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Handlers holds all HTTP handlers
type Handlers struct {
	Auth       *handlers.AuthHandler
	Asset      *handlers.AssetHandler
	User       *handlers.UserHandler
	Order      *handlers.OrderHandler
	Dashboard  *handlers.DashboardHandler
	Upload     *handlers.UploadHandler
	Investment *handlers.InvestmentHandler
	Expense    *handlers.ExpenseHandler
	Blacklist  *handlers.BlacklistHandler
	Merkle     *handlers.MerkleHandler
	Escrow     *handlers.EscrowHandler
	Compliance *handlers.ComplianceHandler
}

// SetupRoutes configures all application routes
func SetupRoutes(router *gin.Engine, h *Handlers) {
	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public routes
	public := router.Group("/")
	{
		public.POST("/auth/login", h.Auth.Login)
		public.POST("/auth/wallet-login", h.Auth.LoginWithWallet)
	}

	// Protected routes (auth middleware disabled for MVP)
	authorized := router.Group("/")
	{
		// User routes
		authorized.GET("/user/profile", h.Auth.GetProfile)
		authorized.POST("/user/bind-email", h.Auth.BindEmail)

		// Asset routes
		authorized.GET("/assets", h.Asset.List)
		authorized.GET("/assets/pending", h.Asset.GetPendingAssets) // Must be before :id route
		authorized.GET("/assets/:id", h.Asset.GetByID)
		authorized.POST("/assets", h.Asset.Create)
		authorized.PATCH("/assets/:id/status", h.Asset.UpdateStatus)
		authorized.PUT("/assets/:id", h.Asset.UpdateAsset)
		authorized.DELETE("/assets/:id", h.Asset.Delete)
		authorized.GET("/assets/:id/dividends", h.Asset.GetAssetDividends)
		authorized.POST("/assets/:id/dividends", h.Asset.RecordDividendDistribution)

		// Admin workflow routes
		authorized.POST("/admin/assets/:id/preliminary-review", h.Asset.AdminPreliminaryReview)
		authorized.POST("/admin/assets/:id/approve", h.Asset.AdminApprove)
		authorized.POST("/admin/assets/:id/deploy", h.Asset.AdminDeploy)
		authorized.PUT("/admin/assets/:id/sales", h.Asset.UpdateSalesConfig)
		authorized.PUT("/admin/assets/:id/tokenomics", h.Asset.UpdateTokenomics)
		authorized.POST("/admin/assets/:id/publish", h.Asset.PublishAsset)
		authorized.POST("/admin/assets/:id/pause", h.Asset.PauseAsset)
		authorized.POST("/admin/assets/:id/unpause", h.Asset.UnpauseAsset)
		authorized.POST("/admin/assets/:id/finalize", h.Asset.FinalizeSale)
		authorized.GET("/admin/assets/:id/balance", h.Asset.GetAssetBalance)

		// Custodian workflow routes
		authorized.GET("/custodian/assets/pending", h.Asset.GetPendingCustodianAssets)
		authorized.GET("/custodian/assets/history", h.Asset.GetCustodiedAssets)
		authorized.GET("/custodian/escrow", h.Investment.GetEscrowDashboard)
		authorized.POST("/custodian/assets/:id/verify", h.Asset.CustodianVerify)
		authorized.POST("/custodian/assets/:id/reject", h.Asset.CustodianReject)

		// User management
		authorized.GET("/users/:address", h.User.GetProfile)
		authorized.GET("/admin/users", h.User.ListUsers)
		authorized.POST("/users/kyc/verify", h.User.VerifyKYC)
		authorized.POST("/admin/users/:address/freeze", h.User.FreezeUser)
		authorized.POST("/admin/users/:address/unfreeze", h.User.UnfreezeUser)

		authorized.POST("/users/claims", h.User.RecordDividendClaim)
		authorized.GET("/users/claims", h.User.GetDividendHistory)

		// Order routes
		authorized.POST("/investments", h.Order.PlaceOrder)
		authorized.GET("/investments", h.Order.ListOrders)

		// Investment routes (Method B)
		authorized.POST("/investments/sign-docs", h.Investment.SignDocs)
		authorized.GET("/investments/check-signature", h.Investment.CheckSignature)
		authorized.POST("/investments/validate", h.Investment.Validate)
		authorized.POST("/investments/permit", h.Investment.Permit)
		authorized.POST("/investments/mint", h.Investment.Mint)

		// Dashboard
		authorized.GET("/dashboard/stats", h.Dashboard.GetStats)

		// File upload/management
		authorized.POST("/upload", h.Upload.UploadFile)
		authorized.GET("/upload/:category", h.Upload.ListFiles)
		authorized.GET("/upload/verify/:hash", h.Upload.VerifyFile)
		authorized.GET("/upload/presigned/:bucket/:filename", h.Upload.GetFilePresignedURL)
		authorized.DELETE("/upload/:category/:filename", h.Upload.DeleteFile)

		// Direct file access (redirects to presigned URL)
		authorized.GET("/sensitive/:filename", h.Upload.ServeFile)

		// Expenses
		authorized.POST("/assets/:id/expenses/budgets", h.Expense.CreateBudget)
		authorized.GET("/assets/:id/expenses/budgets", h.Expense.GetBudgets)
		authorized.DELETE("/assets/:id/expenses/budgets/:budgetId", h.Expense.DeleteBudget)
		authorized.POST("/assets/:id/expenses/requests", h.Expense.CreateRequest)
		authorized.PUT("/assets/:id/expenses/requests/:requestId", h.Expense.UpdateRequest)
		authorized.GET("/assets/:id/expenses/requests", h.Expense.GetRequests)

		// Vendor Routes
		authorized.POST("/assets/:id/expenses/vendors", h.Expense.CreateVendor)
		authorized.GET("/assets/:id/expenses/vendors", h.Expense.GetVendors)
		authorized.PUT("/assets/:id/expenses/vendors/:vendorId", h.Expense.UpdateVendor)
		authorized.DELETE("/assets/:id/expenses/vendors/:vendorId", h.Expense.DeleteVendor)

		// Custodian Expenses
		authorized.GET("/custodian/expenses", h.Expense.GetRequestsPaginated)
		authorized.GET("/custodian/expenses/pending", h.Expense.GetPendingRequests)
		authorized.POST("/custodian/expenses/requests/:id/approve", h.Expense.ApproveRequest)
		authorized.POST("/custodian/expenses/requests/:id/reject", h.Expense.RejectRequest)

		// Blacklist Routes
		authorized.GET("/admin/blacklist", h.Blacklist.ListBlacklist)
		authorized.POST("/admin/blacklist", h.Blacklist.AddToBlacklist)
		authorized.DELETE("/admin/blacklist/:id", h.Blacklist.RemoveFromBlacklist)
		authorized.GET("/admin/blacklist/check/:value", h.Blacklist.CheckBlacklist)

		// Portfolio
		authorized.GET("/portfolio/:address", h.Investment.GetPortfolio)

		// Merkle Dividend Routes
		if h.Merkle != nil {
			authorized.POST("/dividends/:assetId/prepare", h.Merkle.PrepareDividend)
			authorized.GET("/dividends/:assetId/proof/:address", h.Merkle.GetProof)
			authorized.GET("/dividends/:assetId/root", h.Merkle.GetMerkleRoot)
		}

		// Escrow Routes
		if h.Escrow != nil {
			authorized.GET("/escrow/:assetId/status", h.Escrow.GetEscrowStatus)
			authorized.POST("/escrow/:assetId/configure", h.Escrow.ConfigureEscrow)
			authorized.POST("/escrow/:assetId/cancel", h.Escrow.CancelSale)
			authorized.POST("/escrow/:assetId/finalize", h.Escrow.FinalizeSale)
			authorized.GET("/escrow/:assetId/deposit/:address", h.Escrow.GetUserDeposit)
		}

		// Compliance Routes
		if h.Compliance != nil {
			authorized.GET("/admin/compliance/:assetId", h.Compliance.GetComplianceConfig)
			authorized.POST("/admin/compliance/:assetId/countries", h.Compliance.SetRestrictedCountries)
			authorized.PUT("/admin/compliance/:assetId/max-balance", h.Compliance.SetMaxBalance)
		}
	}

	// Additional public routes
	public.GET("/marketing/:filename", h.Upload.ServeFile)
}
