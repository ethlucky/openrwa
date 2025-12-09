// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "forge-std/Test.sol";
import "../src/registry/IdentityRegistry.sol";
import "../src/compliance/RWACompliance.sol";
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
 * @title TokenFeaturesTest
 * @dev Tests for RealEstateToken with IdentityRegistry-based KYC verification
 */
contract TokenFeaturesTest is Test {
    
    RWAIdentityRegistry identityRegistry;
    RWACompliance compliance;
    RealEstateToken assetToken;
    
    address owner = address(this);
    address kycManager = address(0x1);
    address investor1 = address(0x100);
    address investor2 = address(0x200);
    address nonKYCUser = address(0x999);
    
    function setUp() public {
        // Deploy dependencies for IdentityRegistry
        ClaimTopicsRegistry topicsRegistry = new ClaimTopicsRegistry();
        topicsRegistry.init();
        
        TrustedIssuersRegistry issuersRegistry = new TrustedIssuersRegistry();
        issuersRegistry.init();
        
        IdentityRegistryStorage identityStorage = new IdentityRegistryStorage();
        identityStorage.init();
        
        // Deploy Identity Registry
        identityRegistry = new RWAIdentityRegistry();
        identityRegistry.init(address(issuersRegistry), address(topicsRegistry), address(identityStorage));
        identityStorage.bindIdentityRegistry(address(identityRegistry));
        
        identityRegistry.setKYCManager(kycManager);
        identityRegistry.addAgent(kycManager);
        
        // Deploy Compliance
        compliance = new RWACompliance();
        compliance.init();
        
        // Deploy Token
        assetToken = new RealEstateToken();
        assetToken.init(
            address(identityRegistry),
            address(compliance),
            "Test Token",
            "TEST",
            18,
            address(0),
            address(0), // No payment token needed for this test
            address(0)  // No custodian needed for this test
        );
        
        // Add Agent role to owner for token management
        assetToken.addAgent(owner);
        
        // Bind token to compliance
        assetToken.setCompliance(address(compliance));
        compliance.bindToken(address(assetToken));
        
        // Unpause token to allow transfers
        assetToken.unpause();
    }
    
    function testKYCVerification() public {
        // Initially, no one is verified
        assertFalse(identityRegistry.isVerified(investor1), "Investor1 should not be verified initially");
        
        // Add KYC verified user
        vm.prank(kycManager);
        identityRegistry.addVerifiedUser(investor1, 840, keccak256("inv1"), IIdentity(address(0x10)));
        
        assertTrue(identityRegistry.isVerified(investor1), "Investor1 should be verified after KYC");
        
        // Remove verification
        vm.prank(kycManager);
        identityRegistry.removeVerifiedUser(investor1);
        
        assertFalse(identityRegistry.isVerified(investor1), "Investor1 should not be verified after removal");
    }
    
    function testMintSuccessWithKYC() public {
        // Verify investor1
        vm.prank(kycManager);
        identityRegistry.addVerifiedUser(investor1, 840, keccak256("inv1"), IIdentity(address(0x10)));
        
        // Mint should succeed for verified user
        assetToken.mint(investor1, 1000);
        assertEq(assetToken.balanceOf(investor1), 1000);
    }
    
    function testMintFailWithoutKYC() public {
        // Do NOT verify investor1
        
        // Mint should fail for non-verified user
        vm.expectRevert("Receiver not KYC verified");
        assetToken.mint(investor1, 1000);
    }
    
    function testTransferSuccessWithBothKYC() public {
        // Verify both investors
        vm.startPrank(kycManager);
        identityRegistry.addVerifiedUser(investor1, 840, keccak256("inv1"), IIdentity(address(0x10)));
        identityRegistry.addVerifiedUser(investor2, 840, keccak256("inv2"), IIdentity(address(0x20)));
        vm.stopPrank();
        
        // Mint to investor1
        assetToken.mint(investor1, 1000);
        
        // Transfer should succeed
        vm.prank(investor1);
        assetToken.transfer(investor2, 500);
        
        assertEq(assetToken.balanceOf(investor1), 500);
        assertEq(assetToken.balanceOf(investor2), 500);
    }
    
    function testTransferFailSenderNotKYC() public {
        // Verify both, then remove sender's KYC
        vm.startPrank(kycManager);
        identityRegistry.addVerifiedUser(investor1, 840, keccak256("inv1"), IIdentity(address(0x10)));
        identityRegistry.addVerifiedUser(investor2, 840, keccak256("inv2"), IIdentity(address(0x20)));
        vm.stopPrank();
        
        // Mint to investor1 while verified
        assetToken.mint(investor1, 1000);
        
        // Remove sender's verification
        vm.prank(kycManager);
        identityRegistry.removeVerifiedUser(investor1);
        
        // Transfer should fail
        vm.prank(investor1);
        vm.expectRevert("Sender not KYC verified");
        assetToken.transfer(investor2, 500);
    }
    
    function testTransferFailReceiverNotKYC() public {
        // Only verify sender
        vm.prank(kycManager);
        identityRegistry.addVerifiedUser(investor1, 840, keccak256("inv1"), IIdentity(address(0x10)));
        
        // Mint to investor1
        assetToken.mint(investor1, 1000);
        
        // Transfer should fail - receiver not verified
        vm.prank(investor1);
        vm.expectRevert("Receiver not KYC verified");
        assetToken.transfer(investor2, 500);
    }
    
    function testBurnSuccess() public {
        // Verify investor1
        vm.prank(kycManager);
        identityRegistry.addVerifiedUser(investor1, 840, keccak256("inv1"), IIdentity(address(0x10)));
        
        // Mint
        assetToken.mint(investor1, 1000);
        
        // Remove verification (simulating KYC revoked)
        vm.prank(kycManager);
        identityRegistry.removeVerifiedUser(investor1);
        
        // Burn should still work (no KYC check for burning)
        assetToken.burn(investor1, 500);
        
        assertEq(assetToken.balanceOf(investor1), 500);
    }
    
    function testDocumentManagement() public {
        bytes32 docName = keccak256("property_deed");
        string memory docUri = "ar://abc123...";
        bytes32 docHash = keccak256("deed_content");
        
        // Set document
        assetToken.setDocument(docName, docUri, docHash);
        
        // Get document
        (string memory uri, bytes32 hash, uint256 lastModified) = assetToken.getDocument(docName);
        
        assertEq(uri, docUri);
        assertEq(hash, docHash);
        assertTrue(lastModified > 0);
    }
}
