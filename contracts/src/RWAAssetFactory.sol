// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "./token/RealEstateToken.sol";
import "T-REX/registry/interface/IIdentityRegistry.sol";
import "T-REX/compliance/modular/IModularCompliance.sol";

contract RWAAssetFactory {
    event AssetDeployed(
        address indexed tokenAddress, 
        string name, 
        string symbol, 
        address indexed owner,
        uint256 timestamp
    );

    address public identityRegistry;
    address public compliance;

    constructor(address _identityRegistry, address _compliance) {
        identityRegistry = _identityRegistry;
        compliance = _compliance;
    }

    function deployAsset(
        string memory _name,
        string memory _symbol,
        uint8 _decimals,
        address _owner
    ) external returns (address) {
        RealEstateToken newToken = new RealEstateToken();
        
        // Initialize the token
        newToken.init(
            identityRegistry,
            compliance,
            _name,
            _symbol,
            _decimals,
            address(0), // onchainID
            address(0), // paymentToken (not set by factory)
            address(0)  // custodian (not set by factory)
        );

        // Transfer ownership to the specified owner (Issuer)
        newToken.transferOwnership(_owner);
        
        emit AssetDeployed(address(newToken), _name, _symbol, _owner, block.timestamp);
        return address(newToken);
    }
}
