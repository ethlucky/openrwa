// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import {Script, console} from "forge-std/Script.sol";
import "../src/compliance/modules/CountryRestrictModule.sol";
import "../src/compliance/modules/MaxBalanceModule.sol";
import "../src/compliance/RWACompliance.sol";

/**
 * @title DeployComplianceModules
 * @dev Deploy and bind compliance modules to RWACompliance contract
 * 
 * Usage:
 *   forge script script/DeployComplianceModules.s.sol --rpc-url $RPC_URL --broadcast
 * 
 * Environment Variables:
 *   COMPLIANCE_ADDRESS - Address of deployed RWACompliance contract
 */
contract DeployComplianceModules is Script {
    function run() external {
        address complianceAddress = vm.envAddress("COMPLIANCE_ADDRESS");
        require(complianceAddress != address(0), "COMPLIANCE_ADDRESS not set");

        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        
        vm.startBroadcast(deployerPrivateKey);

        // 1. Deploy CountryRestrictModule
        RWACountryRestrictModule countryModule = new RWACountryRestrictModule();
        console.log("CountryRestrictModule deployed at:", address(countryModule));
        
        // No initialization needed - our module is not upgradeable

        // 2. Deploy MaxBalanceModule
        MaxBalanceModule maxBalanceModule = new MaxBalanceModule();
        console.log("MaxBalanceModule deployed at:", address(maxBalanceModule));

        // 3. Bind modules to Compliance contract
        RWACompliance compliance = RWACompliance(complianceAddress);
        
        address[] memory modules = new address[](2);
        modules[0] = address(countryModule);
        modules[1] = address(maxBalanceModule);
        
        compliance.addModuleBatch(modules);
        console.log("Modules bound to Compliance contract");

        vm.stopBroadcast();

        // Log summary
        console.log("\n=== Deployment Summary ===");
        console.log("Compliance Address:", complianceAddress);
        console.log("CountryRestrictModule:", address(countryModule));
        console.log("MaxBalanceModule:", address(maxBalanceModule));
    }
}
