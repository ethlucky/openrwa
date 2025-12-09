package contracts

import (
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// IdentityRegistry is a binding to the IdentityRegistry contract
type IdentityRegistry struct {
	address  common.Address
	contract *bind.BoundContract
	client   bind.ContractBackend
}

func NewIdentityRegistry(address common.Address, client bind.ContractBackend) (*IdentityRegistry, error) {
	parsed, err := abi.JSON(strings.NewReader(IdentityRegistryABI))
	if err != nil {
		return nil, err
	}
	return &IdentityRegistry{
		address:  address,
		contract: bind.NewBoundContract(address, parsed, client, client, client),
		client:   client,
	}, nil
}

func (c *IdentityRegistry) AddVerifiedUser(opts *bind.TransactOpts, userAddress common.Address, country uint16, identityHash [32]byte, claimIssuer common.Address) (*types.Transaction, error) {
	return c.contract.Transact(opts, "addVerifiedUser", userAddress, country, identityHash, claimIssuer)
}

func (c *IdentityRegistry) RemoveVerifiedUser(opts *bind.TransactOpts, userAddress common.Address) (*types.Transaction, error) {
	return c.contract.Transact(opts, "removeVerifiedUser", userAddress)
}

func (c *IdentityRegistry) IsUserVerified(opts *bind.CallOpts, userAddress common.Address) (bool, error) {
	var out []interface{}
	err := c.contract.Call(opts, &out, "isUserVerified", userAddress)
	if err != nil {
		return false, err
	}
	return *out[0].(*bool), nil
}
