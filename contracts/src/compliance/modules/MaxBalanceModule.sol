// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "T-REX/compliance/modular/modules/AbstractModule.sol";
import "T-REX/compliance/modular/IModularCompliance.sol";
import "@openzeppelin/contracts/token/ERC20/IERC20.sol";

/**
 * @title MaxBalanceModule
 * @dev Compliance module that restricts maximum token balance per investor.
 *      Prevents single investor from acquiring too much ownership (anti-takeover).
 */
contract MaxBalanceModule is AbstractModule {
    
    // Mapping: token address => maximum balance allowed per investor
    mapping(address => uint256) public maxBalance;
    
    event MaxBalanceSet(address indexed token, uint256 maxBalance);
    
    /**
     * @dev Set maximum balance for a token
     * @param _maxBalance Maximum tokens any single address can hold
     */
    function setMaxBalance(uint256 _maxBalance) external onlyComplianceCall {
        address token = msg.sender;
        maxBalance[token] = _maxBalance;
        emit MaxBalanceSet(token, _maxBalance);
    }
    
    /**
     * @dev Check if transfer complies with max balance rule
     * @param _to Recipient address
     * @param _value Transfer amount
     * @param _compliance Compliance contract address
     * @return bool True if compliant
     */
    function moduleCheck(
        address /* _from */,
        address _to,
        uint256 _value,
        address _compliance
    ) external view override returns (bool) {
        address token = IModularCompliance(_compliance).getTokenBound();
        
        uint256 max = maxBalance[token];
        if (max == 0) {
            // No limit set
            return true;
        }
        
        // Check if recipient's new balance would exceed limit
        uint256 currentBalance = IERC20(token).balanceOf(_to);
        return (currentBalance + _value) <= max;
    }
    
    /**
     * @dev Return module name
     */
    /**
     * @dev Return module name
     */
    function name() external pure returns (string memory) {
        return "MaxBalanceModule";
    }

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
