// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "T-REX/registry/implementation/IdentityRegistry.sol";
import "@onchain-id/solidity/contracts/interface/IIdentity.sol";

/**
 * @title RWAIdentityRegistry
 * @dev Enhanced Identity Registry for RWA platform with simplified backend integration.
 *      Wraps T-REX IdentityRegistry with convenience methods for KYC management.
 */
contract RWAIdentityRegistry is IdentityRegistry {
    
    // Topic ID for "KYC Verified" claim (standard: 1)
    uint256 public constant KYC_VERIFIED_TOPIC = 1;
    
    // Mapping: user address => country code (ISO 3166-1 numeric)
    mapping(address => uint16) public userCountry;
    
    // Mapping: user address => identity hash (off-chain KYC document hash)
    mapping(address => bytes32) public identityHash;
    
    // Role for backend service to add/remove verified users
    address public kycManager;
    
    event UserVerified(address indexed user, uint16 country, bytes32 identityHash);
    event UserRemoved(address indexed user);
    event KYCManagerUpdated(address indexed oldManager, address indexed newManager);
    
    modifier onlyKYCManager() {
        require(msg.sender == kycManager || msg.sender == owner(), "Only KYC Manager");
        _;
    }
    
    /**
     * @dev Set the KYC Manager address (usually the backend service wallet)
     */
    function setKYCManager(address _kycManager) external onlyOwner {
        emit KYCManagerUpdated(kycManager, _kycManager);
        kycManager = _kycManager;
    }
    
    /**
     * @dev Add a verified user to the registry.
     *      Called by backend after Sumsub KYC approval.
     * @param _user User's wallet address
     * @param _country User's country code (ISO 3166-1 numeric, e.g., 840 for USA)
     * @param _identityHash Hash of user's KYC documents (for audit trail)
     * @param _identity ONCHAINID address for the user (can be zero address for MVP)
     */
    function addVerifiedUser(
        address _user,
        uint16 _country,
        bytes32 _identityHash,
        IIdentity _identity
    ) external onlyKYCManager {
        // Store country and identity hash
        userCountry[_user] = _country;
        identityHash[_user] = _identityHash;
        
        // Register identity in T-REX registry
        registerIdentity(_user, _identity, _country);
        
        emit UserVerified(_user, _country, _identityHash);
    }
    
    /**
     * @dev Remove a user from the registry (KYC expired or blacklisted)
     */
    function removeVerifiedUser(address _userAddress) external onlyKYCManager {
        // Delete identity from T-REX registry using manual logic since super.deleteIdentity is external
        IIdentity oldIdentity = identity(_userAddress);
        _tokenIdentityStorage.removeIdentityFromStorage(_userAddress);
        emit IdentityRemoved(_userAddress, oldIdentity);
        
        // Clear stored data
        delete userCountry[_userAddress];
        delete identityHash[_userAddress];
        
        emit UserRemoved(_userAddress);
    }
    
    /**
     * @dev Check if a user is verified (has valid KYC)
     * @return bool True if user is verified
     */
    function isUserVerified(address _user) external view returns (bool) {
        return this.isVerified(_user);
    }
    
    /**
     * @dev Get user's verification details
     * @return country User's country code
     * @return hash Identity document hash
     * @return verified Whether user is verified
     */
    function getUserDetails(address _user) external view returns (
        uint16 country,
        bytes32 hash,
        bool verified
    ) {
        return (
            userCountry[_user],
            identityHash[_user],
            this.isVerified(_user)
        );
    }
}
