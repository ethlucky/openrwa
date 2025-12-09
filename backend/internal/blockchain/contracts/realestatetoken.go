// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// RealEstateTokenMetaData contains all meta data concerning the RealEstateToken contract.
var RealEstateTokenMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addAddressToWhitelist\",\"inputs\":[{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addAgent\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"_owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_spender\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"batchBurn\",\"inputs\":[{\"name\":\"_userAddresses\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchForcedTransfer\",\"inputs\":[{\"name\":\"_fromList\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_toList\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchFreezePartialTokens\",\"inputs\":[{\"name\":\"_userAddresses\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchMint\",\"inputs\":[{\"name\":\"_toList\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchSetAddressFrozen\",\"inputs\":[{\"name\":\"_userAddresses\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_freeze\",\"type\":\"bool[]\",\"internalType\":\"bool[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchTransfer\",\"inputs\":[{\"name\":\"_toList\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"batchUnfreezePartialTokens\",\"inputs\":[{\"name\":\"_userAddresses\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"_amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"burn\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"compliance\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIModularCompliance\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"custodian\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"decreaseAllowance\",\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_subtractedValue\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"finalizeSale\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"forcedTransfer\",\"inputs\":[{\"name\":\"_from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"freezePartialTokens\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getFrozenTokens\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"identityRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIIdentityRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"increaseAllowance\",\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_addedValue\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"init\",\"inputs\":[{\"name\":\"_identityRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_compliance\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_symbol\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_decimals\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_onchainID\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_paymentToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"init\",\"inputs\":[{\"name\":\"_identityRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_compliance\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_symbol\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_decimals\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_onchainID\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"invest\",\"inputs\":[{\"name\":\"assetId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"paymentAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"v\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"r\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"s\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isAgent\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isFrozen\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isWhitelisted\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"mint\",\"inputs\":[{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nonces\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"onchainID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paymentToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"recoveryAddress\",\"inputs\":[{\"name\":\"_lostWallet\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_newWallet\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_investorOnchainID\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeAddressFromWhitelist\",\"inputs\":[{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeAgent\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAddressFrozen\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_freeze\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setCompliance\",\"inputs\":[{\"name\":\"_compliance\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setDocument\",\"inputs\":[{\"name\":\"_name\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"_uri\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_documentHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setIdentityRegistry\",\"inputs\":[{\"name\":\"_identityRegistry\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setName\",\"inputs\":[{\"name\":\"_name\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setOnchainID\",\"inputs\":[{\"name\":\"_onchainID\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setSymbol\",\"inputs\":[{\"name\":\"_symbol\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"_from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unfreezePartialTokens\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"version\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"withdrawFee\",\"inputs\":[{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AddressFrozen\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_isFrozen\",\"type\":\"bool\",\"indexed\":true,\"internalType\":\"bool\"},{\"name\":\"_owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AgentAdded\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AgentRemoved\",\"inputs\":[{\"name\":\"_agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ComplianceAdded\",\"inputs\":[{\"name\":\"_compliance\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DocumentUpdated\",\"inputs\":[{\"name\":\"name\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"uri\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"contentHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FeeWithdrawn\",\"inputs\":[{\"name\":\"recipient\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityRegistryAdded\",\"inputs\":[{\"name\":\"_identityRegistry\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Invested\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RecoverySuccess\",\"inputs\":[{\"name\":\"_lostWallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_newWallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_investorOnchainID\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SaleFinalized\",\"inputs\":[{\"name\":\"custodian\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"totalRaised\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TokensFrozen\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TokensUnfrozen\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"_userAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UpdatedTokenInformation\",\"inputs\":[{\"name\":\"_newName\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"_newSymbol\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"_newDecimals\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"_newVersion\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"_newOnchainID\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WhitelistAdded\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WhitelistRemoved\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false}]",
	Bin: "0x610120806040523462000125576020600c9160ff19606e5416606e5562000026816200012a565b828152016b52574120506c6174666f726d60a01b81522060e0526001602060405162000052816200012a565b82815201603160f81b815220610100908082524660a05260e0516040519160208301917f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f8352604084015260608301524660808301523060a083015260a0825260c082019180831060018060401b038411176200010f57826040525190206080523060c052614f49918262000147833960805182614d36015260a05182614e01015260c05182614d00015260e05182614d8501525181614dab0152f35b634e487b7160e01b600052604160045260246000fd5b600080fd5b604081019081106001600160401b038211176200010f5760405256fe6080604052600436101561001257600080fd5b6000803560e01c8063010648ca1461341957806306fdde0314613385578063095ea7b31461335e578063116201f514613062578063125c4a3314612f8e578063134e18f414612f61578063158b1a5714612f2857806318160ddd14612f0a5780631a7af37914612e595780631fe56f7d14612d715780631ffbb06414612d4d57806323b872dd14612d24578063286dd3f514612cba5780633013ce2914612c91578063313ce56714612c70578063375b74c314612c475780633950935114612bfe5780633af32abf14612bbf5780633d1ddc5b14612b2c5780633f4ba83a14612a9357806340c10f19146128b957806342a47abc146128015780634710362d146127095780634a6cc677146124c757806354fd4d50146124ab5780635c975abb146124885780636290865d1461245f578063685731071461223657806370a08231146121fd578063715018a61461219f5780637599ddb514611bc55780637b9417c814611b585780637ecebe0014611b1f5780638456cb5914611abb57806384e79842146119e857806388d695b2146119895780638da5cb5b146119605780639285948a1461191257806395d89b411461183b57806397a6278e146117605780639dc29fac146115625780639fc1d0e71461153c578063a457c2d7146114e0578063a9059cbb1461149f578063aa9293801461129c578063aba637051461126f578063b84c82461461114b578063c47f002714610fab578063c69c09cf14610f23578063cbf3f86114610eb0578063dd62ed3e14610e61578063e583983614610e22578063f2fde38b14610d91578063f898178914610c8b578063f91b619c146105d5578063fc7e5fa8146104b85763fd9be5221461029057600080fd5b346104b55760403660031901126104b5576102a9613697565b6024356102b4614a6d565b6001600160a01b0382811692908315610471576102d2831515614cb1565b60a35416604051916370a0823160e01b83523060048401526020928381602481865afa80156104665785918891610430575b50106103f65760405163a9059cbb60e01b81526001600160a01b03919091166004820152602481018490529082908290604490829089905af19081156103eb5785916103be575b5015610384577fb69e29a46d63092cadaa0577b63f2df489a350647b283ea59c6e84d70668f87a9160409182519182524290820152a280f35b6064906040519062461bcd60e51b825260048201526013602482015272119959481d1c985b9cd9995c8819985a5b1959606a1b6044820152fd5b6103de9150823d84116103e4575b6103d681836137dc565b810190613d6b565b3861034b565b503d6103cc565b6040513d87823e3d90fd5b60405162461bcd60e51b8152600481018490526012602482015271496e73756666696369656e742066756e647360701b6044820152606490fd5b809250858092503d831161045f575b61044981836137dc565b8101031261045a5784905138610304565b600080fd5b503d61043f565b6040513d89823e3d90fd5b606460405162461bcd60e51b815260206004820152602060248201527f526563697069656e742063616e6e6f74206265207a65726f20616464726573736044820152fd5b80fd5b50346104b5576104c736613719565b929091845b8181106104d7578580f35b6104ea6104e5828486613caf565b613cd5565b6104f5828787613caf565b3590610508610503336138ad565b613bfe565b60018060a01b031690818852602090606682526040892054606d908184526105348360408d2054613bad565b1161059257918184936105767fa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a459460408e61058d9a9981528487522054613bad565b90858d52835260408c2055604051908152a2613ca0565b6104cc565b6064836040519062461bcd60e51b825280600483015260248201527f416d6f756e74206578636565647320617661696c61626c652062616c616e63656044820152fd5b50346104b55760c03660031901126104b5576105ef613697565b6105f76136ad565b6044356001600160401b038111610c8757610616903690600401613843565b916064356001600160401b038111610c8357610636903690600401613843565b61063e6136d9565b906106476136c3565b9086549560ff8760081c161596878098610c76575b8015610c5f575b15610c035760ff198116600117895587610bf2575b506033546001600160a01b0316610bb7576001600160a01b038516151580610ba5575b6106a490613861565b6040516020810190602082526106cf816106c16040820186613657565b03601f1981018352826137dc565b51902060405160208101906020825260006040820152604081526106f2816137c1565b519020141580610b55575b61070690613920565b601260ff851611610b105761072a60ff895460081c1661072581614a0d565b614a0d565b61073333614ac5565b8051906001600160401b038211610afc57819061075a8261075560695461396c565b6139a6565b602090601f8311600114610a86578a92610a7b575b50508160011b916000199060031b1c1916176069555b8051906001600160401b038211610a67576107aa826107a5606a5461396c565b613a05565b602090601f83116001146109ef576001949392918991836109e4575b5050600019600383901b1c191690841b17606a555b606b54916101008460a81b0392839260ff6affffffffffffffffffffff60a81b94859260081b16931691161717606b55606e54918360ff19841617606e55610821614a6d565b8460081b1691161717606e5560018060a01b03167fd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c8480a2610861614a6d565b606f5483906001600160a01b0316806109a0575b505060018060a01b0316828181606f54826001600160601b0360a01b821617606f551617803b1561099c57818091602460405180948193631ffad50160e11b83523060048401525af1801561099157610979575b50807f7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b691a2606b546108f9613a64565b610901613a95565b600080516020614ef483398151915261093861091b613b20565b9360405191829160ff60018060a01b038960081c16981683613b93565b0390a46109425780f35b61ff001981541681557f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498602060405160018152a180f35b61098290613798565b61098d5782386108c9565b8280fd5b6040513d84823e3d90fd5b5080fd5b803b1561099c5781809160246040518094819363040db3b560e41b83523060048401525af180156109915715610875576109d990613798565b61098d578238610875565b0151905038806107c6565b90606a8952600080516020614ed483398151915291895b601f1985168110610a4f57509183916001969594938794601f19811610610a36575b505050811b01606a556107db565b015160001960f88460031b161c19169055388080610a28565b91926020600181928685015181550194019201610a06565b634e487b7160e01b88526041600452602488fd5b01519050388061076f565b925060698a52600080516020614e94833981519152908a935b601f1984168510610ae1576001945083601f19811610610ac8575b505050811b01606955610785565b015160001960f88460031b161c19169055388080610aba565b81810151835560209485019460019093019290910190610a9f565b634e487b7160e01b89526041600452602489fd5b60405162461bcd60e51b815260206004820152601960248201527f646563696d616c73206265747765656e203020616e64203138000000000000006044820152606490fd5b50610706604051602081019060208252610b76816106c16040820188613657565b5190206040516020810190602082526000604082015260408152610b99816137c1565b519020141590506106fd565b506001600160a01b038616151561069b565b60405162461bcd60e51b8152602060048201526013602482015272185b1c9958591e481a5b9a5d1a585b1a5e9959606a1b6044820152606490fd5b61ffff191661010117885538610678565b60405162461bcd60e51b815260206004820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201526d191e481a5b9a5d1a585b1a5e995960921b6064820152608490fd5b50303b1580156106635750600160ff821614610663565b50600160ff82161061065c565b8480fd5b8380fd5b50346104b55760203660031901126104b557610ca5613697565b610cad614a6d565b606f546001600160a01b0391908390831680610d4d575b505016818181606f54826001600160601b0360a01b821617606f551617803b1561099c57818091602460405180948193631ffad50160e11b83523060048401525af1801561099157610d39575b50807f7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b691a280f35b610d4290613798565b61099c578138610d11565b803b1561099c5781809160246040518094819363040db3b560e41b83523060048401525af180156109915715610cc457610d8690613798565b61098d578238610cc4565b50346104b55760203660031901126104b557610dab613697565b610db3614a6d565b6001600160a01b03811615610dce57610dcb90614ac5565b80f35b60405162461bcd60e51b815260206004820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201526564647265737360d01b6064820152608490fd5b50346104b55760203660031901126104b55760209060ff906040906001600160a01b03610e4d613697565b168152606c84522054166040519015158152f35b50346104b55760403660031901126104b557610e7b613697565b6040610e856136ad565b9260018060a01b03809316815260676020522091166000526020526020604060002054604051908152f35b50346104b55760203660031901126104b557610eca613697565b610ed2614a6d565b606e8054610100600160a81b031916600883901b610100600160a81b03161790556001600160a01b03167fd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c8280a280f35b50346104b55760403660031901126104b557610f3d613697565b6024359081151590818303610c8757610f8290610f5c610503336138ad565b60018060a01b031692838552606c602052604085209060ff801983541691151516179055565b33917f7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f4368480a480f35b50346104b557602090816003193601126104b5576001600160401b039160043583811161098d57610fe090369060040161362a565b9190610fea614a6d565b6040519461104583870184815287611006604082018887613bdd565b039761101a601f19998a81018352826137dc565b51902060405185810190868252600060408201526040815261103b816137c1565b5190201415613920565b83116111375761105a8361075560695461396c565b8391601f84116001146110c757508383949550926110bc575b50508160011b916000199060031b1c1916176069555b606b54611094613a64565b61109c613a95565b600080516020614ef48339815191526110b661091b613b20565b0390a480f35b013590503880611073565b919483169460698552600080516020614e948339815191529285905b87821061111f575050836001959610611105575b505050811b01606955611089565b0135600019600384901b60f8161c191690553880806110f7565b806001849682949587013581550195019201906110e3565b634e487b7160e01b84526041600452602484fd5b50346104b557602090816003193601126104b5576001600160401b039160043583811161098d5761118090369060040161362a565b919061118a614a6d565b604051946111a683870184815287611006604082018887613bdd565b8311611137576111bb836107a5606a5461396c565b8391601f84116001146111ff57508383949550926111f4575b50508160011b916000199060031b1c191617606a55606b54611094613a64565b0135905038806111d4565b9194831694606a8552600080516020614ed48339815191529285905b87821061125757505083600195961061123d575b505050811b01606a55611089565b0135600019600384901b60f8161c1916905538808061122f565b8060018496829495870135815501950192019061121b565b50346104b557806003193601126104b557606b5460405160089190911c6001600160a01b03168152602090f35b50346104b55760208060031936011261099c576004356112ba614a6d565b60a4546001600160a01b039081168015611466576112d9831515614cb1565b8160a35416906040516370a0823160e01b81523060048201528581602481865afa80156104665785918891611435575b50106113f05760405163a9059cbb60e01b81526001600160a01b03919091166004820152602481018490529084908290604490829089905af19081156103eb5785916113d3575b501561138e577f9900710ed02b4a0f506b2136bff1db79a3e8ca4266134d03c97559e66f5bccd99160409160a454169382519182524290820152a280f35b60405162461bcd60e51b815260048101849052601a60248201527f536574746c656d656e74207472616e73666572206661696c65640000000000006044820152606490fd5b6113ea9150843d86116103e4576103d681836137dc565b38611350565b60405162461bcd60e51b815260048101869052601c60248201527f496e73756666696369656e742066756e647320746f20736574746c65000000006044820152606490fd5b809250878092503d831161145f575b61144e81836137dc565b8101031261045a5784905138611309565b503d611444565b60405162461bcd60e51b815260048101859052601160248201527010dd5cdd1bd91a585b881b9bdd081cd95d607a1b6044820152606490fd5b50346104b55760403660031901126104b55760206114d66114be613697565b6114cd60ff606e541615613c61565b602435906143cf565b6040519015158152f35b50346104b55760403660031901126104b557611531906040611500613697565b9133815260676020522060018060a01b03821660005260205261152a602435604060002054613bd0565b903361490b565b602060405160018152f35b50346104b55760206114d661155036613763565b9161155d610503336138ad565b614576565b50346104b55760403660031901126104b55761157c613697565b9060243561158c610503336138ad565b60018060a01b0392838116938484526020606681528360408620541061171c5785855260668152856115cb6040872054606d8452604088205490613bd0565b828187116116d3575b5050156116855785600080516020614eb48339815191528697928793845260668152611604876040862054613bd0565b83855260668252604085205561161c87606854613bd0565b606855604051878152a3606f541691823b156116805760405163469753b960e11b81526001600160a01b0392909216600483015260248201529082908290604490829084905af18015610991576116705750f35b61167990613798565b6104b55780f35b505050fd5b6084906040519062461bcd60e51b82526004820152602160248201527f45524332303a206275726e2066726f6d20746865207a65726f206164647265736044820152607360f81b6064820152fd5b6116ec600080516020614e748339815191529288613bd0565b838952606d82526117018160408b2054613bd0565b848a52606d835260408a2055604051908152a28538826115d4565b6064906040519062461bcd60e51b82526004820152601d60248201527f63616e6e6f74206275726e206d6f7265207468616e2062616c616e63650000006044820152fd5b50346104b55760203660031901126104b55761177a613697565b611782614a6d565b6001600160a01b03811690611798821515613861565b6117a1816138ad565b156117ec576001600160a01b03166000908152606560205260409020805460ff191690557fed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b8280a280f35b60405162461bcd60e51b815260206004820152602160248201527f526f6c65733a206163636f756e7420646f6573206e6f74206861766520726f6c6044820152606560f81b6064820152608490fd5b50346104b557806003193601126104b5576040519080606a5461185d8161396c565b808552916001918083169081156118e8575060011461189f575b61189b85611887818703826137dc565b604051918291602083526020830190613657565b0390f35b9250606a8352600080516020614ed48339815191525b8284106118d05750505081016020016118878261189b611877565b805460208587018101919091529093019281016118b5565b86955061189b9693506020925061188794915060ff191682840152151560051b8201019293611877565b50346104b55760603660031901126104b55761192c613697565b6119346136ad565b906044356001600160a01b038116810361045a576020926114d69261195b610503336138ad565b613fbe565b50346104b557806003193601126104b5576033546040516001600160a01b039091168152602090f35b50346104b55761199836613719565b9091845b8181106119a7578580f35b806119dd6119bc6104e56119e394868a613caf565b6119c7838789613caf565b35906119d860ff606e541615613c61565b6143cf565b50613ca0565b61199c565b50346104b55760203660031901126104b557611a02613697565b611a0a614a6d565b6001600160a01b03811690611a20821515613861565b611a29816138ad565b611a76576001600160a01b03166000908152606560205260409020805460ff191660011790557ff68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec58280a280f35b60405162461bcd60e51b815260206004820152601f60248201527f526f6c65733a206163636f756e7420616c72656164792068617320726f6c65006044820152606490fd5b50346104b557806003193601126104b557611ad8610503336138ad565b6001606e54611aea60ff821615613c61565b60ff191617606e557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a2586020604051338152a180f35b50346104b55760203660031901126104b5576020906040906001600160a01b03611b47613697565b16815260a583522054604051908152f35b50346104b55760203660031901126104b557611b72613697565b611b7e610503336138ad565b6001600160a01b031680825260a260205260408220805460ff191660011790557f4790a4adb426ca2345bb5108f6e454eae852a7bf687544cd66a7270dff3a41d68280a280f35b50346104b5576101003660031901126104b557611be0613697565b611be86136ad565b6044356001600160401b038111610c8757611c07903690600401613843565b916064356001600160401b038111610c8357611c27903690600401613843565b91611c306136d9565b91611c396136c3565b60c43593906001600160a01b038516850361045a5760e435956001600160a01b038716870361045a5788549760ff8960081c16159889809a612192575b801561217b575b15610c035760ff1981166001178b558961216a575b506033546001600160a01b0316610bb7576001600160a01b038516151580612158575b611cbe90613861565b604051602081019060208252611cdb816106c16040820186613657565b5190206040516020810190602082526000604082015260408152611cfe816137c1565b519020141580612108575b611d1290613920565b601260ff851611610b1057611d3160ff8b5460081c1661072581614a0d565b611d3a33614ac5565b8051906001600160401b0382116120f4578190611d5c8261075560695461396c565b602090601f831160011461207e578c92612073575b50508160011b916000199060031b1c1916176069555b8051906001600160401b03821161205f57611da7826107a5606a5461396c565b602090601f8311600114611fe7576001949392918b9183611fdc575b5050600019600383901b1c191690841b17606a555b606b54916101008460a81b0392839260ff6affffffffffffffffffffff60a81b94859260081b16931691161717606b55606e54918360ff19841617606e55611e1e614a6d565b8460081b1691161717606e5560018060a01b03167fd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c8680a2611e5e614a6d565b606f5485906001600160a01b031680611f98575b505060018060a01b031692606f54938581816001600160601b0360a01b978289821617606f551617803b1561099c57818091602460405180948193631ffad50160e11b83523060048401525af1801561099157611f80575b50807f7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b691a2606b54611efa613a64565b611f02613a95565b600080516020614ef4833981519152611f1c61091b613b20565b0390a4611f47575b60a3805484166001600160a01b0392831617905560a48054909316911617905580f35b61ff001984541684557f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498602060405160018152a1611f24565b611f8990613798565b611f94578538611eca565b8580fd5b803b1561099c5781809160246040518094819363040db3b560e41b83523060048401525af180156109915715611e7257611fd190613798565b610c83578438611e72565b015190503880611dc3565b90606a8b52600080516020614ed4833981519152918b5b601f198516811061204757509183916001969594938794601f1981161061202e575b505050811b01606a55611dd8565b015160001960f88460031b161c19169055388080612020565b91926020600181928685015181550194019201611ffe565b634e487b7160e01b8a52604160045260248afd5b015190503880611d71565b925060698c52600080516020614e94833981519152908c935b601f19841685106120d9576001945083601f198116106120c0575b505050811b01606955611d87565b015160001960f88460031b161c191690553880806120b2565b81810151835560209485019460019093019290910190612097565b634e487b7160e01b8b52604160045260248bfd5b50611d12604051602081019060208252612129816106c16040820188613657565b519020604051602081019060208252600060408201526040815261214c816137c1565b51902014159050611d09565b506001600160a01b0386161515611cb5565b61ffff1916610101178a5538611c92565b50303b158015611c7d5750600160ff821614611c7d565b50600160ff821610611c76565b50346104b557806003193601126104b5576121b8614a6d565b603380546001600160a01b031981169091556000906001600160a01b03167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08280a380f35b50346104b55760203660031901126104b5576020906040906001600160a01b03612225613697565b168152606683522054604051908152f35b50346104b55761224536613719565b929091845b818110612255578580f35b6122636104e5828486613caf565b61226e828787613caf565b359061227c610503336138ad565b606e5460405163b9209e3360e01b81526001600160a01b03838116600483015291602491602091829082908590829060081c88165afa908115612454578c91612437575b50156123f957606f80546040516372331c7360e11b8152600060048201526001600160a01b0387166024820152604481018890529193919083908290606490829089165afa9081156123ee578d916123d1575b501561239457505090829161232a858c9695614852565b541691823b15610c8757604051635f8dead360e01b81526001600160a01b0392909216600483015260248201529082908290604490829084905af1801561099157612380575b505061237b90613ca0565b61224a565b61238990613798565b611f94578538612370565b9060176064926040519262461bcd60e51b845260048401528201527610dbdb5c1b1a585b98d9481b9bdd08199bdb1b1bddd959604a1b6044820152fd5b6123e89150833d85116103e4576103d681836137dc565b38612313565b6040513d8f823e3d90fd5b60196064926040519262461bcd60e51b845260048401528201527824b232b73a34ba3c9034b9903737ba103b32b934b334b2b21760391b6044820152fd5b61244e9150823d84116103e4576103d681836137dc565b386122c0565b6040513d8e823e3d90fd5b50346104b557806003193601126104b557606f546040516001600160a01b039091168152602090f35b50346104b557806003193601126104b557602060ff606e54166040519015158152f35b50346104b557806003193601126104b55761189b611887613a64565b50346104b5576124d636613719565b90939291835b8181106124e7578480f35b6124f56104e5828487613caf565b612500828589613caf565b359061250e610503336138ad565b6001600160a01b038181168089526066602081815260408b205490919086116126c457828b528082528260408c2054838d612553606d93848452604083205490613bd0565b92838b1161267c575b505050501561262d578291600080516020614eb4833981519152918c94855280825261258c886040872054613bd0565b908486528252604085205560686125a4888254613bd0565b9055604051878152a3606f541690813b156126295760405163469753b960e11b81526001600160a01b03919091166004820152602481019290925286908290604490829084905af1801561261e5790869161260a575b505061260590613ca0565b6124dc565b61261390613798565b610c835784386125fa565b6040513d88823e3d90fd5b8780fd5b60405162461bcd60e51b815260048101839052602160248201527f45524332303a206275726e2066726f6d20746865207a65726f206164647265736044820152607360f81b6064820152608490fd5b6040612697600080516020614e74833981519152958d613bd0565b928681528285526126ab8483832054613bd0565b9287825285522055604051908152a28238838d8261255c565b60405162461bcd60e51b815260048101839052601d60248201527f63616e6e6f74206275726e206d6f7265207468616e2062616c616e63650000006044820152606490fd5b50346104b55761271836613719565b929091845b818110612728578580f35b6127366104e5828486613caf565b612741828787613caf565b359061274f610503336138ad565b60018060a01b031690818852606d906020918083528160408b20541061279f5791818493610576600080516020614e748339815191529460408e61279a9a9981528487522054613bd0565b61271d565b60405162461bcd60e51b815260048101849052603460248201527f416d6f756e742073686f756c64206265206c657373207468616e206f7220657160448201527375616c20746f2066726f7a656e20746f6b656e7360601b6064820152608490fd5b50346104b55760603660031901126104b5576001600160401b0360043581811161098d576128339036906004016136e9565b602492919235828111610c835761284e9036906004016136e9565b9092604435908111611f94576128689036906004016136e9565b919092865b818110612878578780f35b806119dd61288d6104e56128b494868c613caf565b61289b6104e584888c613caf565b6128a684898b613caf565b359161155d610503336138ad565b61286d565b50346104b55760403660031901126104b5576128d3613697565b6024356128e2610503336138ad565b606e5460405163b9209e3360e01b81526001600160a01b038481166004830152916020919082908290602490829060081c87165afa90811561261e578691612a76575b5015612a3657606f546040516372331c7360e11b8152600060048201526001600160a01b0386166024820152604481018590529082908290606490829087165afa90811561261e578691612a19575b50156129db57509083916129888285614852565b606f5416803b1561098d57604051635f8dead360e01b81526001600160a01b0394909416600485015260248401919091528290604490829084905af18015610991576129d2575080f35b610dcb90613798565b6064906040519062461bcd60e51b82526004820152601760248201527610dbdb5c1b1a585b98d9481b9bdd08199bdb1b1bddd959604a1b6044820152fd5b612a309150823d84116103e4576103d681836137dc565b38612974565b6064906040519062461bcd60e51b82526004820152601960248201527824b232b73a34ba3c9034b9903737ba103b32b934b334b2b21760391b6044820152fd5b612a8d9150823d84116103e4576103d681836137dc565b38612925565b50346104b557806003193601126104b557612ab0610503336138ad565b606e5460ff811615612af05760ff1916606e557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa6020604051338152a180f35b60405162461bcd60e51b815260206004820152601460248201527314185d5cd8589b194e881b9bdd081c185d5cd95960621b6044820152606490fd5b50346104b55760203660031901126104b557612b46613697565b612b4e614a6d565b606b8054610100600160a81b0319811660089390931b610100600160a81b03169290921790819055612b7e613a64565b90600080516020614ef483398151915260ff612b98613a95565b926110b6612ba4613b20565b9560405193849360018060a01b039060081c16981683613b93565b50346104b55760203660031901126104b55760209060ff906040906001600160a01b03612bea613697565b16815260a284522054166040519015158152f35b50346104b55760403660031901126104b5576115319061152a612c1f613697565b9133815260676020526040812060018060a01b03841682526020526040602435912054613bad565b50346104b557806003193601126104b55760a4546040516001600160a01b039091168152602090f35b50346104b557806003193601126104b557602060ff606b5416604051908152f35b50346104b557806003193601126104b55760a3546040516001600160a01b039091168152602090f35b50346104b55760203660031901126104b557612cd4613697565b612ce0610503336138ad565b6001600160a01b031680825260a260205260408220805460ff191690557fde8cf212af7ce38b2840785a2768d97ff2dbf3c21b516961cec0061e134c2a1e8280a280f35b50346104b55760206114d6612d3836613763565b91612d4860ff606e541615613c61565b613db3565b50346104b55760203660031901126104b55760206114d6612d6c613697565b6138ad565b50346104b55760403660031901126104b557612d8b613697565b60243590612d9b610503336138ad565b6001600160a01b0316808352606d60205260408320549091908111612df7576020600080516020614e7483398151915291838552606d8252612de1816040872054613bd0565b848652606d83526040862055604051908152a280f35b60405162461bcd60e51b815260206004820152603460248201527f416d6f756e742073686f756c64206265206c657373207468616e206f7220657160448201527375616c20746f2066726f7a656e20746f6b656e7360601b6064820152608490fd5b50346104b557612e6836613719565b909291845b818110612e78578580f35b612e866104e5828487613caf565b90612e92818588613caf565b35801515808203612f0657612ed6612f0194612eb0610503336138ad565b60018060a01b031692838b52606c60205260408b209060ff801983541691151516179055565b33917f7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f4368a80a4613ca0565b612e6d565b8880fd5b50346104b557806003193601126104b5576020606854604051908152f35b50346104b55760203660031901126104b5576020906040906001600160a01b03612f50613697565b168152606d83522054604051908152f35b50346104b557806003193601126104b557606e5460405160089190911c6001600160a01b03168152602090f35b50346104b55760403660031901126104b557612fa8613697565b60243590612fb8610503336138ad565b60018060a01b031690818352602090606682526040842054606d8352612fe2826040872054613bad565b1161301f57907fa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a4591838552606d8252612de1816040872054613bad565b6064826040519062461bcd60e51b825280600483015260248201527f416d6f756e74206578636565647320617661696c61626c652062616c616e63656044820152fd5b50346104b5576101003660031901126104b55760248035906084359060649060a435823560ff8216820361335a578442116133235733875260209460a58652604088205482036132f05760405190868201927faa46dfb875c75e6472084a44629ac9f996539689342134324ad432aa183437038452336040840152600435606084015288608084015260a083015260c082015260c0815260e081018181106001600160401b038211176132dd576040525190206131549161314c91613125614cfd565b906040519161190160f01b83526002830152602282015260e43591604260c4359220614c28565b919091614b0e565b6033546001600160a01b0391908216908216036132a75733865260a58452604086206131808154613ca0565b905560a35416801561326d576040516323b872dd60e01b81523360048201523060248201526044803590820152908490829060649082908a905af190811561261e578691613250575b501561320f5750506131db8233614852565b60405191825242908201527f9e9d071824fd57d062ca63fd8b786d8da48a6807eebbcb2d83f9e8d21398e28c60403392a280f35b601783916040519262461bcd60e51b845260048401528201527f5061796d656e74207472616e73666572206661696c65640000000000000000006044820152fd5b6132679150843d86116103e4576103d681836137dc565b386131c9565b50601583916040519262461bcd60e51b845260048401528201527414185e5b595b9d081d1bdad95b881b9bdd081cd95d605a1b6044820152fd5b50601183916040519262461bcd60e51b8452600484015282015270496e76616c6964207369676e617475726560781b6044820152fd5b634e487b7160e01b895260416004528489fd5b60405162461bcd60e51b815260048101879052600d818601526c496e76616c6964206e6f6e636560981b60448201528590fd5b505060116040519162461bcd60e51b8352602060048401528201527014da59db985d1d5c9948195e1c1a5c9959607a1b6044820152fd5b8680fd5b50346104b55760403660031901126104b55761153161337b613697565b602435903361490b565b50346104b557806003193601126104b55760405190806069546133a78161396c565b808552916001918083169081156118e857506001146133d05761189b85611887818703826137dc565b925060698352600080516020614e948339815191525b8284106134015750505081016020016118878261189b611877565b805460208587018101919091529093019281016133e6565b50346104b55760603660031901126104b5576001600160401b039060043560243583811161098d5761344f90369060040161362a565b6044359461345f610503336138ad565b6040519560608701878110838211176136165760405280875260209182880190428252600261348f3687896137fd565b9260408b01938452888a5260a1865260408a209a518b55519960019a8b820155019151988951918211610afc576134c6835461396c565b601f81116135d0575b508499601f83116001146135505782918a9b83927fa0bf3f4ec63f61112bb124136e4a1f743d2b9d29b22b65a6109bf9f49ef982629b9c94613545575b50501b916000199060031b1c19161790555b613535604051948594606086526060860191613bdd565b918301524260408301520390a280f35b01519250388061350c565b601f9291921982169a848b52868b20918b5b8d81106135bb5750837fa0bf3f4ec63f61112bb124136e4a1f743d2b9d29b22b65a6109bf9f49ef982629b9c9d106135a2575b505050811b01905561351e565b015160001960f88460031b161c19169055388080613595565b81830151845592850192918801918801613562565b838a52858a20601f840160051c81019187851061360c575b601f0160051c019082905b8281106136015750506134cf565b8b81550182906135f3565b90915081906135e8565b634e487b7160e01b87526041600452602487fd5b9181601f8401121561045a578235916001600160401b03831161045a576020838186019501011161045a57565b919082519283825260005b848110613683575050826000602080949584010152601f8019910116010190565b602081830181015184830182015201613662565b600435906001600160a01b038216820361045a57565b602435906001600160a01b038216820361045a57565b60a435906001600160a01b038216820361045a57565b6084359060ff8216820361045a57565b9181601f8401121561045a578235916001600160401b03831161045a576020808501948460051b01011161045a57565b604060031982011261045a576001600160401b039160043583811161045a5782613745916004016136e9565b9390939260243591821161045a5761375f916004016136e9565b9091565b606090600319011261045a576001600160a01b0390600435828116810361045a5791602435908116810361045a579060443590565b6001600160401b0381116137ab57604052565b634e487b7160e01b600052604160045260246000fd5b606081019081106001600160401b038211176137ab57604052565b90601f801991011681019081106001600160401b038211176137ab57604052565b9291926001600160401b0382116137ab5760405191613826601f8201601f1916602001846137dc565b82948184528183011161045a578281602093846000960137010152565b9080601f8301121561045a5781602061385e933591016137fd565b90565b1561386857565b60405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d207a65726f2061646472657373006044820152606490fd5b6001600160a01b031680156138d057600052606560205260ff6040600020541690565b60405162461bcd60e51b815260206004820152602260248201527f526f6c65733a206163636f756e7420697320746865207a65726f206164647265604482015261737360f01b6064820152608490fd5b1561392757565b60405162461bcd60e51b815260206004820152601f60248201527f696e76616c696420617267756d656e74202d20656d70747920737472696e67006044820152606490fd5b90600182811c9216801561399c575b602083101461398657565b634e487b7160e01b600052602260045260246000fd5b91607f169161397b565b601f81116139b2575050565b60009060698252600080516020614e94833981519152906020601f850160051c830194106139fb575b601f0160051c01915b8281106139f057505050565b8181556001016139e4565b90925082906139db565b601f8111613a11575050565b600090606a8252600080516020614ed4833981519152906020601f850160051c83019410613a5a575b601f0160051c01915b828110613a4f57505050565b818155600101613a43565b9092508290613a3a565b60405190604082018281106001600160401b038211176137ab576040526005825264342e312e3360d81b6020830152565b604051806000606954613aa78161396c565b90600190818116908115613b095750600114613ac6575b505003902090565b60696000908152919250600080516020614e948339815191525b838310613af35750505081013880613abe565b8054868401528594506020909201918101613ae0565b60ff19168552505080151502820190503880613abe565b604051806000606a54613b328161396c565b90600190818116908115613b095750600114613b5057505003902090565b606a6000908152919250600080516020614ed48339815191525b838310613b7d5750505081013880613abe565b8054868401528594506020909201918101613b6a565b60409060ff61385e94931681528160208201520190613657565b91908201809211613bba57565b634e487b7160e01b600052601160045260246000fd5b91908203918211613bba57565b908060209392818452848401376000828201840152601f01601f1916010190565b15613c0557565b60405162461bcd60e51b815260206004820152602e60248201527f4167656e74526f6c653a2063616c6c657220646f6573206e6f7420686176652060448201526d746865204167656e7420726f6c6560901b6064820152608490fd5b15613c6857565b60405162461bcd60e51b815260206004820152601060248201526f14185d5cd8589b194e881c185d5cd95960821b6044820152606490fd5b6000198114613bba5760010190565b9190811015613cbf5760051b0190565b634e487b7160e01b600052603260045260246000fd5b356001600160a01b038116810361045a5790565b15613cf057565b60405162461bcd60e51b815260206004820152601060248201526f3bb0b63632ba1034b990333937bd32b760811b6044820152606490fd5b15613d2f57565b60405162461bcd60e51b8152602060048201526014602482015273496e73756666696369656e742042616c616e636560601b6044820152606490fd5b9081602091031261045a5751801515810361045a5790565b6060906020815260156020820152745472616e73666572206e6f7420706f737369626c6560581b60408201520190565b9192909260009260018060a01b0394858116958686526020606c815260409760ff89892054161580613fab575b613de990613ce9565b8285169081895260668352613e14613e0c8b8b2054606d86528c8c205490613bd0565b881115613d28565b8284606e5460081c169160248c518094819363b9209e3360e01b835260048301525afa908115613f84578991613f8e575b5080613f17575b613e6c57885162461bcd60e51b815280613e6860048201613d83565b0390fd5b8798969752606781528588209033895252613e94613e8d85878a2054613bd0565b338561490b565b613e9f8483856146d1565b606f541691823b1561335a5784516322ebca6d60e21b81526001600160a01b0391821660048201529116602482015260448101929092529293909281908490818381606481015b03925af1918215613f0d575050613efe575b50600190565b613f0790613798565b38613ef8565b51903d90823e3d90fd5b50606f5489516372331c7360e11b81526001600160a01b03878116600483015286166024820152604481018890529083908290606490829088165afa908115613f84578991613f67575b50613e4c565b613f7e9150833d85116103e4576103d681836137dc565b38613f61565b8a513d8b823e3d90fd5b613fa59150833d85116103e4576103d681836137dc565b38613e45565b5084831688528888205460ff1615613de0565b6001600160a01b03808216600081815260666020908152604080832054919790969491839190156143945782169587519589870196848216978881528b82528a8201908282106001600160401b0383111761438057818c528251902063d202158d60e01b82526044830152600160648301528b816044818d5afa918215614376578c8c918794614346575b5050505061408d57885162461bcd60e51b8152600481018b905260156024820152745265636f76657279206e6f7420706f737369626c6560581b6044820152606490fd5b85839a9495979996989a52606684528583205491606d8552868420549386606e5460081c16885190637e42683b60e01b82528b60048301528782602481845afa91821561433c578392614302575b50803b1561098d578d60648e85809461ffff8f51978896879563022a501f60e51b8752600487015260248601521660448401525af180156142f8576142dd575b50509061412f929161155d610503336138ad565b508061421f575b50848452606c8152600160ff84862054161515146141d0575b50606e5460081c16803b1561098d5790828092602483518095819363a8d29d1d60e01b83528960048401525af19081156141c757506141b3575b50807ff0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed091a4600190565b6141bd8291613798565b6104b55738614189565b513d84823e3d90fd5b606c906141df610503336138ad565b86855252818320600160ff19825416179055336001867f7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f4368680a43861414f565b61422b610503336138ad565b8685526066825283852054606d83526142478286882054613bad565b1161429b577fa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45828892838852606d825261428481888a2054613bad565b848952606d8352878920558651908152a238614136565b60648285519062461bcd60e51b825280600483015260248201527f416d6f756e74206578636565647320617661696c61626c652062616c616e63656044820152fd5b61412f94939299506142ee90613798565b979091923861411b565b89513d84823e3d90fd5b9091508781813d8311614335575b61431a81836137dc565b8101031261098d575161ffff8116810361098d5790386140db565b503d614310565b8a513d85823e3d90fd5b6143659450813d1061436e575b61435d82856137dc565b010190613d6b565b388a8c82614049565b3d9150614353565b8b513d87823e3d90fd5b634e487b7160e01b86526041600452602486fd5b875162461bcd60e51b8152600481018a905260146024820152733737903a37b5b2b739903a37903932b1b7bb32b960611b6044820152606490fd5b91600060018060a01b039384811694858352602095606c875260409660ff88862054161580614565575b61440290613ce9565b33855260668152614421613e0c89872054606d84528a88205490613bd0565b8083606e5460081c169260248a518095819363b9209e3360e01b835260048301525afa91821561453c578592614546575b50816144ce575b5061447657855162461bcd60e51b815280613e6860048201613d83565b614485858397959697336146d1565b606f541690813b1561098d5783516322ebca6d60e21b81523360048201526001600160a01b03909116602482015260448101959095529293928190849081838160648101613ee6565b606f5488516372331c7360e11b81523360048201526001600160a01b03861660248201526044810189905291925082908290606490829087165afa91821561453c57859261451f575b505038614459565b6145359250803d106103e4576103d681836137dc565b3880614517565b88513d87823e3d90fd5b8161455e9293503d84116103e4576103d681836137dc565b9038614452565b503385528785205460ff16156143f9565b9192909260009260018060a01b03948582169586865260206066815260409785898920541061469457808852606682526145bb89892054606d84528a8a205490613bd0565b8281881161464e575b90506024915083606e5460081c168a519283809263b9209e3360e01b825287891660048301525afa918215614644578892614627575b505061461857865162461bcd60e51b815280613e6860048201613d83565b613e9f848385999798996146d1565b61463d9250803d106103e4576103d681836137dc565b38806145fa565b89513d8a823e3d90fd5b614667600080516020614e748339815191529289613bd0565b838b52606d825261467b818d8d2054613bd0565b848c52606d83528c8c20558b51908152a23880826145c4565b885162461bcd60e51b815260048101839052601660248201527573656e6465722062616c616e636520746f6f206c6f7760501b6044820152606490fd5b6001600160a01b039081169182156147ff57169182156147ae5760009082825260209160a2835260409060ff82822054161561477157908186600080516020614eb48339815191529594935260a2845261473060ff8383205416614e27565b858152606684526147448383832054613bd0565b8682526066855282822055868152816147608482842054613bad565b9188815260668652205551908152a3565b815162461bcd60e51b815260048101859052601660248201527514d95b99195c881b9bdd081dda1a5d195b1a5cdd195960521b6044820152606490fd5b60405162461bcd60e51b815260206004820152602360248201527f45524332303a207472616e7366657220746f20746865207a65726f206164647260448201526265737360e81b6064820152608490fd5b60405162461bcd60e51b815260206004820152602560248201527f45524332303a207472616e736665722066726f6d20746865207a65726f206164604482015264647265737360d81b6064820152608490fd5b6001600160a01b03169081156148c657600080516020614eb4833981519152602060009284845260a2825261488d60ff604086205416614e27565b61489981606854613bad565b606855848452606682526148b1816040862054613bad565b858552606683526040852055604051908152a3565b60405162461bcd60e51b815260206004820152601f60248201527f45524332303a206d696e7420746f20746865207a65726f2061646472657373006044820152606490fd5b6001600160a01b039081169182156149bc571691821561496c5760207f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925918360005260678252604060002085600052825280604060002055604051908152a3565b60405162461bcd60e51b815260206004820152602260248201527f45524332303a20617070726f766520746f20746865207a65726f206164647265604482015261737360f01b6064820152608490fd5b60405162461bcd60e51b8152602060048201526024808201527f45524332303a20617070726f76652066726f6d20746865207a65726f206164646044820152637265737360e01b6064820152608490fd5b15614a1457565b60405162461bcd60e51b815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201526a6e697469616c697a696e6760a81b6064820152608490fd5b6033546001600160a01b03163303614a8157565b606460405162461bcd60e51b815260206004820152602060248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e65726044820152fd5b603380546001600160a01b039283166001600160a01b0319821681179092559091167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0600080a3565b6005811015614c125780614b1f5750565b60018103614b6c5760405162461bcd60e51b815260206004820152601860248201527f45434453413a20696e76616c6964207369676e617475726500000000000000006044820152606490fd5b60028103614bb95760405162461bcd60e51b815260206004820152601f60248201527f45434453413a20696e76616c6964207369676e6174757265206c656e677468006044820152606490fd5b600314614bc257565b60405162461bcd60e51b815260206004820152602260248201527f45434453413a20696e76616c6964207369676e6174757265202773272076616c604482015261756560f01b6064820152608490fd5b634e487b7160e01b600052602160045260246000fd5b9291907f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a08311614ca55791608094939160ff602094604051948552168484015260408301526060820152600093849182805260015afa15614c985781516001600160a01b03811615613ef8579190565b50604051903d90823e3d90fd5b50505050600090600390565b15614cb857565b60405162461bcd60e51b815260206004820152601d60248201527f416d6f756e74206d7573742062652067726561746572207468616e20300000006044820152606490fd5b307f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03161480614dfe575b15614d58577f000000000000000000000000000000000000000000000000000000000000000090565b60405160208101907f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f82527f000000000000000000000000000000000000000000000000000000000000000060408201527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a082015260a0815260c081018181106001600160401b038211176137ab5760405251902090565b507f00000000000000000000000000000000000000000000000000000000000000004614614d2f565b15614e2e57565b60405162461bcd60e51b815260206004820152601860248201527f5265636569766572206e6f742077686974656c697374656400000000000000006044820152606490fdfe9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d67fb4302e8e91f9110a6554c2c0a24601252c2a42c2220ca988efcfe399914308ddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef116fea137db6e131133e7f2bab296045d8f41cc5607279db17b218cab0929a516a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1a264697066735822122044ddebe057ae3ea2d91ddef9fe5fcdbe7853aee05ad564b65fe158e19560459664736f6c63430008110033",
}

// RealEstateTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use RealEstateTokenMetaData.ABI instead.
var RealEstateTokenABI = RealEstateTokenMetaData.ABI

// RealEstateTokenBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RealEstateTokenMetaData.Bin instead.
var RealEstateTokenBin = RealEstateTokenMetaData.Bin

// DeployRealEstateToken deploys a new Ethereum contract, binding an instance of RealEstateToken to it.
func DeployRealEstateToken(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *RealEstateToken, error) {
	parsed, err := RealEstateTokenMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RealEstateTokenBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &RealEstateToken{RealEstateTokenCaller: RealEstateTokenCaller{contract: contract}, RealEstateTokenTransactor: RealEstateTokenTransactor{contract: contract}, RealEstateTokenFilterer: RealEstateTokenFilterer{contract: contract}}, nil
}

// RealEstateToken is an auto generated Go binding around an Ethereum contract.
type RealEstateToken struct {
	RealEstateTokenCaller     // Read-only binding to the contract
	RealEstateTokenTransactor // Write-only binding to the contract
	RealEstateTokenFilterer   // Log filterer for contract events
}

// RealEstateTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type RealEstateTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RealEstateTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RealEstateTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RealEstateTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RealEstateTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RealEstateTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RealEstateTokenSession struct {
	Contract     *RealEstateToken  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RealEstateTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RealEstateTokenCallerSession struct {
	Contract *RealEstateTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// RealEstateTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RealEstateTokenTransactorSession struct {
	Contract     *RealEstateTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// RealEstateTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type RealEstateTokenRaw struct {
	Contract *RealEstateToken // Generic contract binding to access the raw methods on
}

// RealEstateTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RealEstateTokenCallerRaw struct {
	Contract *RealEstateTokenCaller // Generic read-only contract binding to access the raw methods on
}

// RealEstateTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RealEstateTokenTransactorRaw struct {
	Contract *RealEstateTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRealEstateToken creates a new instance of RealEstateToken, bound to a specific deployed contract.
func NewRealEstateToken(address common.Address, backend bind.ContractBackend) (*RealEstateToken, error) {
	contract, err := bindRealEstateToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RealEstateToken{RealEstateTokenCaller: RealEstateTokenCaller{contract: contract}, RealEstateTokenTransactor: RealEstateTokenTransactor{contract: contract}, RealEstateTokenFilterer: RealEstateTokenFilterer{contract: contract}}, nil
}

// NewRealEstateTokenCaller creates a new read-only instance of RealEstateToken, bound to a specific deployed contract.
func NewRealEstateTokenCaller(address common.Address, caller bind.ContractCaller) (*RealEstateTokenCaller, error) {
	contract, err := bindRealEstateToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenCaller{contract: contract}, nil
}

// NewRealEstateTokenTransactor creates a new write-only instance of RealEstateToken, bound to a specific deployed contract.
func NewRealEstateTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*RealEstateTokenTransactor, error) {
	contract, err := bindRealEstateToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenTransactor{contract: contract}, nil
}

