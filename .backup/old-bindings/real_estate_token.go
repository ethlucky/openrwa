package contracts

import (
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// RealEstateToken is a binding to the RealEstateToken contract
type RealEstateToken struct {
	address  common.Address
	contract *bind.BoundContract
	client   bind.ContractBackend
}

func NewRealEstateToken(address common.Address, client bind.ContractBackend) (*RealEstateToken, error) {
	parsed, err := abi.JSON(strings.NewReader(RealEstateTokenABI))
	if err != nil {
		return nil, err
	}
	return &RealEstateToken{
		address:  address,
		contract: bind.NewBoundContract(address, parsed, client, client, client),
		client:   client,
	}, nil
}

func (c *RealEstateToken) Init(opts *bind.TransactOpts, identityRegistry common.Address, compliance common.Address, name string, symbol string, decimals uint8, onchainID common.Address) (*types.Transaction, error) {
	return c.contract.Transact(opts, "init", identityRegistry, compliance, name, symbol, decimals, onchainID)
}

func (c *RealEstateToken) SetCompliance(opts *bind.TransactOpts, compliance common.Address) (*types.Transaction, error) {
	return c.contract.Transact(opts, "setCompliance", compliance)
}

func (c *RealEstateToken) SetDocumentBatch(opts *bind.TransactOpts, names [][32]byte, uris []string, hashes [][32]byte) (*types.Transaction, error) {
	return c.contract.Transact(opts, "setDocumentBatch", names, uris, hashes)
}

func (c *RealEstateToken) AddAgent(opts *bind.TransactOpts, agent common.Address) (*types.Transaction, error) {
	return c.contract.Transact(opts, "addAgent", agent)
}

func (c *RealEstateToken) Mint(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return c.contract.Transact(opts, "mint", to, amount)
}

func (c *RealEstateToken) Burn(opts *bind.TransactOpts, from common.Address, amount *big.Int) (*types.Transaction, error) {
	return c.contract.Transact(opts, "burn", from, amount)
}
