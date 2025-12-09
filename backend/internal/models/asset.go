package models

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/datatypes"
)

type Asset struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"` // Property description
	Symbol       string `json:"symbol"`
	Location     string `json:"location"`
	AssetType    string `json:"asset_type"`
	TokenAddress string `json:"token_address"`
	OwnerAddress string `json:"owner_address"`

	// Tokenomics Relation
	Tokenomics Tokenomics `json:"tokenomics" gorm:"foreignKey:AssetID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	// SPV Legal Information
	// SPV Legal Information
	SPVName  string `gorm:"column:spv_company_name" json:"spv_name"`          // SPV company name
	SPVRegNo string `gorm:"column:spv_registration_number" json:"spv_reg_no"` // Registration number

	Status     string `json:"status"`      // pending_admin, pending_custodian, verified, deployed, rejected
	AdminNotes string `json:"admin_notes"` // Admin notes for approval/rejection

	// Custodian workflow
	CustodianNotes  string     `json:"custodian_notes"`  // Custodian review notes
	AttestationURL  string     `json:"attestation_url"`  // URL to attestation document
	AttestationHash string     `json:"attestation_hash"` // SHA256 hash of attestation
	VerifiedAt      *time.Time `json:"verified_at"`      // When custodian verified
	ReviewedAt      *time.Time `json:"reviewed_at"`      // When admin completed preliminary review
	DeployedAt      *time.Time `json:"deployed_at"`      // When deployed to blockchain

	// Approval & Compliance
	IssuerSignature string         `json:"issuer_signature"` // EIP-712 signature
	DocumentHashes  datatypes.JSON `json:"document_hashes"`  // Map of filename -> SHA256 hash
	ArweaveTxID     string         `json:"arweave_tx_id"`    // TXID of core docs uploaded to Arweave during approval

	// Sales Configuration
	StartDate     *time.Time `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	MinInvestment string     `json:"min_investment"`
	MaxInvestment string     `json:"max_investment"`
	PaymentToken  string     `json:"payment_token"`
	ChainID       int        `json:"chain_id"`
	SalesStatus   string     `json:"sales_status"` // draft, scheduled, fundraising, closed

	// Financial Highlights
	ProjectedAPY     float64 `json:"projected_apy"`     // e.g., 12.5
	DistributionFreq string  `json:"distribution_freq"` // e.g., "Monthly"

	// Property Specs
	Sqft      int `json:"sqft"`
	Beds      int `json:"beds"`
	Baths     int `json:"baths"`
	YearBuilt int `json:"year_built"`
	LotSize   int `json:"lot_size"`

	// Operational Status
	OccupancyRate   string `json:"occupancy_rate"`   // e.g., "100% Tenanted"
	TenantProfile   string `json:"tenant_profile"`   // e.g., "Family of 4..."
	PropertyManager string `json:"property_manager"` // e.g., "Elite Mgmt"

	// Financial Breakdown
	PurchasePrice     float64 `json:"purchase_price"`
	RenovationReserve float64 `json:"renovation_reserve"`
	OperatingReserve  float64 `json:"operating_reserve"`
	AdminFee          float64 `json:"admin_fee"`
	AnnualRent        float64 `json:"annual_rent"`
	AnnualExpenses    float64 `json:"annual_expenses"`

	// Relations
	Settlement *Settlement `json:"settlement,omitempty" gorm:"foreignKey:AssetID"`

	Images    pq.StringArray `gorm:"type:text[]" json:"images"`
	Documents pq.StringArray `gorm:"type:text[]" json:"documents"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