// NewRealEstateTokenFilterer creates a new log filterer instance of RealEstateToken, bound to a specific deployed contract.
func NewRealEstateTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*RealEstateTokenFilterer, error) {
	contract, err := bindRealEstateToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenFilterer{contract: contract}, nil
}

// bindRealEstateToken binds a generic wrapper to an already deployed contract.
func bindRealEstateToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RealEstateTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RealEstateToken *RealEstateTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RealEstateToken.Contract.RealEstateTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RealEstateToken *RealEstateTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RealEstateTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RealEstateToken *RealEstateTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RealEstateTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RealEstateToken *RealEstateTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RealEstateToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RealEstateToken *RealEstateTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RealEstateToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RealEstateToken *RealEstateTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RealEstateToken.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCaller) Allowance(opts *bind.CallOpts, _owner common.Address, _spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "allowance", _owner, _spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_RealEstateToken *RealEstateTokenSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.Allowance(&_RealEstateToken.CallOpts, _owner, _spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCallerSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.Allowance(&_RealEstateToken.CallOpts, _owner, _spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _userAddress) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCaller) BalanceOf(opts *bind.CallOpts, _userAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "balanceOf", _userAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _userAddress) view returns(uint256)
func (_RealEstateToken *RealEstateTokenSession) BalanceOf(_userAddress common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.BalanceOf(&_RealEstateToken.CallOpts, _userAddress)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _userAddress) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCallerSession) BalanceOf(_userAddress common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.BalanceOf(&_RealEstateToken.CallOpts, _userAddress)
}

// Compliance is a free data retrieval call binding the contract method 0x6290865d.
//
// Solidity: function compliance() view returns(address)
func (_RealEstateToken *RealEstateTokenCaller) Compliance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "compliance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Compliance is a free data retrieval call binding the contract method 0x6290865d.
//
// Solidity: function compliance() view returns(address)
func (_RealEstateToken *RealEstateTokenSession) Compliance() (common.Address, error) {
	return _RealEstateToken.Contract.Compliance(&_RealEstateToken.CallOpts)
}

// Compliance is a free data retrieval call binding the contract method 0x6290865d.
//
// Solidity: function compliance() view returns(address)
func (_RealEstateToken *RealEstateTokenCallerSession) Compliance() (common.Address, error) {
	return _RealEstateToken.Contract.Compliance(&_RealEstateToken.CallOpts)
}

// Custodian is a free data retrieval call binding the contract method 0x375b74c3.
//
// Solidity: function custodian() view returns(address)
func (_RealEstateToken *RealEstateTokenCaller) Custodian(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "custodian")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Custodian is a free data retrieval call binding the contract method 0x375b74c3.
//
// Solidity: function custodian() view returns(address)
func (_RealEstateToken *RealEstateTokenSession) Custodian() (common.Address, error) {
	return _RealEstateToken.Contract.Custodian(&_RealEstateToken.CallOpts)
}

// Custodian is a free data retrieval call binding the contract method 0x375b74c3.
//
// Solidity: function custodian() view returns(address)
func (_RealEstateToken *RealEstateTokenCallerSession) Custodian() (common.Address, error) {
	return _RealEstateToken.Contract.Custodian(&_RealEstateToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_RealEstateToken *RealEstateTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_RealEstateToken *RealEstateTokenSession) Decimals() (uint8, error) {
	return _RealEstateToken.Contract.Decimals(&_RealEstateToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_RealEstateToken *RealEstateTokenCallerSession) Decimals() (uint8, error) {
	return _RealEstateToken.Contract.Decimals(&_RealEstateToken.CallOpts)
}

// GetFrozenTokens is a free data retrieval call binding the contract method 0x158b1a57.
//
// Solidity: function getFrozenTokens(address _userAddress) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCaller) GetFrozenTokens(opts *bind.CallOpts, _userAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "getFrozenTokens", _userAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFrozenTokens is a free data retrieval call binding the contract method 0x158b1a57.
//
// Solidity: function getFrozenTokens(address _userAddress) view returns(uint256)
func (_RealEstateToken *RealEstateTokenSession) GetFrozenTokens(_userAddress common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.GetFrozenTokens(&_RealEstateToken.CallOpts, _userAddress)
}

// GetFrozenTokens is a free data retrieval call binding the contract method 0x158b1a57.
//
// Solidity: function getFrozenTokens(address _userAddress) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCallerSession) GetFrozenTokens(_userAddress common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.GetFrozenTokens(&_RealEstateToken.CallOpts, _userAddress)
}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_RealEstateToken *RealEstateTokenCaller) IdentityRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "identityRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_RealEstateToken *RealEstateTokenSession) IdentityRegistry() (common.Address, error) {
	return _RealEstateToken.Contract.IdentityRegistry(&_RealEstateToken.CallOpts)
}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_RealEstateToken *RealEstateTokenCallerSession) IdentityRegistry() (common.Address, error) {
	return _RealEstateToken.Contract.IdentityRegistry(&_RealEstateToken.CallOpts)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_RealEstateToken *RealEstateTokenCaller) IsAgent(opts *bind.CallOpts, _agent common.Address) (bool, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "isAgent", _agent)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_RealEstateToken *RealEstateTokenSession) IsAgent(_agent common.Address) (bool, error) {
	return _RealEstateToken.Contract.IsAgent(&_RealEstateToken.CallOpts, _agent)
}

// IsAgent is a free data retrieval call binding the contract method 0x1ffbb064.
//
// Solidity: function isAgent(address _agent) view returns(bool)
func (_RealEstateToken *RealEstateTokenCallerSession) IsAgent(_agent common.Address) (bool, error) {
	return _RealEstateToken.Contract.IsAgent(&_RealEstateToken.CallOpts, _agent)
}

// IsFrozen is a free data retrieval call binding the contract method 0xe5839836.
//
// Solidity: function isFrozen(address _userAddress) view returns(bool)
func (_RealEstateToken *RealEstateTokenCaller) IsFrozen(opts *bind.CallOpts, _userAddress common.Address) (bool, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "isFrozen", _userAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFrozen is a free data retrieval call binding the contract method 0xe5839836.
//
// Solidity: function isFrozen(address _userAddress) view returns(bool)
func (_RealEstateToken *RealEstateTokenSession) IsFrozen(_userAddress common.Address) (bool, error) {
	return _RealEstateToken.Contract.IsFrozen(&_RealEstateToken.CallOpts, _userAddress)
}

// IsFrozen is a free data retrieval call binding the contract method 0xe5839836.
//
// Solidity: function isFrozen(address _userAddress) view returns(bool)
func (_RealEstateToken *RealEstateTokenCallerSession) IsFrozen(_userAddress common.Address) (bool, error) {
	return _RealEstateToken.Contract.IsFrozen(&_RealEstateToken.CallOpts, _userAddress)
}

// IsWhitelisted is a free data retrieval call binding the contract method 0x3af32abf.
//
// Solidity: function isWhitelisted(address ) view returns(bool)
func (_RealEstateToken *RealEstateTokenCaller) IsWhitelisted(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "isWhitelisted", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWhitelisted is a free data retrieval call binding the contract method 0x3af32abf.
//
// Solidity: function isWhitelisted(address ) view returns(bool)
func (_RealEstateToken *RealEstateTokenSession) IsWhitelisted(arg0 common.Address) (bool, error) {
	return _RealEstateToken.Contract.IsWhitelisted(&_RealEstateToken.CallOpts, arg0)
}

// IsWhitelisted is a free data retrieval call binding the contract method 0x3af32abf.
//
// Solidity: function isWhitelisted(address ) view returns(bool)
func (_RealEstateToken *RealEstateTokenCallerSession) IsWhitelisted(arg0 common.Address) (bool, error) {
	return _RealEstateToken.Contract.IsWhitelisted(&_RealEstateToken.CallOpts, arg0)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_RealEstateToken *RealEstateTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_RealEstateToken *RealEstateTokenSession) Name() (string, error) {
	return _RealEstateToken.Contract.Name(&_RealEstateToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_RealEstateToken *RealEstateTokenCallerSession) Name() (string, error) {
	return _RealEstateToken.Contract.Name(&_RealEstateToken.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_RealEstateToken *RealEstateTokenSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.Nonces(&_RealEstateToken.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_RealEstateToken *RealEstateTokenCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _RealEstateToken.Contract.Nonces(&_RealEstateToken.CallOpts, arg0)
}

// OnchainID is a free data retrieval call binding the contract method 0xaba63705.
//
// Solidity: function onchainID() view returns(address)
func (_RealEstateToken *RealEstateTokenCaller) OnchainID(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "onchainID")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OnchainID is a free data retrieval call binding the contract method 0xaba63705.
//
// Solidity: function onchainID() view returns(address)
func (_RealEstateToken *RealEstateTokenSession) OnchainID() (common.Address, error) {
	return _RealEstateToken.Contract.OnchainID(&_RealEstateToken.CallOpts)
}

// OnchainID is a free data retrieval call binding the contract method 0xaba63705.
//
// Solidity: function onchainID() view returns(address)
func (_RealEstateToken *RealEstateTokenCallerSession) OnchainID() (common.Address, error) {
	return _RealEstateToken.Contract.OnchainID(&_RealEstateToken.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RealEstateToken *RealEstateTokenCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RealEstateToken *RealEstateTokenSession) Owner() (common.Address, error) {
	return _RealEstateToken.Contract.Owner(&_RealEstateToken.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RealEstateToken *RealEstateTokenCallerSession) Owner() (common.Address, error) {
	return _RealEstateToken.Contract.Owner(&_RealEstateToken.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RealEstateToken *RealEstateTokenCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RealEstateToken *RealEstateTokenSession) Paused() (bool, error) {
	return _RealEstateToken.Contract.Paused(&_RealEstateToken.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RealEstateToken *RealEstateTokenCallerSession) Paused() (bool, error) {
	return _RealEstateToken.Contract.Paused(&_RealEstateToken.CallOpts)
}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RealEstateToken *RealEstateTokenCaller) PaymentToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "paymentToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RealEstateToken *RealEstateTokenSession) PaymentToken() (common.Address, error) {
	return _RealEstateToken.Contract.PaymentToken(&_RealEstateToken.CallOpts)
}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RealEstateToken *RealEstateTokenCallerSession) PaymentToken() (common.Address, error) {
	return _RealEstateToken.Contract.PaymentToken(&_RealEstateToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_RealEstateToken *RealEstateTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_RealEstateToken *RealEstateTokenSession) Symbol() (string, error) {
	return _RealEstateToken.Contract.Symbol(&_RealEstateToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_RealEstateToken *RealEstateTokenCallerSession) Symbol() (string, error) {
	return _RealEstateToken.Contract.Symbol(&_RealEstateToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_RealEstateToken *RealEstateTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_RealEstateToken *RealEstateTokenSession) TotalSupply() (*big.Int, error) {
	return _RealEstateToken.Contract.TotalSupply(&_RealEstateToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_RealEstateToken *RealEstateTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _RealEstateToken.Contract.TotalSupply(&_RealEstateToken.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_RealEstateToken *RealEstateTokenCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _RealEstateToken.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_RealEstateToken *RealEstateTokenSession) Version() (string, error) {
	return _RealEstateToken.Contract.Version(&_RealEstateToken.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_RealEstateToken *RealEstateTokenCallerSession) Version() (string, error) {
	return _RealEstateToken.Contract.Version(&_RealEstateToken.CallOpts)
}

// AddAddressToWhitelist is a paid mutator transaction binding the contract method 0x7b9417c8.
//
// Solidity: function addAddressToWhitelist(address _user) returns()
func (_RealEstateToken *RealEstateTokenTransactor) AddAddressToWhitelist(opts *bind.TransactOpts, _user common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "addAddressToWhitelist", _user)
}

// AddAddressToWhitelist is a paid mutator transaction binding the contract method 0x7b9417c8.
//
// Solidity: function addAddressToWhitelist(address _user) returns()
func (_RealEstateToken *RealEstateTokenSession) AddAddressToWhitelist(_user common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.AddAddressToWhitelist(&_RealEstateToken.TransactOpts, _user)
}

// AddAddressToWhitelist is a paid mutator transaction binding the contract method 0x7b9417c8.
//
// Solidity: function addAddressToWhitelist(address _user) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) AddAddressToWhitelist(_user common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.AddAddressToWhitelist(&_RealEstateToken.TransactOpts, _user)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_RealEstateToken *RealEstateTokenTransactor) AddAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "addAgent", _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_RealEstateToken *RealEstateTokenSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.AddAgent(&_RealEstateToken.TransactOpts, _agent)
}

// AddAgent is a paid mutator transaction binding the contract method 0x84e79842.
//
// Solidity: function addAgent(address _agent) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) AddAgent(_agent common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.AddAgent(&_RealEstateToken.TransactOpts, _agent)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) Approve(opts *bind.TransactOpts, _spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "approve", _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Approve(&_RealEstateToken.TransactOpts, _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Approve(&_RealEstateToken.TransactOpts, _spender, _amount)
}

// BatchBurn is a paid mutator transaction binding the contract method 0x4a6cc677.
//
// Solidity: function batchBurn(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchBurn(opts *bind.TransactOpts, _userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchBurn", _userAddresses, _amounts)
}

// BatchBurn is a paid mutator transaction binding the contract method 0x4a6cc677.
//
// Solidity: function batchBurn(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchBurn(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchBurn(&_RealEstateToken.TransactOpts, _userAddresses, _amounts)
}

// BatchBurn is a paid mutator transaction binding the contract method 0x4a6cc677.
//
// Solidity: function batchBurn(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchBurn(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchBurn(&_RealEstateToken.TransactOpts, _userAddresses, _amounts)
}

// BatchForcedTransfer is a paid mutator transaction binding the contract method 0x42a47abc.
//
// Solidity: function batchForcedTransfer(address[] _fromList, address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchForcedTransfer(opts *bind.TransactOpts, _fromList []common.Address, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchForcedTransfer", _fromList, _toList, _amounts)
}

// BatchForcedTransfer is a paid mutator transaction binding the contract method 0x42a47abc.
//
// Solidity: function batchForcedTransfer(address[] _fromList, address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchForcedTransfer(_fromList []common.Address, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchForcedTransfer(&_RealEstateToken.TransactOpts, _fromList, _toList, _amounts)
}

// BatchForcedTransfer is a paid mutator transaction binding the contract method 0x42a47abc.
//
// Solidity: function batchForcedTransfer(address[] _fromList, address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchForcedTransfer(_fromList []common.Address, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchForcedTransfer(&_RealEstateToken.TransactOpts, _fromList, _toList, _amounts)
}

// BatchFreezePartialTokens is a paid mutator transaction binding the contract method 0xfc7e5fa8.
//
// Solidity: function batchFreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchFreezePartialTokens(opts *bind.TransactOpts, _userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchFreezePartialTokens", _userAddresses, _amounts)
}

// BatchFreezePartialTokens is a paid mutator transaction binding the contract method 0xfc7e5fa8.
//
// Solidity: function batchFreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchFreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchFreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddresses, _amounts)
}

// BatchFreezePartialTokens is a paid mutator transaction binding the contract method 0xfc7e5fa8.
//
// Solidity: function batchFreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchFreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchFreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddresses, _amounts)
}

// BatchMint is a paid mutator transaction binding the contract method 0x68573107.
//
// Solidity: function batchMint(address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchMint(opts *bind.TransactOpts, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchMint", _toList, _amounts)
}

// BatchMint is a paid mutator transaction binding the contract method 0x68573107.
//
// Solidity: function batchMint(address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchMint(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchMint(&_RealEstateToken.TransactOpts, _toList, _amounts)
}

// BatchMint is a paid mutator transaction binding the contract method 0x68573107.
//
// Solidity: function batchMint(address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchMint(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchMint(&_RealEstateToken.TransactOpts, _toList, _amounts)
}

