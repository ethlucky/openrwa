// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "forge-std/Script.sol";
import "../src/registry/IdentityRegistry.sol";
import "../src/compliance/RWACompliance.sol";
import "../src/compliance/modules/CountryRestrictModule.sol";
import "../src/compliance/modules/MaxBalanceModule.sol";
import "../src/RWAAssetFactory.sol";
import "../src/RWAPriceOracle.sol";
import "../src/dividend/DividendDistributor.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "T-REX/registry/implementation/ClaimTopicsRegistry.sol";
import "T-REX/registry/implementation/TrustedIssuersRegistry.sol";
import "T-REX/registry/implementation/IdentityRegistryStorage.sol";

/**
 * @title DeployRWA
 * @dev Comprehensive deployment script for all RWA platform contracts
 */
contract DeployRWA is Script {
    
    // Deployed contract addresses (will be logged)
    RWAIdentityRegistry public identityRegistry;
    ClaimTopicsRegistry public claimTopicsRegistry;
    TrustedIssuersRegistry public trustedIssuersRegistry;
    IdentityRegistryStorage public identityRegistryStorage;
    RWACompliance public compliance;
    RWACountryRestrictModule public countryRestrictModule;
    MaxBalanceModule public maxBalanceModule;
    RWAAssetFactory public factory;
    RWAPriceOracle public oracle;
    RWADividendMerkle public dividend;
    
    // Mock USDT for testing (on testnet)
    address public usdtAddress;
    
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        address deployer = vm.addr(deployerPrivateKey);
        
        console.log("Deploying RWA Platform...");
        console.log("Deployer:", deployer);
        
        vm.startBroadcast(deployerPrivateKey);
        
        // 1. Deploy Identity Registry Dependencies
        console.log("\n1. Deploying Identity Registry Dependencies...");
        
        claimTopicsRegistry = new ClaimTopicsRegistry();
        claimTopicsRegistry.init();
        console.log("ClaimTopicsRegistry:", address(claimTopicsRegistry));

        trustedIssuersRegistry = new TrustedIssuersRegistry();
        trustedIssuersRegistry.init();
        console.log("TrustedIssuersRegistry:", address(trustedIssuersRegistry));

        identityRegistryStorage = new IdentityRegistryStorage();
        identityRegistryStorage.init();
        console.log("IdentityRegistryStorage:", address(identityRegistryStorage));

        // 2. Deploy Identity Registry
        console.log("\n2. Deploying Identity Registry...");
        identityRegistry = new RWAIdentityRegistry();
        identityRegistry.init(
            address(trustedIssuersRegistry),
            address(claimTopicsRegistry),
            address(identityRegistryStorage)
        );
        identityRegistry.setKYCManager(deployer); // Set deployer as KYC manager for testing
        
        // Bind Registry to Storage
        identityRegistryStorage.bindIdentityRegistry(address(identityRegistry));
        console.log("IdentityRegistry:", address(identityRegistry));
        
        // 3. Deploy Compliance Modules
        console.log("\n3. Deploying Compliance Modules...");
        countryRestrictModule = new RWACountryRestrictModule();
        console.log("CountryRestrictModule:", address(countryRestrictModule));
        
        maxBalanceModule = new MaxBalanceModule();
        console.log("MaxBalanceModule:", address(maxBalanceModule));
        
        // 4. Deploy Modular Compliance
        console.log("\n4. Deploying Modular Compliance...");
        compliance = new RWACompliance();
        compliance.init();
        console.log("Compliance:", address(compliance));
        
        // Add modules to compliance
        address[] memory modules = new address[](2);
        modules[0] = address(countryRestrictModule);
        modules[1] = address(maxBalanceModule);
        compliance.addModuleBatch(modules);
        console.log("Modules added to Compliance");
        
        // 5. Deploy Asset Factory
        console.log("\n5. Deploying Asset Factory...");
        factory = new RWAAssetFactory(
            address(identityRegistry),
            address(compliance)
        );
        console.log("AssetFactory:", address(factory));
        
        // 6. Deploy Price Oracle
        console.log("\n6. Deploying Price Oracle...");
        oracle = new RWAPriceOracle();
        console.log("PriceOracle:", address(oracle));
        
        // 7. Deploy or use existing USDT
        console.log("\n7. Setting up Payment Token...");
        // For testnet, deploy a mock USDT
        // For mainnet, use the actual USDT address
        if (block.chainid == 1 || block.chainid == 137) {
            // Mainnet/Polygon - use real USDT
            usdtAddress = 0xdAC17F958D2ee523a2206206994597C13D831ec7; // Ethereum USDT
            console.log("Using existing USDT:", usdtAddress);
        } else {
            // Testnet - deploy mock
            MockUSDT mockUsdt = new MockUSDT();
            usdtAddress = address(mockUsdt);
            console.log("Deployed Mock USDT:", usdtAddress);
        }
        
        // 8. Deploy Dividend Distributor
        console.log("\n8. Deploying Dividend Distributor...");
        dividend = new RWADividendMerkle(usdtAddress);
        console.log("DividendDistributor:", address(dividend));
        
        vm.stopBroadcast();
        
        // Print summary
        console.log("\n=== Deployment Summary ===");
        console.log("ClaimTopicsRegistry:", address(claimTopicsRegistry));
        console.log("TrustedIssuersRegistry:", address(trustedIssuersRegistry));
        console.log("IdentityRegistryStorage:", address(identityRegistryStorage));
        console.log("IdentityRegistry:", address(identityRegistry));
        console.log("Compliance:", address(compliance));
        console.log("CountryRestrictModule:", address(countryRestrictModule));
        console.log("MaxBalanceModule:", address(maxBalanceModule));
        console.log("AssetFactory:", address(factory));
        console.log("PriceOracle:", address(oracle));
        console.log("DividendDistributor:", address(dividend));
        console.log("PaymentToken (USDT):", usdtAddress);
        
        // Save addresses to file for frontend/backend
        string memory json = string(abi.encodePacked(
            '{\n',
            '  "claimTopicsRegistry": "', vm.toString(address(claimTopicsRegistry)), '",\n',
            '  "trustedIssuersRegistry": "', vm.toString(address(trustedIssuersRegistry)), '",\n',
            '  "identityRegistryStorage": "', vm.toString(address(identityRegistryStorage)), '",\n',
            '  "identityRegistry": "', vm.toString(address(identityRegistry)), '",\n',
            '  "compliance": "', vm.toString(address(compliance)), '",\n',
            '  "countryRestrictModule": "', vm.toString(address(countryRestrictModule)), '",\n',
            '  "maxBalanceModule": "', vm.toString(address(maxBalanceModule)), '",\n',
            '  "assetFactory": "', vm.toString(address(factory)), '",\n',
            '  "priceOracle": "', vm.toString(address(oracle)), '",\n',
            '  "dividendDistributor": "', vm.toString(address(dividend)), '",\n',
            '  "usdt": "', vm.toString(usdtAddress), '"\n',
            '}'
        ));
        
        vm.writeFile("deployments/latest.json", json);
        console.log("\nAddresses saved to deployments/latest.json");
    }
}

/**
 * @dev Mock USDT for testing
 */
contract MockUSDT is ERC20 {
    constructor() ERC20("Mock USDT", "USDT") {
        _mint(msg.sender, 1000000 * 10**6); // 1M USDT (6 decimals)
    }
    
    function decimals() public pure override returns (uint8) {
        return 6;
    }
    
    function mint(address to, uint256 amount) external {
        _mint(to, amount);
    }
}
