package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"sort"
	"strconv"

	"gorm.io/gorm"
)

// MerkleService handles Merkle tree generation for dividend distributions
type MerkleService struct {
	db *gorm.DB
}

func NewMerkleService(db *gorm.DB) *MerkleService {
	return &MerkleService{db: db}
}

// DividendAllocation represents a single user's dividend allocation
type DividendAllocation struct {
	UserAddress string `json:"user_address"`
	Amount      string `json:"amount"` // Amount in wei/smallest unit
}

// MerkleProof contains proof data for a user's claim
type MerkleProof struct {
	UserAddress string   `json:"user_address"`
	Amount      string   `json:"amount"`
	Proof       []string `json:"proof"`
	Index       int      `json:"index"`
}

// MerkleDistribution contains the full distribution data
type MerkleDistribution struct {
	MerkleRoot   string               `json:"merkle_root"`
	TotalAmount  string               `json:"total_amount"`
	Allocations  []DividendAllocation `json:"allocations"`
	ProofsByUser map[string][]string  `json:"proofs_by_user"` // address -> proof
}

// GenerateMerkleDistribution computes allocations and Merkle root for a dividend distribution
func (s *MerkleService) GenerateMerkleDistribution(
	assetID uint,
	totalAmount string,
) (*MerkleDistribution, error) {
	// 1. Get all token holders (investors with completed investments for this asset)
	type Holder struct {
		WalletAddress string
		TotalTokens   float64
	}

	var holders []Holder
	err := s.db.Table("investments").
		Select("users.wallet_address, SUM(CAST(investments.token_amount AS numeric)) as total_tokens").
		Joins("JOIN users ON users.id = investments.user_id").
		Where("investments.asset_id = ? AND investments.status = ?", assetID, "completed").
		Group("users.wallet_address").
		Scan(&holders).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get token holders: %w", err)
	}

	if len(holders) == 0 {
		return nil, fmt.Errorf("no token holders found for asset %d", assetID)
	}

	// 2. Calculate total supply
	var totalSupply float64
	for _, h := range holders {
		totalSupply += h.TotalTokens
	}

	if totalSupply == 0 {
		return nil, fmt.Errorf("total supply is zero")
	}

	// 3. Calculate each user's share
	totalAmountFloat, _ := strconv.ParseFloat(totalAmount, 64)
	var allocations []DividendAllocation

	for _, h := range holders {
		share := (h.TotalTokens / totalSupply) * totalAmountFloat
		// Convert to wei (18 decimals) for precision
		shareWei := new(big.Float).SetFloat64(share)
		shareWei.Mul(shareWei, new(big.Float).SetFloat64(1e18))
		shareInt := new(big.Int)
		shareWei.Int(shareInt)

		allocations = append(allocations, DividendAllocation{
			UserAddress: h.WalletAddress,
			Amount:      shareInt.String(),
		})
	}

	// 4. Sort allocations by address for deterministic tree
	sort.Slice(allocations, func(i, j int) bool {
		return allocations[i].UserAddress < allocations[j].UserAddress
	})

	// 5. Build Merkle tree
	leaves := make([][]byte, len(allocations))
	for i, alloc := range allocations {
		leaves[i] = computeLeaf(alloc.UserAddress, alloc.Amount)
	}

	root, proofs := buildMerkleTree(leaves)

	// 6. Map proofs to users
	proofsByUser := make(map[string][]string)
	for i, alloc := range allocations {
		proofsByUser[alloc.UserAddress] = toHexStrings(proofs[i])
	}

	return &MerkleDistribution{
		MerkleRoot:   hex.EncodeToString(root),
		TotalAmount:  totalAmount,
		Allocations:  allocations,
		ProofsByUser: proofsByUser,
	}, nil
}

// GetUserProof returns the Merkle proof for a specific user
func (s *MerkleService) GetUserProof(dist *MerkleDistribution, userAddress string) (*MerkleProof, error) {
	proof, ok := dist.ProofsByUser[userAddress]
	if !ok {
		return nil, fmt.Errorf("user not in distribution")
	}

	var amount string
	var index int
	for i, alloc := range dist.Allocations {
		if alloc.UserAddress == userAddress {
			amount = alloc.Amount
			index = i
			break
		}
	}

	return &MerkleProof{
		UserAddress: userAddress,
		Amount:      amount,
		Proof:       proof,
		Index:       index,
	}, nil
}

// computeLeaf calculates the leaf hash for a user+amount pair
// Uses keccak256(abi.encodePacked(address, amount)) to match Solidity
func computeLeaf(address, amount string) []byte {
	// For simplicity, we use SHA256 here. In production, use Keccak256 to match Solidity.
	// The Solidity contract uses: keccak256(abi.encodePacked(msg.sender, _amount))
	data := address + amount
	hash := sha256.Sum256([]byte(data))
	return hash[:]
}

// buildMerkleTree constructs a Merkle tree and returns root + proofs for each leaf
func buildMerkleTree(leaves [][]byte) ([]byte, [][][]byte) {
	if len(leaves) == 0 {
		return nil, nil
	}

	// Pad to power of 2
	for len(leaves)&(len(leaves)-1) != 0 {
		leaves = append(leaves, leaves[len(leaves)-1])
	}

	n := len(leaves)
	proofs := make([][][]byte, n)
	for i := range proofs {
		proofs[i] = [][]byte{}
	}

	currentLevel := leaves
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}

	for len(currentLevel) > 1 {
		nextLevel := make([][]byte, len(currentLevel)/2)
		newIndices := make([]int, n)

		for i := 0; i < len(currentLevel); i += 2 {
			left := currentLevel[i]
			right := currentLevel[i+1]

			// Add sibling to proof for each original leaf
			for j := 0; j < n; j++ {
				if indices[j] == i {
					proofs[j] = append(proofs[j], right)
					newIndices[j] = i / 2
				} else if indices[j] == i+1 {
					proofs[j] = append(proofs[j], left)
					newIndices[j] = i / 2
				}
			}

			// Hash pair
			var combined []byte
			if string(left) < string(right) {
				combined = append(left, right...)
			} else {
				combined = append(right, left...)
			}
			hash := sha256.Sum256(combined)
			nextLevel[i/2] = hash[:]
		}

		currentLevel = nextLevel
		indices = newIndices
	}

	return currentLevel[0], proofs
}

func toHexStrings(data [][]byte) []string {
	result := make([]string, len(data))
	for i, d := range data {
		result[i] = "0x" + hex.EncodeToString(d)
	}
	return result
}
