package models

import "time"

type Tokenomics struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AssetID   uint      `json:"asset_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	HardCap     string `json:"hard_cap"`     // Hard cap amount
	SoftCap     string `json:"soft_cap"`     // Soft cap amount
	TokenPrice  string `json:"token_price"`  // Token price
	Decimals    int    `json:"decimals"`     // Token decimals (default 18)
	TokenName   string `json:"token_name"`   // ERC20 Token Name
	TokenSymbol string `json:"token_symbol"` // ERC20 Token Symbol
	TotalSupply string `json:"total_supply"`
	NAV         string `json:"nav"`
}
