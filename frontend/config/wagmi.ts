import { getDefaultConfig } from '@rainbow-me/rainbowkit';
import {
    mainnet,
    polygon,
    optimism,
    arbitrum,
    base,
    sepolia,
} from 'wagmi/chains';

export const config = getDefaultConfig({
    appName: 'RWA Platform',
    projectId: 'YOUR_PROJECT_ID', // TODO: Replace with actual WalletConnect Project ID
    chains: [mainnet, polygon, optimism, arbitrum, base, sepolia],
    ssr: true, // If your dApp uses server side rendering (SSR)
});