// BatchSetAddressFrozen is a paid mutator transaction binding the contract method 0x1a7af379.
//
// Solidity: function batchSetAddressFrozen(address[] _userAddresses, bool[] _freeze) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchSetAddressFrozen(opts *bind.TransactOpts, _userAddresses []common.Address, _freeze []bool) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchSetAddressFrozen", _userAddresses, _freeze)
}

// BatchSetAddressFrozen is a paid mutator transaction binding the contract method 0x1a7af379.
//
// Solidity: function batchSetAddressFrozen(address[] _userAddresses, bool[] _freeze) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchSetAddressFrozen(_userAddresses []common.Address, _freeze []bool) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchSetAddressFrozen(&_RealEstateToken.TransactOpts, _userAddresses, _freeze)
}

// BatchSetAddressFrozen is a paid mutator transaction binding the contract method 0x1a7af379.
//
// Solidity: function batchSetAddressFrozen(address[] _userAddresses, bool[] _freeze) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchSetAddressFrozen(_userAddresses []common.Address, _freeze []bool) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchSetAddressFrozen(&_RealEstateToken.TransactOpts, _userAddresses, _freeze)
}

// BatchTransfer is a paid mutator transaction binding the contract method 0x88d695b2.
//
// Solidity: function batchTransfer(address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchTransfer(opts *bind.TransactOpts, _toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchTransfer", _toList, _amounts)
}

// BatchTransfer is a paid mutator transaction binding the contract method 0x88d695b2.
//
// Solidity: function batchTransfer(address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchTransfer(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchTransfer(&_RealEstateToken.TransactOpts, _toList, _amounts)
}

// BatchTransfer is a paid mutator transaction binding the contract method 0x88d695b2.
//
// Solidity: function batchTransfer(address[] _toList, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchTransfer(_toList []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchTransfer(&_RealEstateToken.TransactOpts, _toList, _amounts)
}

// BatchUnfreezePartialTokens is a paid mutator transaction binding the contract method 0x4710362d.
//
// Solidity: function batchUnfreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactor) BatchUnfreezePartialTokens(opts *bind.TransactOpts, _userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "batchUnfreezePartialTokens", _userAddresses, _amounts)
}

// BatchUnfreezePartialTokens is a paid mutator transaction binding the contract method 0x4710362d.
//
// Solidity: function batchUnfreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenSession) BatchUnfreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchUnfreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddresses, _amounts)
}

// BatchUnfreezePartialTokens is a paid mutator transaction binding the contract method 0x4710362d.
//
// Solidity: function batchUnfreezePartialTokens(address[] _userAddresses, uint256[] _amounts) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) BatchUnfreezePartialTokens(_userAddresses []common.Address, _amounts []*big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.BatchUnfreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddresses, _amounts)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactor) Burn(opts *bind.TransactOpts, _userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "burn", _userAddress, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenSession) Burn(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Burn(&_RealEstateToken.TransactOpts, _userAddress, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Burn(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Burn(&_RealEstateToken.TransactOpts, _userAddress, _amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) DecreaseAllowance(opts *bind.TransactOpts, _spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "decreaseAllowance", _spender, _subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) DecreaseAllowance(_spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.DecreaseAllowance(&_RealEstateToken.TransactOpts, _spender, _subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) DecreaseAllowance(_spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.DecreaseAllowance(&_RealEstateToken.TransactOpts, _spender, _subtractedValue)
}

// FinalizeSale is a paid mutator transaction binding the contract method 0xaa929380.
//
// Solidity: function finalizeSale(uint256 amount) returns()
func (_RealEstateToken *RealEstateTokenTransactor) FinalizeSale(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "finalizeSale", amount)
}

// FinalizeSale is a paid mutator transaction binding the contract method 0xaa929380.
//
// Solidity: function finalizeSale(uint256 amount) returns()
func (_RealEstateToken *RealEstateTokenSession) FinalizeSale(amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.FinalizeSale(&_RealEstateToken.TransactOpts, amount)
}

// FinalizeSale is a paid mutator transaction binding the contract method 0xaa929380.
//
// Solidity: function finalizeSale(uint256 amount) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) FinalizeSale(amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.FinalizeSale(&_RealEstateToken.TransactOpts, amount)
}

// ForcedTransfer is a paid mutator transaction binding the contract method 0x9fc1d0e7.
//
// Solidity: function forcedTransfer(address _from, address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) ForcedTransfer(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "forcedTransfer", _from, _to, _amount)
}

// ForcedTransfer is a paid mutator transaction binding the contract method 0x9fc1d0e7.
//
// Solidity: function forcedTransfer(address _from, address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) ForcedTransfer(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.ForcedTransfer(&_RealEstateToken.TransactOpts, _from, _to, _amount)
}

// ForcedTransfer is a paid mutator transaction binding the contract method 0x9fc1d0e7.
//
// Solidity: function forcedTransfer(address _from, address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) ForcedTransfer(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.ForcedTransfer(&_RealEstateToken.TransactOpts, _from, _to, _amount)
}

// FreezePartialTokens is a paid mutator transaction binding the contract method 0x125c4a33.
//
// Solidity: function freezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactor) FreezePartialTokens(opts *bind.TransactOpts, _userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "freezePartialTokens", _userAddress, _amount)
}

// FreezePartialTokens is a paid mutator transaction binding the contract method 0x125c4a33.
//
// Solidity: function freezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenSession) FreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.FreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddress, _amount)
}

// FreezePartialTokens is a paid mutator transaction binding the contract method 0x125c4a33.
//
// Solidity: function freezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) FreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.FreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddress, _amount)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) IncreaseAllowance(opts *bind.TransactOpts, _spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "increaseAllowance", _spender, _addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) IncreaseAllowance(_spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.IncreaseAllowance(&_RealEstateToken.TransactOpts, _spender, _addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) IncreaseAllowance(_spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.IncreaseAllowance(&_RealEstateToken.TransactOpts, _spender, _addedValue)
}

// Init is a paid mutator transaction binding the contract method 0x7599ddb5.
//
// Solidity: function init(address _identityRegistry, address _compliance, string _name, string _symbol, uint8 _decimals, address _onchainID, address _paymentToken, address _custodian) returns()
func (_RealEstateToken *RealEstateTokenTransactor) Init(opts *bind.TransactOpts, _identityRegistry common.Address, _compliance common.Address, _name string, _symbol string, _decimals uint8, _onchainID common.Address, _paymentToken common.Address, _custodian common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "init", _identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID, _paymentToken, _custodian)
}

// Init is a paid mutator transaction binding the contract method 0x7599ddb5.
//
// Solidity: function init(address _identityRegistry, address _compliance, string _name, string _symbol, uint8 _decimals, address _onchainID, address _paymentToken, address _custodian) returns()
func (_RealEstateToken *RealEstateTokenSession) Init(_identityRegistry common.Address, _compliance common.Address, _name string, _symbol string, _decimals uint8, _onchainID common.Address, _paymentToken common.Address, _custodian common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Init(&_RealEstateToken.TransactOpts, _identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID, _paymentToken, _custodian)
}

// Init is a paid mutator transaction binding the contract method 0x7599ddb5.
//
// Solidity: function init(address _identityRegistry, address _compliance, string _name, string _symbol, uint8 _decimals, address _onchainID, address _paymentToken, address _custodian) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Init(_identityRegistry common.Address, _compliance common.Address, _name string, _symbol string, _decimals uint8, _onchainID common.Address, _paymentToken common.Address, _custodian common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Init(&_RealEstateToken.TransactOpts, _identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID, _paymentToken, _custodian)
}

// Init0 is a paid mutator transaction binding the contract method 0xf91b619c.
//
// Solidity: function init(address _identityRegistry, address _compliance, string _name, string _symbol, uint8 _decimals, address _onchainID) returns()
func (_RealEstateToken *RealEstateTokenTransactor) Init0(opts *bind.TransactOpts, _identityRegistry common.Address, _compliance common.Address, _name string, _symbol string, _decimals uint8, _onchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "init0", _identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID)
}

// Init0 is a paid mutator transaction binding the contract method 0xf91b619c.
//
// Solidity: function init(address _identityRegistry, address _compliance, string _name, string _symbol, uint8 _decimals, address _onchainID) returns()
func (_RealEstateToken *RealEstateTokenSession) Init0(_identityRegistry common.Address, _compliance common.Address, _name string, _symbol string, _decimals uint8, _onchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Init0(&_RealEstateToken.TransactOpts, _identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID)
}

// Init0 is a paid mutator transaction binding the contract method 0xf91b619c.
//
// Solidity: function init(address _identityRegistry, address _compliance, string _name, string _symbol, uint8 _decimals, address _onchainID) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Init0(_identityRegistry common.Address, _compliance common.Address, _name string, _symbol string, _decimals uint8, _onchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Init0(&_RealEstateToken.TransactOpts, _identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID)
}

// Invest is a paid mutator transaction binding the contract method 0x116201f5.
//
// Solidity: function invest(uint256 assetId, uint256 amount, uint256 paymentAmount, uint256 nonce, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_RealEstateToken *RealEstateTokenTransactor) Invest(opts *bind.TransactOpts, assetId *big.Int, amount *big.Int, paymentAmount *big.Int, nonce *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "invest", assetId, amount, paymentAmount, nonce, deadline, v, r, s)
}

// Invest is a paid mutator transaction binding the contract method 0x116201f5.
//
// Solidity: function invest(uint256 assetId, uint256 amount, uint256 paymentAmount, uint256 nonce, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_RealEstateToken *RealEstateTokenSession) Invest(assetId *big.Int, amount *big.Int, paymentAmount *big.Int, nonce *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Invest(&_RealEstateToken.TransactOpts, assetId, amount, paymentAmount, nonce, deadline, v, r, s)
}

// Invest is a paid mutator transaction binding the contract method 0x116201f5.
//
// Solidity: function invest(uint256 assetId, uint256 amount, uint256 paymentAmount, uint256 nonce, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Invest(assetId *big.Int, amount *big.Int, paymentAmount *big.Int, nonce *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Invest(&_RealEstateToken.TransactOpts, assetId, amount, paymentAmount, nonce, deadline, v, r, s)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactor) Mint(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "mint", _to, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenSession) Mint(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Mint(&_RealEstateToken.TransactOpts, _to, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Mint(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Mint(&_RealEstateToken.TransactOpts, _to, _amount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RealEstateToken *RealEstateTokenTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RealEstateToken *RealEstateTokenSession) Pause() (*types.Transaction, error) {
	return _RealEstateToken.Contract.Pause(&_RealEstateToken.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Pause() (*types.Transaction, error) {
	return _RealEstateToken.Contract.Pause(&_RealEstateToken.TransactOpts)
}

// RecoveryAddress is a paid mutator transaction binding the contract method 0x9285948a.
//
// Solidity: function recoveryAddress(address _lostWallet, address _newWallet, address _investorOnchainID) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) RecoveryAddress(opts *bind.TransactOpts, _lostWallet common.Address, _newWallet common.Address, _investorOnchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "recoveryAddress", _lostWallet, _newWallet, _investorOnchainID)
}

// RecoveryAddress is a paid mutator transaction binding the contract method 0x9285948a.
//
// Solidity: function recoveryAddress(address _lostWallet, address _newWallet, address _investorOnchainID) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) RecoveryAddress(_lostWallet common.Address, _newWallet common.Address, _investorOnchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RecoveryAddress(&_RealEstateToken.TransactOpts, _lostWallet, _newWallet, _investorOnchainID)
}

// RecoveryAddress is a paid mutator transaction binding the contract method 0x9285948a.
//
// Solidity: function recoveryAddress(address _lostWallet, address _newWallet, address _investorOnchainID) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) RecoveryAddress(_lostWallet common.Address, _newWallet common.Address, _investorOnchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RecoveryAddress(&_RealEstateToken.TransactOpts, _lostWallet, _newWallet, _investorOnchainID)
}

// RemoveAddressFromWhitelist is a paid mutator transaction binding the contract method 0x286dd3f5.
//
// Solidity: function removeAddressFromWhitelist(address _user) returns()
func (_RealEstateToken *RealEstateTokenTransactor) RemoveAddressFromWhitelist(opts *bind.TransactOpts, _user common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "removeAddressFromWhitelist", _user)
}

// RemoveAddressFromWhitelist is a paid mutator transaction binding the contract method 0x286dd3f5.
//
// Solidity: function removeAddressFromWhitelist(address _user) returns()
func (_RealEstateToken *RealEstateTokenSession) RemoveAddressFromWhitelist(_user common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RemoveAddressFromWhitelist(&_RealEstateToken.TransactOpts, _user)
}

// RemoveAddressFromWhitelist is a paid mutator transaction binding the contract method 0x286dd3f5.
//
// Solidity: function removeAddressFromWhitelist(address _user) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) RemoveAddressFromWhitelist(_user common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RemoveAddressFromWhitelist(&_RealEstateToken.TransactOpts, _user)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_RealEstateToken *RealEstateTokenTransactor) RemoveAgent(opts *bind.TransactOpts, _agent common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "removeAgent", _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_RealEstateToken *RealEstateTokenSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RemoveAgent(&_RealEstateToken.TransactOpts, _agent)
}

// RemoveAgent is a paid mutator transaction binding the contract method 0x97a6278e.
//
// Solidity: function removeAgent(address _agent) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) RemoveAgent(_agent common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.RemoveAgent(&_RealEstateToken.TransactOpts, _agent)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RealEstateToken *RealEstateTokenTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RealEstateToken *RealEstateTokenSession) RenounceOwnership() (*types.Transaction, error) {
	return _RealEstateToken.Contract.RenounceOwnership(&_RealEstateToken.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _RealEstateToken.Contract.RenounceOwnership(&_RealEstateToken.TransactOpts)
}

// SetAddressFrozen is a paid mutator transaction binding the contract method 0xc69c09cf.
//
// Solidity: function setAddressFrozen(address _userAddress, bool _freeze) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetAddressFrozen(opts *bind.TransactOpts, _userAddress common.Address, _freeze bool) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setAddressFrozen", _userAddress, _freeze)
}

// SetAddressFrozen is a paid mutator transaction binding the contract method 0xc69c09cf.
//
// Solidity: function setAddressFrozen(address _userAddress, bool _freeze) returns()
func (_RealEstateToken *RealEstateTokenSession) SetAddressFrozen(_userAddress common.Address, _freeze bool) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetAddressFrozen(&_RealEstateToken.TransactOpts, _userAddress, _freeze)
}

// SetAddressFrozen is a paid mutator transaction binding the contract method 0xc69c09cf.
//
// Solidity: function setAddressFrozen(address _userAddress, bool _freeze) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetAddressFrozen(_userAddress common.Address, _freeze bool) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetAddressFrozen(&_RealEstateToken.TransactOpts, _userAddress, _freeze)
}

// SetCompliance is a paid mutator transaction binding the contract method 0xf8981789.
//
// Solidity: function setCompliance(address _compliance) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetCompliance(opts *bind.TransactOpts, _compliance common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setCompliance", _compliance)
}

// SetCompliance is a paid mutator transaction binding the contract method 0xf8981789.
//
// Solidity: function setCompliance(address _compliance) returns()
func (_RealEstateToken *RealEstateTokenSession) SetCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetCompliance(&_RealEstateToken.TransactOpts, _compliance)
}

// SetCompliance is a paid mutator transaction binding the contract method 0xf8981789.
//
// Solidity: function setCompliance(address _compliance) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetCompliance(_compliance common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetCompliance(&_RealEstateToken.TransactOpts, _compliance)
}

// SetDocument is a paid mutator transaction binding the contract method 0x010648ca.
//
// Solidity: function setDocument(bytes32 _name, string _uri, bytes32 _documentHash) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetDocument(opts *bind.TransactOpts, _name [32]byte, _uri string, _documentHash [32]byte) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setDocument", _name, _uri, _documentHash)
}

// SetDocument is a paid mutator transaction binding the contract method 0x010648ca.
//
// Solidity: function setDocument(bytes32 _name, string _uri, bytes32 _documentHash) returns()
func (_RealEstateToken *RealEstateTokenSession) SetDocument(_name [32]byte, _uri string, _documentHash [32]byte) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetDocument(&_RealEstateToken.TransactOpts, _name, _uri, _documentHash)
}

