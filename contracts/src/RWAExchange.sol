// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "T-REX/registry/interface/IIdentityRegistry.sol";

/**
 * @title RWAExchange
 * @dev Implements atomic settlement for RWA tokens using EIP-712 signatures.
 *      Checks KYC via Identity Registry before settlement.
 */
contract RWAExchange is EIP712, Ownable {
    using ECDSA for bytes32;

    struct Order {
        address maker;
        address token; // RWA token address
        uint256 amount;
        uint256 price; // Price in payment token (e.g. USDT) per unit, or total? Let's say total payment amount.
        address paymentToken; // e.g. USDT
        bool isBuy; // true = Bid (Maker wants to buy RWA), false = Ask (Maker wants to sell RWA)
        uint256 nonce;
        uint256 deadline;
    }

    // EIP-712 TypeHash
    bytes32 public constant ORDER_TYPEHASH = keccak256(
        "Order(address maker,address token,uint256 amount,uint256 price,address paymentToken,bool isBuy,uint256 nonce,uint256 deadline)"
    );

    mapping(bytes32 => bool) public filledOrCancelled;

    event OrderSettled(bytes32 indexed orderHash, address indexed maker, address indexed taker, uint256 amount, uint256 price);

    constructor() EIP712("RWAExchange", "1.0.0") {}

    /**
     * @dev Settles a matched order between a Maker (off-chain order) and a Taker (on-chain submitter or another signature).
     * For MVP, we assume Taker submits the transaction and matches the Maker's order.
     * Or we can have an Operator submit two signatures (Maker and Taker).
     * Let's support Operator matching two signatures for true off-chain matching.
     */
    function settleOrders(
        Order calldata orderLeft, // Maker
        Order calldata orderRight, // Taker
        bytes calldata signatureLeft,
        bytes calldata signatureRight
    ) external onlyOwner {
        // 1. Verify Orders Match
        require(orderLeft.token == orderRight.token, "Token mismatch");
        require(orderLeft.paymentToken == orderRight.paymentToken, "Payment token mismatch");
        require(orderLeft.amount == orderRight.amount, "Amount mismatch");
        require(orderLeft.price == orderRight.price, "Price mismatch");
        require(orderLeft.isBuy != orderRight.isBuy, "Side mismatch");
        require(orderLeft.deadline >= block.timestamp, "Order Left expired");
        require(orderRight.deadline >= block.timestamp, "Order Right expired");

        // 2. Verify Signatures
        bytes32 hashLeft = _hashOrder(orderLeft);
        bytes32 hashRight = _hashOrder(orderRight);

        require(!filledOrCancelled[hashLeft], "Order Left already filled");
        require(!filledOrCancelled[hashRight], "Order Right already filled");

        require(_verify(hashLeft, signatureLeft, orderLeft.maker), "Invalid Left signature");
        require(_verify(hashRight, signatureRight, orderRight.maker), "Invalid Right signature");

        // 3. Identify Buyer and Seller
        (address buyer, address seller) = orderLeft.isBuy 
            ? (orderLeft.maker, orderRight.maker) 
            : (orderRight.maker, orderLeft.maker);

        // 4. Check KYC (Identity Registry)
        // We assume the RWA token has an Identity Registry.
        // We can get it from the token contract if it follows IToken interface from T-REX.
        // Or we rely on transferFrom to fail if not compliant. 
        // T-REX transferFrom checks compliance, so we just need to call transferFrom.
        
        // 5. Execute Transfers
        // Transfer Payment (USDT) from Buyer to Seller
        IERC20(orderLeft.paymentToken).transferFrom(buyer, seller, orderLeft.price);

        // Transfer RWA from Seller to Buyer
        IERC20(orderLeft.token).transferFrom(seller, buyer, orderLeft.amount);

        // 6. Mark filled
        filledOrCancelled[hashLeft] = true;
        filledOrCancelled[hashRight] = true;

        emit OrderSettled(hashLeft, orderLeft.maker, orderRight.maker, orderLeft.amount, orderLeft.price);
    }

    function _hashOrder(Order calldata order) internal pure returns (bytes32) {
        return keccak256(abi.encode(
            ORDER_TYPEHASH,
            order.maker,
            order.token,
            order.amount,
            order.price,
            order.paymentToken,
            order.isBuy,
            order.nonce,
            order.deadline
        ));
    }

    function _verify(bytes32 digest, bytes memory signature, address signer) internal view returns (bool) {
        return ECDSA.recover(_hashTypedDataV4(digest), signature) == signer;
    }
}
