# Dividend Distribution Configuration

## Required Contract Addresses

To enable the dividend distribution feature, you need to set the following environment variables in your `.env.local` file:

```bash
# USDC Token Contract Address
NEXT_PUBLIC_USDC_ADDRESS=0xYourUSDCAddressHere

# Dividend Distributor Contract Address  
NEXT_PUBLIC_DIVIDEND_DISTRIBUTOR_ADDRESS=0xYourDividendDistributorAddressHere
```

## How to Get Contract Addresses

1. **USDC Address**: 
   - For local Anvil testnet: Deploy a mock USDC contract or use an existing one
   - For public testnets: Find the official USDC test token address for your network

2. **DividendDistributor Address**:
   - Deploy the `RWADividend` contract from `contracts/src/dividend/DividendDistributor.sol`
   - Use the deployed contract address

## Testing the Feature

After setting the addresses:
1. Restart the Next.js development server
2. Navigate to `/issuer/assets`
3. Find a deployed asset and click "Manage Dividends"
4. Upload a bank statement
5. Enter the dividend amount in USDC
6. Click "Execute Distribution" and approve the transactions in your wallet
