// Contract addresses - Update these with deployed contract addresses
export const CONTRACTS = {
    // USDC token address on your network (e.g., Anvil local testnet)
    USDC: process.env.NEXT_PUBLIC_USDC_ADDRESS || '0x0000000000000000000000000000000000000000',

    // DividendDistributor contract address
    DIVIDEND_DISTRIBUTOR: process.env.NEXT_PUBLIC_DIVIDEND_DISTRIBUTOR_ADDRESS || '0x0000000000000000000000000000000000000000',
} as const;

// Helper to check if contracts are configured
export const areContractsConfigured = () => {
    return (
        CONTRACTS.USDC !== '0x0000000000000000000000000000000000000000' &&
        CONTRACTS.DIVIDEND_DISTRIBUTOR !== '0x0000000000000000000000000000000000000000'
    );
};
