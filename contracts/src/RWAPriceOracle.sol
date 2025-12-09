// SPDX-License-Identifier: MIT
pragma solidity 0.8.17;

import "@openzeppelin/contracts/access/Ownable.sol";

contract RWAPriceOracle is Ownable {
    struct PriceData {
        uint256 price; // NAV per token (18 decimals)
        uint256 timestamp;
        uint256 roundId;
    }

    // Token Address -> PriceData
    mapping(address => PriceData) public prices;

    event PriceUpdated(address indexed token, uint256 price, uint256 timestamp, uint256 roundId);
    
    // Additional event for The Graph - more explicit naming
    event NAVUpdated(address indexed token, uint256 newPrice, uint256 timestamp);

    /**
     * @dev Updates the NAV price for a token.
     *      Can be called by Admin or a whitelisted Oracle Feeder address.
     */
    function updatePrice(address _token, uint256 _price) external onlyOwner {
        PriceData storage data = prices[_token];
        data.price = _price;
        data.timestamp = block.timestamp;
        data.roundId++;

        emit PriceUpdated(_token, _price, block.timestamp, data.roundId);
        emit NAVUpdated(_token, _price, block.timestamp); // For The Graph
    }

    function getPrice(address _token) external view returns (uint256) {
        return prices[_token].price;
    }
    
    function getLatestPriceData(address _token) external view returns (PriceData memory) {
        return prices[_token];
    }
}
