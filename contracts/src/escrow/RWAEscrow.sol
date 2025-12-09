// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";

/**
 * @title IRWAToken
 * @dev Interface for RWA token minting
 */
interface IRWAToken {
    function mint(address to, uint256 amount) external;
    function addAgent(address agent) external;
}

/**
 * @title RWAEscrow
 * @dev Escrow contract for RWA token fundraising with soft/hard cap, refund, and auto-minting.
 *      This is the ONLY investment entry point - investors deposit here, tokens minted on finalize.
 */
contract RWAEscrow is Ownable, ReentrancyGuard {
    
    enum SaleStatus {
        NotStarted,
        Active,
        SoftCapReached,
        Finalized,
        Cancelled
    }

    // Payment token (e.g., USDC)
    IERC20 public paymentToken;
    
    // Associated RWA token address
    address public rwaToken;
    
    // Custodian address to receive funds after finalization
    address public custodian;
    
    // Sale parameters
    uint256 public softCap;
    uint256 public hardCap;
    uint256 public startTime;
    uint256 public endTime;
    uint256 public minInvestment;
    uint256 public maxInvestment;
    
    // Token price: how many payment tokens for 1 RWA token (scaled by 1e6 for USDC)
    // e.g., tokenPrice = 100 * 1e6 means 100 USDC per token
    uint256 public tokenPrice;
    
    // Sale state
    SaleStatus public status;
    uint256 public totalRaised;
    
    // Investor deposits
    mapping(address => uint256) public deposits;
    address[] public investors;
    
    // Track if investor has been minted tokens
    mapping(address => bool) public hasMinted;
    
    // Events
    event Deposited(address indexed investor, uint256 amount, uint256 totalDeposit, uint256 timestamp);
    event Refunded(address indexed investor, uint256 amount, uint256 timestamp);
    event SoftCapReached(uint256 totalRaised, uint256 timestamp);
    event SaleFinalized(address indexed custodian, uint256 totalRaised, uint256 timestamp);
    event SaleCancelled(uint256 timestamp);
    event SaleStarted(uint256 startTime, uint256 endTime, uint256 softCap, uint256 hardCap, uint256 tokenPrice);
    event TokensMinted(address indexed investor, uint256 depositAmount, uint256 tokenAmount);

    modifier onlyDuringSale() {
        require(status == SaleStatus.Active || status == SaleStatus.SoftCapReached, "Sale not active");
        require(block.timestamp >= startTime, "Sale not started");
        require(block.timestamp <= endTime, "Sale ended");
        _;
    }

    modifier onlyAfterSale() {
        require(block.timestamp > endTime || status == SaleStatus.Finalized || status == SaleStatus.Cancelled, "Sale still active");
        _;
    }

    constructor(
        address _paymentToken,
        address _rwaToken,
        address _custodian
    ) {
        paymentToken = IERC20(_paymentToken);
        rwaToken = _rwaToken;
        custodian = _custodian;
        status = SaleStatus.NotStarted;
    }

    /**
     * @dev Configure and start the sale
     * @param _softCap Minimum amount to raise for success
     * @param _hardCap Maximum amount to raise
     * @param _startTime Sale start timestamp
     * @param _endTime Sale end timestamp
     * @param _minInvestment Minimum investment per user
     * @param _maxInvestment Maximum investment per user
     * @param _tokenPrice Price per token in payment token units
     */
    function configureSale(
        uint256 _softCap,
        uint256 _hardCap,
        uint256 _startTime,
        uint256 _endTime,
        uint256 _minInvestment,
        uint256 _maxInvestment,
        uint256 _tokenPrice
    ) external onlyOwner {
        require(status == SaleStatus.NotStarted, "Sale already configured");
        require(_softCap > 0 && _softCap <= _hardCap, "Invalid caps");
        require(_endTime > _startTime, "Invalid time range");
        require(_minInvestment <= _maxInvestment, "Invalid investment limits");
        require(_tokenPrice > 0, "Token price must be positive");

        softCap = _softCap;
        hardCap = _hardCap;
        startTime = _startTime;
        endTime = _endTime;
        minInvestment = _minInvestment;
        maxInvestment = _maxInvestment;
        tokenPrice = _tokenPrice;
        status = SaleStatus.Active;

        emit SaleStarted(_startTime, _endTime, _softCap, _hardCap, _tokenPrice);
    }

    /**
     * @dev Deposit payment tokens to participate in the sale
     * @param amount Amount of payment tokens to deposit
     */
    function deposit(uint256 amount) external onlyDuringSale nonReentrant {
        require(amount >= minInvestment, "Below minimum investment");
        
        uint256 newDeposit = deposits[msg.sender] + amount;
        require(newDeposit <= maxInvestment, "Exceeds maximum investment");
        require(totalRaised + amount <= hardCap, "Exceeds hard cap");

        // Transfer payment tokens from investor to escrow
        require(paymentToken.transferFrom(msg.sender, address(this), amount), "Transfer failed");

        // Track deposit
        if (deposits[msg.sender] == 0) {
            investors.push(msg.sender);
        }
        deposits[msg.sender] = newDeposit;
        totalRaised += amount;

        emit Deposited(msg.sender, amount, newDeposit, block.timestamp);

        // Check if soft cap reached
        if (totalRaised >= softCap && status == SaleStatus.Active) {
            status = SaleStatus.SoftCapReached;
            emit SoftCapReached(totalRaised, block.timestamp);
        }
    }

    /**
     * @dev Request refund if sale is cancelled or soft cap not reached after end time
     */
    function refund() external onlyAfterSale nonReentrant {
        require(status == SaleStatus.Cancelled || 
                (block.timestamp > endTime && totalRaised < softCap), 
                "Refund not available");
        
        uint256 amount = deposits[msg.sender];
        require(amount > 0, "No deposit to refund");

        deposits[msg.sender] = 0;
        require(paymentToken.transfer(msg.sender, amount), "Refund transfer failed");

        emit Refunded(msg.sender, amount, block.timestamp);
    }

    /**
     * @dev Finalize the sale: transfer funds to custodian and mint tokens to all investors
     * Requires this contract to be an Agent on the RWA token
     */
    function finalizeWithMint() external onlyOwner nonReentrant {
        require(status == SaleStatus.SoftCapReached || 
                (block.timestamp > endTime && totalRaised >= softCap), 
                "Cannot finalize");
        require(custodian != address(0), "Custodian not set");
        require(tokenPrice > 0, "Token price not set");

        status = SaleStatus.Finalized;
        
        // Transfer funds to custodian
        uint256 balance = paymentToken.balanceOf(address(this));
        require(paymentToken.transfer(custodian, balance), "Transfer to custodian failed");

        // Mint tokens to all investors
        IRWAToken token = IRWAToken(rwaToken);
        for (uint256 i = 0; i < investors.length; i++) {
            address investor = investors[i];
            uint256 depositAmount = deposits[investor];
            if (depositAmount > 0 && !hasMinted[investor]) {
                // Calculate token amount: deposit / tokenPrice * 1e18 (assuming 18 decimals)
                uint256 tokenAmount = (depositAmount * 1e18) / tokenPrice;
                hasMinted[investor] = true;
                token.mint(investor, tokenAmount);
                emit TokensMinted(investor, depositAmount, tokenAmount);
            }
        }

        emit SaleFinalized(custodian, balance, block.timestamp);
    }

    /**
     * @dev Finalize without minting (legacy - funds only)
     */
    function finalize() external onlyOwner nonReentrant {
        require(status == SaleStatus.SoftCapReached || 
                (block.timestamp > endTime && totalRaised >= softCap), 
                "Cannot finalize");
        require(custodian != address(0), "Custodian not set");

        status = SaleStatus.Finalized;
        
        uint256 balance = paymentToken.balanceOf(address(this));
        require(paymentToken.transfer(custodian, balance), "Transfer to custodian failed");

        emit SaleFinalized(custodian, balance, block.timestamp);
    }

    /**
     * @dev Cancel the sale (admin only, before finalization)
     */
    function cancelSale() external onlyOwner {
        require(status != SaleStatus.Finalized, "Already finalized");
        status = SaleStatus.Cancelled;
        emit SaleCancelled(block.timestamp);
    }

    /**
     * @dev Get sale status details
     */
    function getSaleStatus() external view returns (
        SaleStatus currentStatus,
        uint256 raised,
        uint256 soft,
        uint256 hard,
        uint256 start,
        uint256 end,
        uint256 investorCount,
        uint256 price
    ) {
        return (
            status,
            totalRaised,
            softCap,
            hardCap,
            startTime,
            endTime,
            investors.length,
            tokenPrice
        );
    }

    /**
     * @dev Get user's deposit amount
     */
    function getUserDeposit(address user) external view returns (uint256) {
        return deposits[user];
    }

    /**
     * @dev Calculate how many tokens user would receive
     */
    function getUserTokenAllocation(address user) external view returns (uint256) {
        if (tokenPrice == 0) return 0;
        return (deposits[user] * 1e18) / tokenPrice;
    }

    /**
     * @dev Check if user can claim refund
     */
    function canRefund(address user) external view returns (bool) {
        if (deposits[user] == 0) return false;
        if (status == SaleStatus.Cancelled) return true;
        if (block.timestamp > endTime && totalRaised < softCap) return true;
        return false;
    }

    /**
     * @dev Update custodian address
     */
    function setCustodian(address _custodian) external onlyOwner {
        require(_custodian != address(0), "Invalid custodian");
        custodian = _custodian;
    }

    /**
     * @dev Update token price (only before sale starts)
     */
    function setTokenPrice(uint256 _tokenPrice) external onlyOwner {
        require(status == SaleStatus.NotStarted || block.timestamp < startTime, "Cannot change price after sale starts");
        require(_tokenPrice > 0, "Token price must be positive");
        tokenPrice = _tokenPrice;
    }

    /**
     * @dev Get all investors
     */
    function getInvestors() external view returns (address[] memory) {
        return investors;
    }

    /**
     * @dev Get investor count
     */
    function getInvestorCount() external view returns (uint256) {
        return investors.length;
    }
}
