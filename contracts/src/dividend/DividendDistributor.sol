// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";

/**
 * @title RWADividend
 * @dev Simple dividend distribution contract.
 *      Admin deposits stablecoins and sets a "dividend per token" rate.
 *      Users claim their dividends.
 */
contract RWADividend is Ownable {
    IERC20 public paymentToken; // e.g. USDT

    struct Distribution {
        uint256 totalAmount;
        uint256 amountPerToken; // Scaled by 1e18 usually
        uint256 timestamp;
        address rwaToken;
    }

    uint256 public distributionCount;
    mapping(uint256 => Distribution) public distributions;
    
    // mapping(distributionId => mapping(user => bool))
    mapping(uint256 => mapping(address => bool)) public hasClaimed;

    event DividendDeposited(uint256 indexed distributionId, address indexed rwaToken, uint256 totalAmount, uint256 amountPerToken);
    event DividendClaimed(uint256 indexed distributionId, address indexed user, uint256 amount);

    constructor(address _paymentToken) {
        paymentToken = IERC20(_paymentToken);
    }

    /**
     * @dev Admin deposits dividends for a specific RWA token.
     * @param _rwaToken The RWA token address.
     * @param _totalAmount Total USDT deposited.
     * @param _totalSupply Current total supply of RWA token (snapshot).
     */
    function depositDividend(address _rwaToken, uint256 _totalAmount, uint256 _totalSupply) external onlyOwner {
        require(_totalSupply > 0, "Zero supply");
        
        // Transfer USDT from admin to this contract
        paymentToken.transferFrom(msg.sender, address(this), _totalAmount);

        uint256 amountPerToken = (_totalAmount * 1e18) / _totalSupply;

        distributions[distributionCount] = Distribution({
            totalAmount: _totalAmount,
            amountPerToken: amountPerToken,
            timestamp: block.timestamp,
            rwaToken: _rwaToken
        });

        emit DividendDeposited(distributionCount, _rwaToken, _totalAmount, amountPerToken);
        distributionCount++;
    }

    /**
     * @dev User claims dividend for a specific distribution ID.
     *      NOTE: In a real production system, we should use a Merkle Tree to prove 
     *      holdings at the snapshot block to avoid "buy-claim-sell" attacks if using current balance,
     *      or use ERC20Snapshot.
     *      For this MVP, we will accept a `balance` argument and verify it against the contract 
     *      IF the contract supports historical lookups or we trust the caller (Admin).
     *      
     *      Actually, to be safe and simple for MVP without Merkle Trees:
     *      We will let the Admin "push" dividends or use a Merkle Drop pattern.
     *      Let's implement a Merkle Drop pattern as it's standard.
     */
     
     // Re-thinking for MVP: Merkle Drop is best.
     // Admin calculates off-chain: {user: amount} -> Merkle Root.
     // Admin calls: setMerkleRoot(distributionId, root)
     // User calls: claim(distributionId, amount, proof)
}

/**
 * @title RWADividendMerkle
 * @dev Merkle-based dividend distribution.
 */
contract RWADividendMerkle is Ownable {
    IERC20 public paymentToken;

    struct Distribution {
        bytes32 merkleRoot;
        uint256 totalAmount;
        address rwaToken;
        string ipfsReport; // Link to the calculation report
    }

    uint256 public distributionCount;
    mapping(uint256 => Distribution) public distributions;
    mapping(uint256 => mapping(address => bool)) public isClaimed;

    event DividendCreated(uint256 indexed id, address indexed rwaToken, uint256 amount, bytes32 merkleRoot);
    event Claimed(uint256 indexed id, address indexed user, uint256 amount);

    constructor(address _paymentToken) {
        paymentToken = IERC20(_paymentToken);
    }

    function createDistribution(address _rwaToken, uint256 _amount, bytes32 _merkleRoot, string memory _ipfsReport) external onlyOwner {
        paymentToken.transferFrom(msg.sender, address(this), _amount);
        
        distributions[distributionCount] = Distribution({
            merkleRoot: _merkleRoot,
            totalAmount: _amount,
            rwaToken: _rwaToken,
            ipfsReport: _ipfsReport
        });

        emit DividendCreated(distributionCount, _rwaToken, _amount, _merkleRoot);
        distributionCount++;
    }

    function claim(uint256 _distributionId, uint256 _amount, bytes32[] calldata _proof) external {
        require(!isClaimed[_distributionId][msg.sender], "Already claimed");
        
        Distribution memory dist = distributions[_distributionId];
        
        // Verify Merkle Proof
        bytes32 leaf = keccak256(abi.encodePacked(msg.sender, _amount));
        require(_verify(dist.merkleRoot, leaf, _proof), "Invalid proof");

        isClaimed[_distributionId][msg.sender] = true;
        paymentToken.transfer(msg.sender, _amount);

        emit Claimed(_distributionId, msg.sender, _amount);
    }

    function _verify(bytes32 root, bytes32 leaf, bytes32[] memory proof) internal pure returns (bool) {
        bytes32 computedHash = leaf;
        for (uint256 i = 0; i < proof.length; i++) {
            bytes32 proofElement = proof[i];
            if (computedHash <= proofElement) {
                computedHash = keccak256(abi.encodePacked(computedHash, proofElement));
            } else {
                computedHash = keccak256(abi.encodePacked(proofElement, computedHash));
            }
        }
        return computedHash == root;
    }
}
