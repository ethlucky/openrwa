// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "T-REX/token/Token.sol";
import "@openzeppelin/contracts/token/ERC20/IERC20.sol";

/**
 * @title RealEstateToken
 * @dev ERC-3643 compliant real estate token.
 *      - Uses IdentityRegistry for KYC verification (no internal whitelist)
 *      - Uses RWAEscrow for investment (no internal invest function)
 *      - Uses ModularCompliance for transfer restrictions
 */
contract RealEstateToken is Token {
    // Inherits standard ERC-3643 implementation from T-REX Token.sol
    // Includes:
    // - mint(address to, uint256 amount) [Agent/Owner only]
    // - burn(address user, uint256 amount) [Agent/Owner only]
    // - forcedTransfer(address from, address to, uint256 amount) [Agent/Owner only]
    // - pause() / unpause() [Agent/Owner only]
    
    struct Document {
        bytes32 docHash;
        uint256 lastModified;
        string uri;
    }

    mapping(bytes32 => Document) internal _documents;

    // Events for The Graph indexing
    event DocumentUpdated(bytes32 indexed name, string uri, bytes32 contentHash, uint256 timestamp);
    event SaleFinalized(address indexed custodian, uint256 totalRaised, uint256 timestamp);
    event FeeWithdrawn(address indexed recipient, uint256 amount, uint256 timestamp);

    // Payment & Settlement
    IERC20 public paymentToken;
    address public custodian;

    /**
     * @dev Set document metadata (on-chain storage)
     */
    function setDocument(bytes32 _name, string calldata _uri, bytes32 _documentHash) public onlyAgent {
        _documents[_name] = Document(_documentHash, block.timestamp, _uri);
        emit DocumentUpdated(_name, _uri, _documentHash, block.timestamp);
    }

    /**
     * @dev Get document metadata
     */
    function getDocument(bytes32 _name) external view returns (string memory uri, bytes32 docHash, uint256 lastModified) {
        Document memory doc = _documents[_name];
        return (doc.uri, doc.docHash, doc.lastModified);
    }

    /**
     * @dev Initialize the token
     * @param _identityRegistry Identity Registry address
     * @param _compliance Compliance address
     * @param _name Token Name
     * @param _symbol Token Symbol
     * @param _decimals Token Decimals
     * @param _onchainID OnchainID address
     * @param _paymentToken Payment Token address (e.g. USDT)
     * @param _custodian Custodian Wallet address
     */
    function init(
        address _identityRegistry,
        address _compliance,
        string memory _name,
        string memory _symbol,
        uint8 _decimals,
        address _onchainID,
        address _paymentToken,
        address _custodian
    ) public {
        // Call parent init
        super.init(_identityRegistry, _compliance, _name, _symbol, _decimals, _onchainID);
        
        paymentToken = IERC20(_paymentToken);
        custodian = _custodian;
    }

    /**
     * @dev Finalize the sale and transfer funds to Custodian
     * Only callable by Admin/Owner
     * @param amount Amount of payment tokens to transfer
     */
    function finalizeSale(uint256 amount) external onlyOwner {
        require(custodian != address(0), "Custodian not set");
        require(amount > 0, "Amount must be greater than 0");
        
        uint256 balance = paymentToken.balanceOf(address(this));
        require(balance >= amount, "Insufficient funds to settle");

        require(paymentToken.transfer(custodian, amount), "Settlement transfer failed");

        emit SaleFinalized(custodian, amount, block.timestamp);
    }

    /**
     * @dev Withdraw sourcing fee (e.g. 2%) to a recipient
     * Only callable by Admin/Owner
     * @param recipient Address to receive the fee
     * @param amount Amount of payment tokens to transfer
     */
    function withdrawFee(address recipient, uint256 amount) external onlyOwner {
        require(recipient != address(0), "Recipient cannot be zero address");
        require(amount > 0, "Amount must be greater than 0");
        
        uint256 balance = paymentToken.balanceOf(address(this));
        require(balance >= amount, "Insufficient funds");

        require(paymentToken.transfer(recipient, amount), "Fee transfer failed");

        emit FeeWithdrawn(recipient, amount, block.timestamp);
    }

    /**
     * @dev Set custodian address
     */
    function setCustodian(address _custodian) external onlyOwner {
        require(_custodian != address(0), "Invalid custodian");
        custodian = _custodian;
    }

    /**
     * @dev Set payment token address
     */
    function setPaymentToken(address _paymentToken) external onlyOwner {
        paymentToken = IERC20(_paymentToken);
    }

    /**
     * @dev Hook that is called before any transfer of tokens.
     *      Uses IdentityRegistry for KYC verification instead of internal whitelist.
     * @param from The address tokens are transferred from.
     * @param to The address tokens are transferred to.
     * @param amount The amount of tokens transferred.
     */
    function _beforeTokenTransfer(
        address from,
        address to,
        uint256 amount
    ) internal virtual override {
        super._beforeTokenTransfer(from, to, amount);

        // KYC Verification via IdentityRegistry
        // 1. Minting (from == 0): Receiver must be KYC verified
        // 2. Burning (to == 0): No check needed (compliance/redemption)
        // 3. Transfer (A -> B): Both must be KYC verified

        if (from == address(0)) {
            // Minting
            require(_tokenIdentityRegistry.isVerified(to), "Receiver not KYC verified");
        } else if (to == address(0)) {
            // Burning - no check needed
        } else {
            // Transfer
            require(_tokenIdentityRegistry.isVerified(from), "Sender not KYC verified");
            require(_tokenIdentityRegistry.isVerified(to), "Receiver not KYC verified");
        }
    }
}