// SetDocument is a paid mutator transaction binding the contract method 0x010648ca.
//
// Solidity: function setDocument(bytes32 _name, string _uri, bytes32 _documentHash) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetDocument(_name [32]byte, _uri string, _documentHash [32]byte) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetDocument(&_RealEstateToken.TransactOpts, _name, _uri, _documentHash)
}

// SetIdentityRegistry is a paid mutator transaction binding the contract method 0xcbf3f861.
//
// Solidity: function setIdentityRegistry(address _identityRegistry) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetIdentityRegistry(opts *bind.TransactOpts, _identityRegistry common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setIdentityRegistry", _identityRegistry)
}

// SetIdentityRegistry is a paid mutator transaction binding the contract method 0xcbf3f861.
//
// Solidity: function setIdentityRegistry(address _identityRegistry) returns()
func (_RealEstateToken *RealEstateTokenSession) SetIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetIdentityRegistry(&_RealEstateToken.TransactOpts, _identityRegistry)
}

// SetIdentityRegistry is a paid mutator transaction binding the contract method 0xcbf3f861.
//
// Solidity: function setIdentityRegistry(address _identityRegistry) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetIdentityRegistry(_identityRegistry common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetIdentityRegistry(&_RealEstateToken.TransactOpts, _identityRegistry)
}

// SetName is a paid mutator transaction binding the contract method 0xc47f0027.
//
// Solidity: function setName(string _name) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetName(opts *bind.TransactOpts, _name string) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setName", _name)
}

// SetName is a paid mutator transaction binding the contract method 0xc47f0027.
//
// Solidity: function setName(string _name) returns()
func (_RealEstateToken *RealEstateTokenSession) SetName(_name string) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetName(&_RealEstateToken.TransactOpts, _name)
}

// SetName is a paid mutator transaction binding the contract method 0xc47f0027.
//
// Solidity: function setName(string _name) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetName(_name string) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetName(&_RealEstateToken.TransactOpts, _name)
}

// SetOnchainID is a paid mutator transaction binding the contract method 0x3d1ddc5b.
//
// Solidity: function setOnchainID(address _onchainID) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetOnchainID(opts *bind.TransactOpts, _onchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setOnchainID", _onchainID)
}

// SetOnchainID is a paid mutator transaction binding the contract method 0x3d1ddc5b.
//
// Solidity: function setOnchainID(address _onchainID) returns()
func (_RealEstateToken *RealEstateTokenSession) SetOnchainID(_onchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetOnchainID(&_RealEstateToken.TransactOpts, _onchainID)
}

// SetOnchainID is a paid mutator transaction binding the contract method 0x3d1ddc5b.
//
// Solidity: function setOnchainID(address _onchainID) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetOnchainID(_onchainID common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetOnchainID(&_RealEstateToken.TransactOpts, _onchainID)
}

// SetSymbol is a paid mutator transaction binding the contract method 0xb84c8246.
//
// Solidity: function setSymbol(string _symbol) returns()
func (_RealEstateToken *RealEstateTokenTransactor) SetSymbol(opts *bind.TransactOpts, _symbol string) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "setSymbol", _symbol)
}

// SetSymbol is a paid mutator transaction binding the contract method 0xb84c8246.
//
// Solidity: function setSymbol(string _symbol) returns()
func (_RealEstateToken *RealEstateTokenSession) SetSymbol(_symbol string) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetSymbol(&_RealEstateToken.TransactOpts, _symbol)
}

