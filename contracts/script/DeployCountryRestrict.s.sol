// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "forge-std/Script.sol";
import "../src/compliance/modules/CountryRestrictModule.sol";
import "../src/compliance/RWACompliance.sol";

/**
 * @title DeployCountryRestrict
 * @dev Deploy and bind CountryRestrictModule to existing RWACompliance
 */
contract DeployCountryRestrict is Script {
    
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        address deployer = vm.addr(deployerPrivateKey);
        
        // Read compliance address from deployments
        string memory json = vm.readFile("deployments/latest.json");
        address complianceAddr = vm.parseJsonAddress(json, ".compliance");
        
        console.log("Deployer:", deployer);
        console.log("Compliance address:", complianceAddr);
        
        vm.startBroadcast(deployerPrivateKey);
        
        // 1. Deploy CountryRestrictModule
        RWACountryRestrictModule countryRestrictModule = new RWACountryRestrictModule();
        console.log("CountryRestrictModule deployed:", address(countryRestrictModule));
        
        // 2. Add to compliance
        RWACompliance compliance = RWACompliance(complianceAddr);
        address[] memory modules = new address[](1);
        modules[0] = address(countryRestrictModule);
        compliance.addModuleBatch(modules);
        console.log("CountryRestrictModule bound to Compliance");
        
        vm.stopBroadcast();
        
        // Update deployments file
        string memory updatedJson = string(abi.encodePacked(
            '{\n',
            '  "claimTopicsRegistry": "', vm.parseJsonString(json, ".claimTopicsRegistry"), '",\n',
            '  "trustedIssuersRegistry": "', vm.parseJsonString(json, ".trustedIssuersRegistry"), '",\n',
            '  "identityRegistryStorage": "', vm.parseJsonString(json, ".identityRegistryStorage"), '",\n',
            '  "identityRegistry": "', vm.parseJsonString(json, ".identityRegistry"), '",\n',
            '  "compliance": "', vm.parseJsonString(json, ".compliance"), '",\n',
            '  "countryModule": "', vm.parseJsonString(json, ".countryModule"), '",\n',
            '  "countryRestrictModule": "', vm.toString(address(countryRestrictModule)), '",\n',
            '  "maxBalanceModule": "', vm.parseJsonString(json, ".maxBalanceModule"), '",\n',
            '  "assetFactory": "', vm.parseJsonString(json, ".assetFactory"), '",\n',
            '  "priceOracle": "', vm.parseJsonString(json, ".priceOracle"), '",\n',
            '  "dividendDistributor": "', vm.parseJsonString(json, ".dividendDistributor"), '",\n',
            '  "usdt": "', vm.parseJsonString(json, ".usdt"), '"\n',
            '}'
        ));
        
        vm.writeFile("deployments/latest.json", updatedJson);
        console.log("\ndeployments/latest.json updated with countryRestrictModule");
    }
}
