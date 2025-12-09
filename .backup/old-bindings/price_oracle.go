package contracts

import (
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// RWAPriceOracle is a binding to the RWAPriceOracle contract
type RWAPriceOracle struct {
	address  common.Address
	contract *bind.BoundContract
	client   bind.ContractBackend
}

func NewRWAPriceOracle(address common.Address, client bind.ContractBackend) (*RWAPriceOracle, error) {
	parsed, err := abi.JSON(strings.NewReader(RWAPriceOracleABI))
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracle{
		address:  address,
		contract: bind.NewBoundContract(address, parsed, client, client, client),
		client:   client,
	}, nil
}

func (c *RWAPriceOracle) UpdatePrice(opts *bind.TransactOpts, token common.Address, price *big.Int) (*types.Transaction, error) {
	return c.contract.Transact(opts, "updatePrice", token, price)
}

func (c *RWAPriceOracle) GetPrice(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := c.contract.Call(opts, &out, "getPrice", token)
	if err != nil {
		return nil, err
	}
	return *out[0].(**big.Int), nil
}