// SetSymbol is a paid mutator transaction binding the contract method 0xb84c8246.
//
// Solidity: function setSymbol(string _symbol) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) SetSymbol(_symbol string) (*types.Transaction, error) {
	return _RealEstateToken.Contract.SetSymbol(&_RealEstateToken.TransactOpts, _symbol)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) Transfer(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "transfer", _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) Transfer(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Transfer(&_RealEstateToken.TransactOpts, _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) Transfer(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.Transfer(&_RealEstateToken.TransactOpts, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactor) TransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "transferFrom", _from, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenSession) TransferFrom(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.TransferFrom(&_RealEstateToken.TransactOpts, _from, _to, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _amount) returns(bool)
func (_RealEstateToken *RealEstateTokenTransactorSession) TransferFrom(_from common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.TransferFrom(&_RealEstateToken.TransactOpts, _from, _to, _amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RealEstateToken *RealEstateTokenTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RealEstateToken *RealEstateTokenSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.TransferOwnership(&_RealEstateToken.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RealEstateToken.Contract.TransferOwnership(&_RealEstateToken.TransactOpts, newOwner)
}

// UnfreezePartialTokens is a paid mutator transaction binding the contract method 0x1fe56f7d.
//
// Solidity: function unfreezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactor) UnfreezePartialTokens(opts *bind.TransactOpts, _userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "unfreezePartialTokens", _userAddress, _amount)
}

// UnfreezePartialTokens is a paid mutator transaction binding the contract method 0x1fe56f7d.
//
// Solidity: function unfreezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenSession) UnfreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.UnfreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddress, _amount)
}

// UnfreezePartialTokens is a paid mutator transaction binding the contract method 0x1fe56f7d.
//
// Solidity: function unfreezePartialTokens(address _userAddress, uint256 _amount) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) UnfreezePartialTokens(_userAddress common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.UnfreezePartialTokens(&_RealEstateToken.TransactOpts, _userAddress, _amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_RealEstateToken *RealEstateTokenTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_RealEstateToken *RealEstateTokenSession) Unpause() (*types.Transaction, error) {
	return _RealEstateToken.Contract.Unpause(&_RealEstateToken.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) Unpause() (*types.Transaction, error) {
	return _RealEstateToken.Contract.Unpause(&_RealEstateToken.TransactOpts)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xfd9be522.
//
// Solidity: function withdrawFee(address recipient, uint256 amount) returns()
func (_RealEstateToken *RealEstateTokenTransactor) WithdrawFee(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.contract.Transact(opts, "withdrawFee", recipient, amount)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xfd9be522.
//
// Solidity: function withdrawFee(address recipient, uint256 amount) returns()
func (_RealEstateToken *RealEstateTokenSession) WithdrawFee(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.WithdrawFee(&_RealEstateToken.TransactOpts, recipient, amount)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xfd9be522.
//
// Solidity: function withdrawFee(address recipient, uint256 amount) returns()
func (_RealEstateToken *RealEstateTokenTransactorSession) WithdrawFee(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _RealEstateToken.Contract.WithdrawFee(&_RealEstateToken.TransactOpts, recipient, amount)
}

// RealEstateTokenAddressFrozenIterator is returned from FilterAddressFrozen and is used to iterate over the raw logs and unpacked data for AddressFrozen events raised by the RealEstateToken contract.
type RealEstateTokenAddressFrozenIterator struct {
	Event *RealEstateTokenAddressFrozen // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenAddressFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenAddressFrozen)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenAddressFrozen)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenAddressFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenAddressFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenAddressFrozen represents a AddressFrozen event raised by the RealEstateToken contract.
type RealEstateTokenAddressFrozen struct {
	UserAddress common.Address
	IsFrozen    bool
	Owner       common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAddressFrozen is a free log retrieval operation binding the contract event 0x7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f436.
//
// Solidity: event AddressFrozen(address indexed _userAddress, bool indexed _isFrozen, address indexed _owner)
func (_RealEstateToken *RealEstateTokenFilterer) FilterAddressFrozen(opts *bind.FilterOpts, _userAddress []common.Address, _isFrozen []bool, _owner []common.Address) (*RealEstateTokenAddressFrozenIterator, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}
	var _isFrozenRule []interface{}
	for _, _isFrozenItem := range _isFrozen {
		_isFrozenRule = append(_isFrozenRule, _isFrozenItem)
	}
	var _ownerRule []interface{}
	for _, _ownerItem := range _owner {
		_ownerRule = append(_ownerRule, _ownerItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "AddressFrozen", _userAddressRule, _isFrozenRule, _ownerRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenAddressFrozenIterator{contract: _RealEstateToken.contract, event: "AddressFrozen", logs: logs, sub: sub}, nil
}

// WatchAddressFrozen is a free log subscription operation binding the contract event 0x7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f436.
//
// Solidity: event AddressFrozen(address indexed _userAddress, bool indexed _isFrozen, address indexed _owner)
func (_RealEstateToken *RealEstateTokenFilterer) WatchAddressFrozen(opts *bind.WatchOpts, sink chan<- *RealEstateTokenAddressFrozen, _userAddress []common.Address, _isFrozen []bool, _owner []common.Address) (event.Subscription, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}
	var _isFrozenRule []interface{}
	for _, _isFrozenItem := range _isFrozen {
		_isFrozenRule = append(_isFrozenRule, _isFrozenItem)
	}
	var _ownerRule []interface{}
	for _, _ownerItem := range _owner {
		_ownerRule = append(_ownerRule, _ownerItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "AddressFrozen", _userAddressRule, _isFrozenRule, _ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenAddressFrozen)
				if err := _RealEstateToken.contract.UnpackLog(event, "AddressFrozen", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAddressFrozen is a log parse operation binding the contract event 0x7fa523c84ab8d7fc5b72f08b9e46dbbf10c39e119a075b3e317002d14bc9f436.
//
// Solidity: event AddressFrozen(address indexed _userAddress, bool indexed _isFrozen, address indexed _owner)
func (_RealEstateToken *RealEstateTokenFilterer) ParseAddressFrozen(log types.Log) (*RealEstateTokenAddressFrozen, error) {
	event := new(RealEstateTokenAddressFrozen)
	if err := _RealEstateToken.contract.UnpackLog(event, "AddressFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenAgentAddedIterator is returned from FilterAgentAdded and is used to iterate over the raw logs and unpacked data for AgentAdded events raised by the RealEstateToken contract.
type RealEstateTokenAgentAddedIterator struct {
	Event *RealEstateTokenAgentAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenAgentAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenAgentAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenAgentAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenAgentAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenAgentAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenAgentAdded represents a AgentAdded event raised by the RealEstateToken contract.
type RealEstateTokenAgentAdded struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentAdded is a free log retrieval operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_RealEstateToken *RealEstateTokenFilterer) FilterAgentAdded(opts *bind.FilterOpts, _agent []common.Address) (*RealEstateTokenAgentAddedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenAgentAddedIterator{contract: _RealEstateToken.contract, event: "AgentAdded", logs: logs, sub: sub}, nil
}

// WatchAgentAdded is a free log subscription operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_RealEstateToken *RealEstateTokenFilterer) WatchAgentAdded(opts *bind.WatchOpts, sink chan<- *RealEstateTokenAgentAdded, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "AgentAdded", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenAgentAdded)
				if err := _RealEstateToken.contract.UnpackLog(event, "AgentAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAgentAdded is a log parse operation binding the contract event 0xf68e73cec97f2d70aa641fb26e87a4383686e2efacb648f2165aeb02ac562ec5.
//
// Solidity: event AgentAdded(address indexed _agent)
func (_RealEstateToken *RealEstateTokenFilterer) ParseAgentAdded(log types.Log) (*RealEstateTokenAgentAdded, error) {
	event := new(RealEstateTokenAgentAdded)
	if err := _RealEstateToken.contract.UnpackLog(event, "AgentAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenAgentRemovedIterator is returned from FilterAgentRemoved and is used to iterate over the raw logs and unpacked data for AgentRemoved events raised by the RealEstateToken contract.
type RealEstateTokenAgentRemovedIterator struct {
	Event *RealEstateTokenAgentRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenAgentRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenAgentRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenAgentRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenAgentRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenAgentRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenAgentRemoved represents a AgentRemoved event raised by the RealEstateToken contract.
type RealEstateTokenAgentRemoved struct {
	Agent common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAgentRemoved is a free log retrieval operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_RealEstateToken *RealEstateTokenFilterer) FilterAgentRemoved(opts *bind.FilterOpts, _agent []common.Address) (*RealEstateTokenAgentRemovedIterator, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenAgentRemovedIterator{contract: _RealEstateToken.contract, event: "AgentRemoved", logs: logs, sub: sub}, nil
}

// WatchAgentRemoved is a free log subscription operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_RealEstateToken *RealEstateTokenFilterer) WatchAgentRemoved(opts *bind.WatchOpts, sink chan<- *RealEstateTokenAgentRemoved, _agent []common.Address) (event.Subscription, error) {

	var _agentRule []interface{}
	for _, _agentItem := range _agent {
		_agentRule = append(_agentRule, _agentItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "AgentRemoved", _agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenAgentRemoved)
				if err := _RealEstateToken.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAgentRemoved is a log parse operation binding the contract event 0xed9c8ad8d5a0a66898ea49d2956929c93ae2e8bd50281b2ed897c5d1a6737e0b.
//
// Solidity: event AgentRemoved(address indexed _agent)
func (_RealEstateToken *RealEstateTokenFilterer) ParseAgentRemoved(log types.Log) (*RealEstateTokenAgentRemoved, error) {
	event := new(RealEstateTokenAgentRemoved)
	if err := _RealEstateToken.contract.UnpackLog(event, "AgentRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the RealEstateToken contract.
type RealEstateTokenApprovalIterator struct {
	Event *RealEstateTokenApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenApproval represents a Approval event raised by the RealEstateToken contract.
type RealEstateTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_RealEstateToken *RealEstateTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*RealEstateTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenApprovalIterator{contract: _RealEstateToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_RealEstateToken *RealEstateTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *RealEstateTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenApproval)
				if err := _RealEstateToken.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_RealEstateToken *RealEstateTokenFilterer) ParseApproval(log types.Log) (*RealEstateTokenApproval, error) {
	event := new(RealEstateTokenApproval)
	if err := _RealEstateToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenComplianceAddedIterator is returned from FilterComplianceAdded and is used to iterate over the raw logs and unpacked data for ComplianceAdded events raised by the RealEstateToken contract.
type RealEstateTokenComplianceAddedIterator struct {
	Event *RealEstateTokenComplianceAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenComplianceAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenComplianceAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenComplianceAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenComplianceAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenComplianceAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenComplianceAdded represents a ComplianceAdded event raised by the RealEstateToken contract.
type RealEstateTokenComplianceAdded struct {
	Compliance common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterComplianceAdded is a free log retrieval operation binding the contract event 0x7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b6.
//
// Solidity: event ComplianceAdded(address indexed _compliance)
func (_RealEstateToken *RealEstateTokenFilterer) FilterComplianceAdded(opts *bind.FilterOpts, _compliance []common.Address) (*RealEstateTokenComplianceAddedIterator, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "ComplianceAdded", _complianceRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenComplianceAddedIterator{contract: _RealEstateToken.contract, event: "ComplianceAdded", logs: logs, sub: sub}, nil
}

// WatchComplianceAdded is a free log subscription operation binding the contract event 0x7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b6.
//
// Solidity: event ComplianceAdded(address indexed _compliance)
func (_RealEstateToken *RealEstateTokenFilterer) WatchComplianceAdded(opts *bind.WatchOpts, sink chan<- *RealEstateTokenComplianceAdded, _compliance []common.Address) (event.Subscription, error) {

	var _complianceRule []interface{}
	for _, _complianceItem := range _compliance {
		_complianceRule = append(_complianceRule, _complianceItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "ComplianceAdded", _complianceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenComplianceAdded)
				if err := _RealEstateToken.contract.UnpackLog(event, "ComplianceAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseComplianceAdded is a log parse operation binding the contract event 0x7f3a888862559648ec01d97deb7b5012bff86dc91e654a1de397170db40e35b6.
//
// Solidity: event ComplianceAdded(address indexed _compliance)
func (_RealEstateToken *RealEstateTokenFilterer) ParseComplianceAdded(log types.Log) (*RealEstateTokenComplianceAdded, error) {
	event := new(RealEstateTokenComplianceAdded)
	if err := _RealEstateToken.contract.UnpackLog(event, "ComplianceAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenDocumentUpdatedIterator is returned from FilterDocumentUpdated and is used to iterate over the raw logs and unpacked data for DocumentUpdated events raised by the RealEstateToken contract.
type RealEstateTokenDocumentUpdatedIterator struct {
	Event *RealEstateTokenDocumentUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenDocumentUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenDocumentUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenDocumentUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenDocumentUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenDocumentUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenDocumentUpdated represents a DocumentUpdated event raised by the RealEstateToken contract.
type RealEstateTokenDocumentUpdated struct {
	Name        [32]byte
	Uri         string
	ContentHash [32]byte
	Timestamp   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterDocumentUpdated is a free log retrieval operation binding the contract event 0xa0bf3f4ec63f61112bb124136e4a1f743d2b9d29b22b65a6109bf9f49ef98262.
//
// Solidity: event DocumentUpdated(bytes32 indexed name, string uri, bytes32 contentHash, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) FilterDocumentUpdated(opts *bind.FilterOpts, name [][32]byte) (*RealEstateTokenDocumentUpdatedIterator, error) {

	var nameRule []interface{}
	for _, nameItem := range name {
		nameRule = append(nameRule, nameItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "DocumentUpdated", nameRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenDocumentUpdatedIterator{contract: _RealEstateToken.contract, event: "DocumentUpdated", logs: logs, sub: sub}, nil
}

// WatchDocumentUpdated is a free log subscription operation binding the contract event 0xa0bf3f4ec63f61112bb124136e4a1f743d2b9d29b22b65a6109bf9f49ef98262.
//
// Solidity: event DocumentUpdated(bytes32 indexed name, string uri, bytes32 contentHash, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) WatchDocumentUpdated(opts *bind.WatchOpts, sink chan<- *RealEstateTokenDocumentUpdated, name [][32]byte) (event.Subscription, error) {

	var nameRule []interface{}
	for _, nameItem := range name {
		nameRule = append(nameRule, nameItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "DocumentUpdated", nameRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenDocumentUpdated)
				if err := _RealEstateToken.contract.UnpackLog(event, "DocumentUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDocumentUpdated is a log parse operation binding the contract event 0xa0bf3f4ec63f61112bb124136e4a1f743d2b9d29b22b65a6109bf9f49ef98262.
//
// Solidity: event DocumentUpdated(bytes32 indexed name, string uri, bytes32 contentHash, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) ParseDocumentUpdated(log types.Log) (*RealEstateTokenDocumentUpdated, error) {
	event := new(RealEstateTokenDocumentUpdated)
	if err := _RealEstateToken.contract.UnpackLog(event, "DocumentUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenFeeWithdrawnIterator is returned from FilterFeeWithdrawn and is used to iterate over the raw logs and unpacked data for FeeWithdrawn events raised by the RealEstateToken contract.
type RealEstateTokenFeeWithdrawnIterator struct {
	Event *RealEstateTokenFeeWithdrawn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenFeeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenFeeWithdrawn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenFeeWithdrawn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenFeeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenFeeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenFeeWithdrawn represents a FeeWithdrawn event raised by the RealEstateToken contract.
type RealEstateTokenFeeWithdrawn struct {
	Recipient common.Address
	Amount    *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeeWithdrawn is a free log retrieval operation binding the contract event 0xb69e29a46d63092cadaa0577b63f2df489a350647b283ea59c6e84d70668f87a.
//
// Solidity: event FeeWithdrawn(address indexed recipient, uint256 amount, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) FilterFeeWithdrawn(opts *bind.FilterOpts, recipient []common.Address) (*RealEstateTokenFeeWithdrawnIterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "FeeWithdrawn", recipientRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenFeeWithdrawnIterator{contract: _RealEstateToken.contract, event: "FeeWithdrawn", logs: logs, sub: sub}, nil
}

// WatchFeeWithdrawn is a free log subscription operation binding the contract event 0xb69e29a46d63092cadaa0577b63f2df489a350647b283ea59c6e84d70668f87a.
//
// Solidity: event FeeWithdrawn(address indexed recipient, uint256 amount, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) WatchFeeWithdrawn(opts *bind.WatchOpts, sink chan<- *RealEstateTokenFeeWithdrawn, recipient []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "FeeWithdrawn", recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenFeeWithdrawn)
				if err := _RealEstateToken.contract.UnpackLog(event, "FeeWithdrawn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeeWithdrawn is a log parse operation binding the contract event 0xb69e29a46d63092cadaa0577b63f2df489a350647b283ea59c6e84d70668f87a.
//
// Solidity: event FeeWithdrawn(address indexed recipient, uint256 amount, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) ParseFeeWithdrawn(log types.Log) (*RealEstateTokenFeeWithdrawn, error) {
	event := new(RealEstateTokenFeeWithdrawn)
	if err := _RealEstateToken.contract.UnpackLog(event, "FeeWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenIdentityRegistryAddedIterator is returned from FilterIdentityRegistryAdded and is used to iterate over the raw logs and unpacked data for IdentityRegistryAdded events raised by the RealEstateToken contract.
type RealEstateTokenIdentityRegistryAddedIterator struct {
	Event *RealEstateTokenIdentityRegistryAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenIdentityRegistryAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenIdentityRegistryAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenIdentityRegistryAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenIdentityRegistryAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenIdentityRegistryAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenIdentityRegistryAdded represents a IdentityRegistryAdded event raised by the RealEstateToken contract.
type RealEstateTokenIdentityRegistryAdded struct {
	IdentityRegistry common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterIdentityRegistryAdded is a free log retrieval operation binding the contract event 0xd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c.
//
// Solidity: event IdentityRegistryAdded(address indexed _identityRegistry)
func (_RealEstateToken *RealEstateTokenFilterer) FilterIdentityRegistryAdded(opts *bind.FilterOpts, _identityRegistry []common.Address) (*RealEstateTokenIdentityRegistryAddedIterator, error) {

	var _identityRegistryRule []interface{}
	for _, _identityRegistryItem := range _identityRegistry {
		_identityRegistryRule = append(_identityRegistryRule, _identityRegistryItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "IdentityRegistryAdded", _identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenIdentityRegistryAddedIterator{contract: _RealEstateToken.contract, event: "IdentityRegistryAdded", logs: logs, sub: sub}, nil
}

// WatchIdentityRegistryAdded is a free log subscription operation binding the contract event 0xd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c.
//
// Solidity: event IdentityRegistryAdded(address indexed _identityRegistry)
func (_RealEstateToken *RealEstateTokenFilterer) WatchIdentityRegistryAdded(opts *bind.WatchOpts, sink chan<- *RealEstateTokenIdentityRegistryAdded, _identityRegistry []common.Address) (event.Subscription, error) {

	var _identityRegistryRule []interface{}
	for _, _identityRegistryItem := range _identityRegistry {
		_identityRegistryRule = append(_identityRegistryRule, _identityRegistryItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "IdentityRegistryAdded", _identityRegistryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenIdentityRegistryAdded)
				if err := _RealEstateToken.contract.UnpackLog(event, "IdentityRegistryAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIdentityRegistryAdded is a log parse operation binding the contract event 0xd2be862d755bca7e0d39772b2cab3a5578da9c285f69199f4c063c2294a7f36c.
//
// Solidity: event IdentityRegistryAdded(address indexed _identityRegistry)
func (_RealEstateToken *RealEstateTokenFilterer) ParseIdentityRegistryAdded(log types.Log) (*RealEstateTokenIdentityRegistryAdded, error) {
	event := new(RealEstateTokenIdentityRegistryAdded)
	if err := _RealEstateToken.contract.UnpackLog(event, "IdentityRegistryAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the RealEstateToken contract.
type RealEstateTokenInitializedIterator struct {
	Event *RealEstateTokenInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenInitialized represents a Initialized event raised by the RealEstateToken contract.
type RealEstateTokenInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RealEstateToken *RealEstateTokenFilterer) FilterInitialized(opts *bind.FilterOpts) (*RealEstateTokenInitializedIterator, error) {

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenInitializedIterator{contract: _RealEstateToken.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RealEstateToken *RealEstateTokenFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *RealEstateTokenInitialized) (event.Subscription, error) {

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenInitialized)
				if err := _RealEstateToken.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RealEstateToken *RealEstateTokenFilterer) ParseInitialized(log types.Log) (*RealEstateTokenInitialized, error) {
	event := new(RealEstateTokenInitialized)
	if err := _RealEstateToken.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenInvestedIterator is returned from FilterInvested and is used to iterate over the raw logs and unpacked data for Invested events raised by the RealEstateToken contract.
type RealEstateTokenInvestedIterator struct {
	Event *RealEstateTokenInvested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenInvestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenInvested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenInvested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenInvestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenInvestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenInvested represents a Invested event raised by the RealEstateToken contract.
type RealEstateTokenInvested struct {
	User      common.Address
	Amount    *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterInvested is a free log retrieval operation binding the contract event 0x9e9d071824fd57d062ca63fd8b786d8da48a6807eebbcb2d83f9e8d21398e28c.
//
// Solidity: event Invested(address indexed user, uint256 amount, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) FilterInvested(opts *bind.FilterOpts, user []common.Address) (*RealEstateTokenInvestedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "Invested", userRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenInvestedIterator{contract: _RealEstateToken.contract, event: "Invested", logs: logs, sub: sub}, nil
}

// WatchInvested is a free log subscription operation binding the contract event 0x9e9d071824fd57d062ca63fd8b786d8da48a6807eebbcb2d83f9e8d21398e28c.
//
// Solidity: event Invested(address indexed user, uint256 amount, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) WatchInvested(opts *bind.WatchOpts, sink chan<- *RealEstateTokenInvested, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "Invested", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenInvested)
				if err := _RealEstateToken.contract.UnpackLog(event, "Invested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInvested is a log parse operation binding the contract event 0x9e9d071824fd57d062ca63fd8b786d8da48a6807eebbcb2d83f9e8d21398e28c.
//
// Solidity: event Invested(address indexed user, uint256 amount, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) ParseInvested(log types.Log) (*RealEstateTokenInvested, error) {
	event := new(RealEstateTokenInvested)
	if err := _RealEstateToken.contract.UnpackLog(event, "Invested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the RealEstateToken contract.
type RealEstateTokenOwnershipTransferredIterator struct {
	Event *RealEstateTokenOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenOwnershipTransferred represents a OwnershipTransferred event raised by the RealEstateToken contract.
type RealEstateTokenOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RealEstateToken *RealEstateTokenFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*RealEstateTokenOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenOwnershipTransferredIterator{contract: _RealEstateToken.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RealEstateToken *RealEstateTokenFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *RealEstateTokenOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenOwnershipTransferred)
				if err := _RealEstateToken.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RealEstateToken *RealEstateTokenFilterer) ParseOwnershipTransferred(log types.Log) (*RealEstateTokenOwnershipTransferred, error) {
	event := new(RealEstateTokenOwnershipTransferred)
	if err := _RealEstateToken.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the RealEstateToken contract.
type RealEstateTokenPausedIterator struct {
	Event *RealEstateTokenPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenPaused represents a Paused event raised by the RealEstateToken contract.
type RealEstateTokenPaused struct {
	UserAddress common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address _userAddress)
func (_RealEstateToken *RealEstateTokenFilterer) FilterPaused(opts *bind.FilterOpts) (*RealEstateTokenPausedIterator, error) {

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenPausedIterator{contract: _RealEstateToken.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address _userAddress)
func (_RealEstateToken *RealEstateTokenFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *RealEstateTokenPaused) (event.Subscription, error) {

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenPaused)
				if err := _RealEstateToken.contract.UnpackLog(event, "Paused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address _userAddress)
func (_RealEstateToken *RealEstateTokenFilterer) ParsePaused(log types.Log) (*RealEstateTokenPaused, error) {
	event := new(RealEstateTokenPaused)
	if err := _RealEstateToken.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenRecoverySuccessIterator is returned from FilterRecoverySuccess and is used to iterate over the raw logs and unpacked data for RecoverySuccess events raised by the RealEstateToken contract.
type RealEstateTokenRecoverySuccessIterator struct {
	Event *RealEstateTokenRecoverySuccess // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenRecoverySuccessIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenRecoverySuccess)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenRecoverySuccess)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenRecoverySuccessIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenRecoverySuccessIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenRecoverySuccess represents a RecoverySuccess event raised by the RealEstateToken contract.
type RealEstateTokenRecoverySuccess struct {
	LostWallet        common.Address
	NewWallet         common.Address
	InvestorOnchainID common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRecoverySuccess is a free log retrieval operation binding the contract event 0xf0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed0.
//
// Solidity: event RecoverySuccess(address indexed _lostWallet, address indexed _newWallet, address indexed _investorOnchainID)
func (_RealEstateToken *RealEstateTokenFilterer) FilterRecoverySuccess(opts *bind.FilterOpts, _lostWallet []common.Address, _newWallet []common.Address, _investorOnchainID []common.Address) (*RealEstateTokenRecoverySuccessIterator, error) {

	var _lostWalletRule []interface{}
	for _, _lostWalletItem := range _lostWallet {
		_lostWalletRule = append(_lostWalletRule, _lostWalletItem)
	}
	var _newWalletRule []interface{}
	for _, _newWalletItem := range _newWallet {
		_newWalletRule = append(_newWalletRule, _newWalletItem)
	}
	var _investorOnchainIDRule []interface{}
	for _, _investorOnchainIDItem := range _investorOnchainID {
		_investorOnchainIDRule = append(_investorOnchainIDRule, _investorOnchainIDItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "RecoverySuccess", _lostWalletRule, _newWalletRule, _investorOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenRecoverySuccessIterator{contract: _RealEstateToken.contract, event: "RecoverySuccess", logs: logs, sub: sub}, nil
}

// WatchRecoverySuccess is a free log subscription operation binding the contract event 0xf0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed0.
//
// Solidity: event RecoverySuccess(address indexed _lostWallet, address indexed _newWallet, address indexed _investorOnchainID)
func (_RealEstateToken *RealEstateTokenFilterer) WatchRecoverySuccess(opts *bind.WatchOpts, sink chan<- *RealEstateTokenRecoverySuccess, _lostWallet []common.Address, _newWallet []common.Address, _investorOnchainID []common.Address) (event.Subscription, error) {

	var _lostWalletRule []interface{}
	for _, _lostWalletItem := range _lostWallet {
		_lostWalletRule = append(_lostWalletRule, _lostWalletItem)
	}
	var _newWalletRule []interface{}
	for _, _newWalletItem := range _newWallet {
		_newWalletRule = append(_newWalletRule, _newWalletItem)
	}
	var _investorOnchainIDRule []interface{}
	for _, _investorOnchainIDItem := range _investorOnchainID {
		_investorOnchainIDRule = append(_investorOnchainIDRule, _investorOnchainIDItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "RecoverySuccess", _lostWalletRule, _newWalletRule, _investorOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenRecoverySuccess)
				if err := _RealEstateToken.contract.UnpackLog(event, "RecoverySuccess", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRecoverySuccess is a log parse operation binding the contract event 0xf0c9129a94f30f1caaceb63e44b9811d0a3edf1d6c23757f346093af5553fed0.
//
// Solidity: event RecoverySuccess(address indexed _lostWallet, address indexed _newWallet, address indexed _investorOnchainID)
func (_RealEstateToken *RealEstateTokenFilterer) ParseRecoverySuccess(log types.Log) (*RealEstateTokenRecoverySuccess, error) {
	event := new(RealEstateTokenRecoverySuccess)
	if err := _RealEstateToken.contract.UnpackLog(event, "RecoverySuccess", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenSaleFinalizedIterator is returned from FilterSaleFinalized and is used to iterate over the raw logs and unpacked data for SaleFinalized events raised by the RealEstateToken contract.
type RealEstateTokenSaleFinalizedIterator struct {
	Event *RealEstateTokenSaleFinalized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenSaleFinalizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenSaleFinalized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenSaleFinalized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenSaleFinalizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenSaleFinalizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenSaleFinalized represents a SaleFinalized event raised by the RealEstateToken contract.
type RealEstateTokenSaleFinalized struct {
	Custodian   common.Address
	TotalRaised *big.Int
	Timestamp   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSaleFinalized is a free log retrieval operation binding the contract event 0x9900710ed02b4a0f506b2136bff1db79a3e8ca4266134d03c97559e66f5bccd9.
//
// Solidity: event SaleFinalized(address indexed custodian, uint256 totalRaised, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) FilterSaleFinalized(opts *bind.FilterOpts, custodian []common.Address) (*RealEstateTokenSaleFinalizedIterator, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "SaleFinalized", custodianRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenSaleFinalizedIterator{contract: _RealEstateToken.contract, event: "SaleFinalized", logs: logs, sub: sub}, nil
}

// WatchSaleFinalized is a free log subscription operation binding the contract event 0x9900710ed02b4a0f506b2136bff1db79a3e8ca4266134d03c97559e66f5bccd9.
//
// Solidity: event SaleFinalized(address indexed custodian, uint256 totalRaised, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) WatchSaleFinalized(opts *bind.WatchOpts, sink chan<- *RealEstateTokenSaleFinalized, custodian []common.Address) (event.Subscription, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "SaleFinalized", custodianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenSaleFinalized)
				if err := _RealEstateToken.contract.UnpackLog(event, "SaleFinalized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSaleFinalized is a log parse operation binding the contract event 0x9900710ed02b4a0f506b2136bff1db79a3e8ca4266134d03c97559e66f5bccd9.
//
// Solidity: event SaleFinalized(address indexed custodian, uint256 totalRaised, uint256 timestamp)
func (_RealEstateToken *RealEstateTokenFilterer) ParseSaleFinalized(log types.Log) (*RealEstateTokenSaleFinalized, error) {
	event := new(RealEstateTokenSaleFinalized)
	if err := _RealEstateToken.contract.UnpackLog(event, "SaleFinalized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenTokensFrozenIterator is returned from FilterTokensFrozen and is used to iterate over the raw logs and unpacked data for TokensFrozen events raised by the RealEstateToken contract.
type RealEstateTokenTokensFrozenIterator struct {
	Event *RealEstateTokenTokensFrozen // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenTokensFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenTokensFrozen)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenTokensFrozen)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenTokensFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenTokensFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenTokensFrozen represents a TokensFrozen event raised by the RealEstateToken contract.
type RealEstateTokenTokensFrozen struct {
	UserAddress common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTokensFrozen is a free log retrieval operation binding the contract event 0xa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45.
//
// Solidity: event TokensFrozen(address indexed _userAddress, uint256 _amount)
func (_RealEstateToken *RealEstateTokenFilterer) FilterTokensFrozen(opts *bind.FilterOpts, _userAddress []common.Address) (*RealEstateTokenTokensFrozenIterator, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "TokensFrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenTokensFrozenIterator{contract: _RealEstateToken.contract, event: "TokensFrozen", logs: logs, sub: sub}, nil
}

// WatchTokensFrozen is a free log subscription operation binding the contract event 0xa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45.
//
// Solidity: event TokensFrozen(address indexed _userAddress, uint256 _amount)
func (_RealEstateToken *RealEstateTokenFilterer) WatchTokensFrozen(opts *bind.WatchOpts, sink chan<- *RealEstateTokenTokensFrozen, _userAddress []common.Address) (event.Subscription, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "TokensFrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenTokensFrozen)
				if err := _RealEstateToken.contract.UnpackLog(event, "TokensFrozen", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTokensFrozen is a log parse operation binding the contract event 0xa065e63c631c86f1b9f66a4a2f63f2093bf1c2168d23290259dbd969e0222a45.
//
// Solidity: event TokensFrozen(address indexed _userAddress, uint256 _amount)
func (_RealEstateToken *RealEstateTokenFilterer) ParseTokensFrozen(log types.Log) (*RealEstateTokenTokensFrozen, error) {
	event := new(RealEstateTokenTokensFrozen)
	if err := _RealEstateToken.contract.UnpackLog(event, "TokensFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenTokensUnfrozenIterator is returned from FilterTokensUnfrozen and is used to iterate over the raw logs and unpacked data for TokensUnfrozen events raised by the RealEstateToken contract.
type RealEstateTokenTokensUnfrozenIterator struct {
	Event *RealEstateTokenTokensUnfrozen // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenTokensUnfrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenTokensUnfrozen)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenTokensUnfrozen)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenTokensUnfrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenTokensUnfrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenTokensUnfrozen represents a TokensUnfrozen event raised by the RealEstateToken contract.
type RealEstateTokenTokensUnfrozen struct {
	UserAddress common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTokensUnfrozen is a free log retrieval operation binding the contract event 0x9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d6.
//
// Solidity: event TokensUnfrozen(address indexed _userAddress, uint256 _amount)
func (_RealEstateToken *RealEstateTokenFilterer) FilterTokensUnfrozen(opts *bind.FilterOpts, _userAddress []common.Address) (*RealEstateTokenTokensUnfrozenIterator, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "TokensUnfrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenTokensUnfrozenIterator{contract: _RealEstateToken.contract, event: "TokensUnfrozen", logs: logs, sub: sub}, nil
}

// WatchTokensUnfrozen is a free log subscription operation binding the contract event 0x9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d6.
//
// Solidity: event TokensUnfrozen(address indexed _userAddress, uint256 _amount)
func (_RealEstateToken *RealEstateTokenFilterer) WatchTokensUnfrozen(opts *bind.WatchOpts, sink chan<- *RealEstateTokenTokensUnfrozen, _userAddress []common.Address) (event.Subscription, error) {

	var _userAddressRule []interface{}
	for _, _userAddressItem := range _userAddress {
		_userAddressRule = append(_userAddressRule, _userAddressItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "TokensUnfrozen", _userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenTokensUnfrozen)
				if err := _RealEstateToken.contract.UnpackLog(event, "TokensUnfrozen", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTokensUnfrozen is a log parse operation binding the contract event 0x9bed35cb62ad0dba04f9d5bfee4b5bc91443e77da8a65c4c84834c51bb08b0d6.
//
// Solidity: event TokensUnfrozen(address indexed _userAddress, uint256 _amount)
func (_RealEstateToken *RealEstateTokenFilterer) ParseTokensUnfrozen(log types.Log) (*RealEstateTokenTokensUnfrozen, error) {
	event := new(RealEstateTokenTokensUnfrozen)
	if err := _RealEstateToken.contract.UnpackLog(event, "TokensUnfrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the RealEstateToken contract.
type RealEstateTokenTransferIterator struct {
	Event *RealEstateTokenTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenTransfer represents a Transfer event raised by the RealEstateToken contract.
type RealEstateTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_RealEstateToken *RealEstateTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*RealEstateTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenTransferIterator{contract: _RealEstateToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_RealEstateToken *RealEstateTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *RealEstateTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenTransfer)
				if err := _RealEstateToken.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_RealEstateToken *RealEstateTokenFilterer) ParseTransfer(log types.Log) (*RealEstateTokenTransfer, error) {
	event := new(RealEstateTokenTransfer)
	if err := _RealEstateToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the RealEstateToken contract.
type RealEstateTokenUnpausedIterator struct {
	Event *RealEstateTokenUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenUnpaused represents a Unpaused event raised by the RealEstateToken contract.
type RealEstateTokenUnpaused struct {
	UserAddress common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address _userAddress)
func (_RealEstateToken *RealEstateTokenFilterer) FilterUnpaused(opts *bind.FilterOpts) (*RealEstateTokenUnpausedIterator, error) {

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenUnpausedIterator{contract: _RealEstateToken.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address _userAddress)
func (_RealEstateToken *RealEstateTokenFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *RealEstateTokenUnpaused) (event.Subscription, error) {

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenUnpaused)
				if err := _RealEstateToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address _userAddress)
func (_RealEstateToken *RealEstateTokenFilterer) ParseUnpaused(log types.Log) (*RealEstateTokenUnpaused, error) {
	event := new(RealEstateTokenUnpaused)
	if err := _RealEstateToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenUpdatedTokenInformationIterator is returned from FilterUpdatedTokenInformation and is used to iterate over the raw logs and unpacked data for UpdatedTokenInformation events raised by the RealEstateToken contract.
type RealEstateTokenUpdatedTokenInformationIterator struct {
	Event *RealEstateTokenUpdatedTokenInformation // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenUpdatedTokenInformationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenUpdatedTokenInformation)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenUpdatedTokenInformation)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenUpdatedTokenInformationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenUpdatedTokenInformationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenUpdatedTokenInformation represents a UpdatedTokenInformation event raised by the RealEstateToken contract.
type RealEstateTokenUpdatedTokenInformation struct {
	NewName      common.Hash
	NewSymbol    common.Hash
	NewDecimals  uint8
	NewVersion   string
	NewOnchainID common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUpdatedTokenInformation is a free log retrieval operation binding the contract event 0x6a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1.
//
// Solidity: event UpdatedTokenInformation(string indexed _newName, string indexed _newSymbol, uint8 _newDecimals, string _newVersion, address indexed _newOnchainID)
func (_RealEstateToken *RealEstateTokenFilterer) FilterUpdatedTokenInformation(opts *bind.FilterOpts, _newName []string, _newSymbol []string, _newOnchainID []common.Address) (*RealEstateTokenUpdatedTokenInformationIterator, error) {

	var _newNameRule []interface{}
	for _, _newNameItem := range _newName {
		_newNameRule = append(_newNameRule, _newNameItem)
	}
	var _newSymbolRule []interface{}
	for _, _newSymbolItem := range _newSymbol {
		_newSymbolRule = append(_newSymbolRule, _newSymbolItem)
	}

	var _newOnchainIDRule []interface{}
	for _, _newOnchainIDItem := range _newOnchainID {
		_newOnchainIDRule = append(_newOnchainIDRule, _newOnchainIDItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "UpdatedTokenInformation", _newNameRule, _newSymbolRule, _newOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenUpdatedTokenInformationIterator{contract: _RealEstateToken.contract, event: "UpdatedTokenInformation", logs: logs, sub: sub}, nil
}

// WatchUpdatedTokenInformation is a free log subscription operation binding the contract event 0x6a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1.
//
// Solidity: event UpdatedTokenInformation(string indexed _newName, string indexed _newSymbol, uint8 _newDecimals, string _newVersion, address indexed _newOnchainID)
func (_RealEstateToken *RealEstateTokenFilterer) WatchUpdatedTokenInformation(opts *bind.WatchOpts, sink chan<- *RealEstateTokenUpdatedTokenInformation, _newName []string, _newSymbol []string, _newOnchainID []common.Address) (event.Subscription, error) {

	var _newNameRule []interface{}
	for _, _newNameItem := range _newName {
		_newNameRule = append(_newNameRule, _newNameItem)
	}
	var _newSymbolRule []interface{}
	for _, _newSymbolItem := range _newSymbol {
		_newSymbolRule = append(_newSymbolRule, _newSymbolItem)
	}

	var _newOnchainIDRule []interface{}
	for _, _newOnchainIDItem := range _newOnchainID {
		_newOnchainIDRule = append(_newOnchainIDRule, _newOnchainIDItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "UpdatedTokenInformation", _newNameRule, _newSymbolRule, _newOnchainIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenUpdatedTokenInformation)
				if err := _RealEstateToken.contract.UnpackLog(event, "UpdatedTokenInformation", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpdatedTokenInformation is a log parse operation binding the contract event 0x6a1105ac8148a3c319adbc369f9072573e8a11d3a3d195e067e7c40767ec54d1.
//
// Solidity: event UpdatedTokenInformation(string indexed _newName, string indexed _newSymbol, uint8 _newDecimals, string _newVersion, address indexed _newOnchainID)
func (_RealEstateToken *RealEstateTokenFilterer) ParseUpdatedTokenInformation(log types.Log) (*RealEstateTokenUpdatedTokenInformation, error) {
	event := new(RealEstateTokenUpdatedTokenInformation)
	if err := _RealEstateToken.contract.UnpackLog(event, "UpdatedTokenInformation", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenWhitelistAddedIterator is returned from FilterWhitelistAdded and is used to iterate over the raw logs and unpacked data for WhitelistAdded events raised by the RealEstateToken contract.
type RealEstateTokenWhitelistAddedIterator struct {
	Event *RealEstateTokenWhitelistAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenWhitelistAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenWhitelistAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenWhitelistAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenWhitelistAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenWhitelistAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenWhitelistAdded represents a WhitelistAdded event raised by the RealEstateToken contract.
type RealEstateTokenWhitelistAdded struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterWhitelistAdded is a free log retrieval operation binding the contract event 0x4790a4adb426ca2345bb5108f6e454eae852a7bf687544cd66a7270dff3a41d6.
//
// Solidity: event WhitelistAdded(address indexed user)
func (_RealEstateToken *RealEstateTokenFilterer) FilterWhitelistAdded(opts *bind.FilterOpts, user []common.Address) (*RealEstateTokenWhitelistAddedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "WhitelistAdded", userRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenWhitelistAddedIterator{contract: _RealEstateToken.contract, event: "WhitelistAdded", logs: logs, sub: sub}, nil
}

// WatchWhitelistAdded is a free log subscription operation binding the contract event 0x4790a4adb426ca2345bb5108f6e454eae852a7bf687544cd66a7270dff3a41d6.
//
// Solidity: event WhitelistAdded(address indexed user)
func (_RealEstateToken *RealEstateTokenFilterer) WatchWhitelistAdded(opts *bind.WatchOpts, sink chan<- *RealEstateTokenWhitelistAdded, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "WhitelistAdded", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenWhitelistAdded)
				if err := _RealEstateToken.contract.UnpackLog(event, "WhitelistAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWhitelistAdded is a log parse operation binding the contract event 0x4790a4adb426ca2345bb5108f6e454eae852a7bf687544cd66a7270dff3a41d6.
//
// Solidity: event WhitelistAdded(address indexed user)
func (_RealEstateToken *RealEstateTokenFilterer) ParseWhitelistAdded(log types.Log) (*RealEstateTokenWhitelistAdded, error) {
	event := new(RealEstateTokenWhitelistAdded)
	if err := _RealEstateToken.contract.UnpackLog(event, "WhitelistAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RealEstateTokenWhitelistRemovedIterator is returned from FilterWhitelistRemoved and is used to iterate over the raw logs and unpacked data for WhitelistRemoved events raised by the RealEstateToken contract.
type RealEstateTokenWhitelistRemovedIterator struct {
	Event *RealEstateTokenWhitelistRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RealEstateTokenWhitelistRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RealEstateTokenWhitelistRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RealEstateTokenWhitelistRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RealEstateTokenWhitelistRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RealEstateTokenWhitelistRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RealEstateTokenWhitelistRemoved represents a WhitelistRemoved event raised by the RealEstateToken contract.
type RealEstateTokenWhitelistRemoved struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterWhitelistRemoved is a free log retrieval operation binding the contract event 0xde8cf212af7ce38b2840785a2768d97ff2dbf3c21b516961cec0061e134c2a1e.
//
// Solidity: event WhitelistRemoved(address indexed user)
func (_RealEstateToken *RealEstateTokenFilterer) FilterWhitelistRemoved(opts *bind.FilterOpts, user []common.Address) (*RealEstateTokenWhitelistRemovedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RealEstateToken.contract.FilterLogs(opts, "WhitelistRemoved", userRule)
	if err != nil {
		return nil, err
	}
	return &RealEstateTokenWhitelistRemovedIterator{contract: _RealEstateToken.contract, event: "WhitelistRemoved", logs: logs, sub: sub}, nil
}

// WatchWhitelistRemoved is a free log subscription operation binding the contract event 0xde8cf212af7ce38b2840785a2768d97ff2dbf3c21b516961cec0061e134c2a1e.
//
// Solidity: event WhitelistRemoved(address indexed user)
func (_RealEstateToken *RealEstateTokenFilterer) WatchWhitelistRemoved(opts *bind.WatchOpts, sink chan<- *RealEstateTokenWhitelistRemoved, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RealEstateToken.contract.WatchLogs(opts, "WhitelistRemoved", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RealEstateTokenWhitelistRemoved)
				if err := _RealEstateToken.contract.UnpackLog(event, "WhitelistRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWhitelistRemoved is a log parse operation binding the contract event 0xde8cf212af7ce38b2840785a2768d97ff2dbf3c21b516961cec0061e134c2a1e.
//
// Solidity: event WhitelistRemoved(address indexed user)
func (_RealEstateToken *RealEstateTokenFilterer) ParseWhitelistRemoved(log types.Log) (*RealEstateTokenWhitelistRemoved, error) {
	event := new(RealEstateTokenWhitelistRemoved)
	if err := _RealEstateToken.contract.UnpackLog(event, "WhitelistRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
