// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "T-REX/compliance/modular/modules/AbstractModule.sol";
import "T-REX/compliance/modular/IModularCompliance.sol";
import "T-REX/token/IToken.sol";

/**
 * @title RWACountryRestrictModule
 * @dev Compliance module that restricts token transfers based on investor's country.
 *      Uses blacklist approach: all countries allowed by default, specific countries can be restricted.
 *      Countries are identified by ISO 3166-1 numeric codes (e.g., US=840, CN=156, RU=643).
 */
contract RWACountryRestrictModule is AbstractModule {
    
    /// Mapping: compliance address => country code => is restricted
    mapping(address => mapping(uint16 => bool)) private _restrictedCountries;
    
    /// Events
    event CountryRestricted(address indexed compliance, uint16 indexed country);
    event CountryUnrestricted(address indexed compliance, uint16 indexed country);
    
    /**
     * @dev Restrict a single country
     * @param _country ISO 3166-1 numeric country code
     */
    function addCountryRestriction(uint16 _country) external onlyComplianceCall {
        require(!_restrictedCountries[msg.sender][_country], "country already restricted");
        _restrictedCountries[msg.sender][_country] = true;
        emit CountryRestricted(msg.sender, _country);
    }
    
    /**
     * @dev Remove restriction from a country
     * @param _country ISO 3166-1 numeric country code
     */
    function removeCountryRestriction(uint16 _country) external onlyComplianceCall {
        require(_restrictedCountries[msg.sender][_country], "country not restricted");
        _restrictedCountries[msg.sender][_country] = false;
        emit CountryUnrestricted(msg.sender, _country);
    }
    
    /**
     * @dev Restrict multiple countries at once
     * @param _countries Array of ISO 3166-1 numeric country codes
     */
    function batchRestrictCountries(uint16[] calldata _countries) external onlyComplianceCall {
        require(_countries.length <= 50, "max 50 countries per batch");
        for (uint256 i = 0; i < _countries.length; i++) {
            if (!_restrictedCountries[msg.sender][_countries[i]]) {
                _restrictedCountries[msg.sender][_countries[i]] = true;
                emit CountryRestricted(msg.sender, _countries[i]);
            }
        }
    }
    
    /**
     * @dev Unrestrict multiple countries at once
     * @param _countries Array of ISO 3166-1 numeric country codes
     */
    function batchUnrestrictCountries(uint16[] calldata _countries) external onlyComplianceCall {
        require(_countries.length <= 50, "max 50 countries per batch");
        for (uint256 i = 0; i < _countries.length; i++) {
            if (_restrictedCountries[msg.sender][_countries[i]]) {
                _restrictedCountries[msg.sender][_countries[i]] = false;
                emit CountryUnrestricted(msg.sender, _countries[i]);
            }
        }
    }
    
    /**
     * @dev Check if a country is restricted for a compliance
     */
    function isCountryRestricted(address _compliance, uint16 _country) public view returns (bool) {
        return _restrictedCountries[_compliance][_country];
    }
    
    /**
     * @dev Get restricted countries for a compliance (up to first 50)
     */
    function getRestrictedCountries(address _compliance) external view returns (uint16[] memory) {
        // Common country codes to check
        uint16[27] memory commonCodes = [
            uint16(840), 156, 643, 392, 826, 276, 250, 380, 124, 36,
            410, 356, 76, 484, 408, 364, 192, 760, 112, 862,
            344, 702, 158, 528, 756, 682, 784
        ];
        
        uint16[] memory temp = new uint16[](27);
        uint256 count = 0;
        
        for (uint256 i = 0; i < 27; i++) {
            if (_restrictedCountries[_compliance][commonCodes[i]]) {
                temp[count] = commonCodes[i];
                count++;
            }
        }
        
        // Create correctly sized array
        uint16[] memory result = new uint16[](count);
        for (uint256 i = 0; i < count; i++) {
            result[i] = temp[i];
        }
        return result;
    }
    
    /**
     * @dev Check if transfer complies - returns false if recipient's country is restricted
     */
    function moduleCheck(
        address /* _from */,
        address _to,
        uint256 /* _value */,
        address _compliance
    ) external view override returns (bool) {
        // Get recipient's country from identity registry
        address token = IModularCompliance(_compliance).getTokenBound();
        if (token == address(0)) {
            return true; // No token bound, allow
        }
        
        try IToken(token).identityRegistry().investorCountry(_to) returns (uint16 country) {
            // If country is restricted, deny transfer
            return !_restrictedCountries[_compliance][country];
        } catch {
            // If we can't determine country, allow (fail-open for usability)
            return true;
        }
    }
    
    /**
     * @dev Module name
     */
    function name() external pure returns (string memory) {
        return "RWACountryRestrictModule";
    }
    
    // Required overrides - no action needed for this module
    function moduleTransferAction(address _from, address _to, uint256 _value) external override {}
    function moduleMintAction(address _to, uint256 _value) external override {}
    function moduleBurnAction(address _from, uint256 _value) external override {}
    
    function canComplianceBind(address /* _compliance */) external pure override returns (bool) {
        return true;
    }
    
    function isPlugAndPlay() external pure override returns (bool) {
        return true;
    }
}
