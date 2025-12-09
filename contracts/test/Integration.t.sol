// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "forge-std/Test.sol";
import "../src/registry/IdentityRegistry.sol";
import "../src/compliance/RWACompliance.sol";
import "../src/compliance/modules/CountryRestrictModule.sol";
import "../src/compliance/modules/MaxBalanceModule.sol";
import "../src/RWAAssetFactory.sol";
import "../src/token/RealEstateToken.sol";
import "../src/RWAPriceOracle.sol";
import "../src/dividend/DividendDistributor.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "../lib/T-REX/contracts/registry/implementation/ClaimTopicsRegistry.sol";
import "../lib/T-REX/contracts/registry/implementation/TrustedIssuersRegistry.sol";
import "../lib/T-REX/contracts/registry/implementation/IdentityRegistryStorage.sol";

/**
 * @title RWAIntegrationTest
 * @dev End-to-end integration test for the RWA platform
 */
contract RWAIntegrationTest is Test {
    
    RWAIdentityRegistry identityRegistry;
    RWACompliance compliance;
    RWACountryRestrictModule countryRestrictModule;
    MaxBalanceModule maxBalanceModule;
    RWAAssetFactory factory;
    RWAPriceOracle oracle;
    RWADividendMerkle dividend;
    MockUSDT usdt;
    
    address owner = address(this);
    address kycManager = address(0x1);
    address investor1 = address(0x100);
    address investor2 = address(0x200);
    address nonKYCUser = address(0x999);
    
    RealEstateToken assetToken;
    
    function setUp() public {
        // Deploy dependencies for IdentityRegistry
        ClaimTopicsRegistry topicsRegistry = new ClaimTopicsRegistry();
        topicsRegistry.init();
        
        TrustedIssuersRegistry issuersRegistry = new TrustedIssuersRegistry();
        issuersRegistry.init();
        
        IdentityRegistryStorage identityStorage = new IdentityRegistryStorage();
        identityStorage.init();
        
        // Deploy all contracts
        identityRegistry = new RWAIdentityRegistry();
        identityRegistry.init(address(issuersRegistry), address(topicsRegistry), address(identityStorage));
        
        // Bind storage to registry
        identityStorage.bindIdentityRegistry(address(identityRegistry));
        
        identityRegistry.setKYCManager(kycManager);
        identityRegistry.addAgent(kycManager);
        
        countryRestrictModule = new RWACountryRestrictModule();
        maxBalanceModule = new MaxBalanceModule();
        
        compliance = new RWACompliance();
        compliance.init();
        
        address[] memory modules = new address[](2);
        modules[0] = address(countryRestrictModule);
        modules[1] = address(maxBalanceModule);
        compliance.addModuleBatch(modules);
        
        factory = new RWAAssetFactory(
            address(identityRegistry),
            address(compliance)
        );
        
        oracle = new RWAPriceOracle();
        
        usdt = new MockUSDT();
        dividend = new RWADividendMerkle(address(usdt));
    }
    
    function test_EndToEndFlow() public {
        console.log("\n=== RWA Platform Integration Test ===\n");
        
        // 1. Add verified users (KYC)
        console.log("1. Adding verified users...");
        vm.prank(kycManager);
        identityRegistry.addVerifiedUser(
            investor1,
            840, // USA
            keccak256("investor1_kyc_hash"),
            IIdentity(address(0)) // Minimal identity for MVP
        );
        
        vm.prank(kycManager);
        identityRegistry.addVerifiedUser(
            investor2,
            156, // China
            keccak256("investor2_kyc_hash"),
            IIdentity(address(0))
        );
        
        assertTrue(identityRegistry.isVerified(investor1), "Investor1 should be verified");
        assertTrue(identityRegistry.isVerified(investor2), "Investor2 should be verified");
        assertFalse(identityRegistry.isVerified(nonKYCUser), "Non-KYC user should not be verified");
        
        // 2. Deploy asset token via factory
        console.log("2. Deploying asset token...");
        address tokenAddress = factory.deployAsset(
            "Miami Beach Villa Token",
            "MIAMI",
            18,
            owner
        );
        assetToken = RealEstateToken(tokenAddress);
        
        assertEq(assetToken.name(), "Miami Beach Villa Token");
        assertEq(assetToken.owner(), owner);
        
        // 3. Configure compliance for this token
        console.log("3. Configuring compliance...");
        vm.prank(owner);
        assetToken.setIdentityRegistry(address(identityRegistry));
        
        vm.prank(owner);
        assetToken.setCompliance(address(compliance));
        
        // Bind token to compliance
        compliance.bindToken(address(assetToken));
        
        // Restrict China (156) - blacklist approach
        vm.prank(address(compliance));
        countryRestrictModule.addCountryRestriction(156); // China blocked
        
        // Set max balance (50% ownership limit)
        uint256 totalSupply = 1000000 * 10**18;
        uint256 maxPerInvestor = totalSupply / 2;
        vm.prank(address(compliance));
        maxBalanceModule.setMaxBalance(maxPerInvestor);
        
        // 4. Mint tokens to verified investors
        console.log("4. Minting tokens...");
        vm.prank(owner);
        assetToken.mint(investor1, 400000 * 10**18); // 40%
        
        assertEq(assetToken.balanceOf(investor1), 400000 * 10**18);
        
        // 5. Test transfer between compliant users
        console.log("5. Testing compliant transfer...");
        vm.prank(investor1);
        assetToken.transfer(investor2, 100000 * 10**18);
        
        assertEq(assetToken.balanceOf(investor1), 300000 * 10**18);
        assertEq(assetToken.balanceOf(investor2), 100000 * 10**18);
        
        // 6. Test blocked transfer (non-KYC user)
        console.log("6. Testing blocked transfer to non-KYC user...");
        vm.prank(investor1);
        vm.expectRevert();
        assetToken.transfer(nonKYCUser, 10000 * 10**18);
        
        // 7. Test blocked transfer (country restriction)
        console.log("7. Testing country restriction...");
        // investor2 is from China (156), not in allowed list
        vm.prank(investor1);
        vm.expectRevert(); // Should fail because investor2 is not from allowed country
        assetToken.transfer(investor2, 10000 * 10**18);
        
        // 8. Update NAV
        console.log("8. Updating NAV...");
        uint256 navPrice = 1.1 * 10**18; // $1.10 per token
        oracle.updatePrice(address(assetToken), navPrice);
        
        assertEq(oracle.getPrice(address(assetToken)), navPrice);
        
        // 9. Distribute dividend
        console.log("9. Distributing dividend...");
        uint256 totalDividend = 50000 * 10**6; // 50k USDT (6 decimals)
        usdt.mint(owner, totalDividend);
        usdt.approve(address(dividend), totalDividend);
        
        // Create Merkle tree (simplified for test)
        bytes32 merkleRoot = keccak256("mock_merkle_root");
        dividend.createDistribution(
            address(assetToken),
            totalDividend,
            merkleRoot,
            "ipfs://Qm..."
        );
        
        // 10. Test forced transfer (recovery scenario)
        console.log("10. Testing forced transfer...");
        vm.prank(owner);
        assetToken.forcedTransfer(investor1, investor2, 50000 * 10**18);
        
        assertEq(assetToken.balanceOf(investor1), 250000 * 10**18);
        assertEq(assetToken.balanceOf(investor2), 150000 * 10**18);
        
        // 11. Test document management
        console.log("11. Testing document management...");
        vm.prank(owner);
        assetToken.setDocument(
            keccak256("property_deed"),
            "ar://abc123...",
            keccak256("deed_content")
        );
        
        console.log("\n=== All Tests Passed! ===\n");
    }
}

contract MockUSDT is ERC20 {
    constructor() ERC20("Mock USDT", "USDT") {}
    
    function decimals() public pure override returns (uint8) {
        return 6;
    }
    
    function mint(address to, uint256 amount) external {
        _mint(to, amount);
    }
}
