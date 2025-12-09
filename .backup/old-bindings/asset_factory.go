package contracts

import (
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// RWAAssetFactory is a binding to the RWAAssetFactory contract
type RWAAssetFactory struct {
	address  common.Address
	contract *bind.BoundContract
	client   bind.ContractBackend
}

func NewRWAAssetFactory(address common.Address, client bind.ContractBackend) (*RWAAssetFactory, error) {
	parsed, err := abi.JSON(strings.NewReader(RWAAssetFactoryABI))
	if err != nil {
		return nil, err
	}
	return &RWAAssetFactory{
		address:  address,
		contract: bind.NewBoundContract(address, parsed, client, client, client),
		client:   client,
	}, nil
}

func (c *RWAAssetFactory) DeployAsset(opts *bind.TransactOpts, name string, symbol string, decimals uint8, owner common.Address) (*types.Transaction, error) {
	return c.contract.Transact(opts, "deployAsset", name, symbol, decimals, owner)
}
