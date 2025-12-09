// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "T-REX/compliance/modular/ModularCompliance.sol";

/**
 * @title RWACompliance
 * @dev Enhanced Modular Compliance with batch operations and convenience methods.
 */
contract RWACompliance is ModularCompliance {
    
    /**
     * @dev Add multiple compliance modules at once
     * @param _modules Array of module addresses to add
     */
    /**
     * @dev Add multiple compliance modules at once
     * @param _modulesList Array of module addresses to add
     */
    function addModuleBatch(address[] calldata _modulesList) external onlyOwner {
        for (uint256 i = 0; i < _modulesList.length; i++) {
            address _module = _modulesList[i];
            require(_module != address(0), "invalid argument - zero address");
            require(!_moduleBound[_module], "module already bound");
            require(_modules.length <= 24, "cannot add more than 25 modules");
            
            IModule module = IModule(_module);
            if (!module.isPlugAndPlay()) {
                require(module.canComplianceBind(address(this)), "compliance is not suitable for binding to the module");
            }

            module.bindCompliance(address(this));
            _modules.push(_module);
            _moduleBound[_module] = true;
            emit ModuleAdded(_module);
        }
    }
    
    /**
     * @dev Remove multiple compliance modules at once
     * @param _modulesList Array of module addresses to remove
     */
    function removeModuleBatch(address[] calldata _modulesList) external onlyOwner {
        for (uint256 k = 0; k < _modulesList.length; k++) {
            address _module = _modulesList[k];
            require(_module != address(0), "invalid argument - zero address");
            require(_moduleBound[_module], "module not bound");
            
            uint256 length = _modules.length;
            for (uint256 i = 0; i < length; i++) {
                if (_modules[i] == _module) {
                    IModule(_module).unbindCompliance(address(this));
                    _modules[i] = _modules[length - 1];
                    _modules.pop();
                    _moduleBound[_module] = false;
                    emit ModuleRemoved(_module);
                    break;
                }
            }
        }
    }
    
    /**
     * @dev Public function to check if a transfer is compliant
     *      Useful for frontend validation before submitting transaction
     */
    function canTransferPublic(
        address _from,
        address _to,
        uint256 _value
    ) external view returns (bool) {
        return this.canTransfer(_from, _to, _value);
    }

    // ============================================================
    // CONVENIENCE FUNCTIONS FOR DIRECT MODULE CALLS
    // These allow admin to call module functions without manual calldata construction
    // ============================================================

    /**
     * @dev Restrict a single country via CountryRestrictModule
     * @param _module Address of CountryRestrictModule
     * @param _country ISO 3166-1 numeric country code
     */
    function restrictCountry(address _module, uint16 _country) external onlyOwner {
        require(_moduleBound[_module], "Module not bound");
        (bool success, ) = _module.call(
            abi.encodeWithSignature("addCountryRestriction(uint16)", _country)
        );
        require(success, "Module call failed");
    }

    /**
     * @dev Batch restrict multiple countries
     * @param _module Address of CountryRestrictModule
     * @param _countries Array of ISO 3166-1 numeric country codes
     */
    function batchRestrictCountries(address _module, uint16[] calldata _countries) external onlyOwner {
        require(_moduleBound[_module], "Module not bound");
        (bool success, ) = _module.call(
            abi.encodeWithSignature("batchRestrictCountries(uint16[])", _countries)
        );
        require(success, "Module call failed");
    }

    /**
     * @dev Remove country restriction
     * @param _module Address of CountryRestrictModule
     * @param _country ISO 3166-1 numeric country code
     */
    function unrestrictCountry(address _module, uint16 _country) external onlyOwner {
        require(_moduleBound[_module], "Module not bound");
        (bool success, ) = _module.call(
            abi.encodeWithSignature("removeCountryRestriction(uint16)", _country)
        );
        require(success, "Module call failed");
    }

    /**
     * @dev Batch unrestrict multiple countries
     * @param _module Address of CountryRestrictModule
     * @param _countries Array of ISO 3166-1 numeric country codes
     */
    function batchUnrestrictCountries(address _module, uint16[] calldata _countries) external onlyOwner {
        require(_moduleBound[_module], "Module not bound");
        (bool success, ) = _module.call(
            abi.encodeWithSignature("batchUnrestrictCountries(uint16[])", _countries)
        );
        require(success, "Module call failed");
    }

    /**
     * @dev Set maximum balance limit via MaxBalanceModule
     * @param _module Address of MaxBalanceModule
     * @param _maxBalance Maximum tokens any single address can hold
     */
    function setMaxBalance(address _module, uint256 _maxBalance) external onlyOwner {
        require(_moduleBound[_module], "Module not bound");
        (bool success, ) = _module.call(
            abi.encodeWithSignature("setMaxBalance(uint256)", _maxBalance)
        );
        require(success, "Module call failed");
    }
}
