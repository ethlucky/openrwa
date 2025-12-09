import { useWriteContract, useWaitForTransactionReceipt } from 'wagmi';
import { parseEther } from 'viem';

// Placeholder ABI for RWAAssetFactory
const FACTORY_ABI = [
    {
        "inputs": [
            { "internalType": "string", "name": "name", "type": "string" },
            { "internalType": "string", "name": "symbol", "type": "string" },
            { "internalType": "uint256", "name": "initialSupply", "type": "uint256" }
        ],
        "name": "deployAsset",
        "outputs": [{ "internalType": "address", "name": "", "type": "address" }],
        "stateMutability": "nonpayable",
        "type": "function"
    }
] as const;

// TODO: Replace with actual deployed address
const FACTORY_ADDRESS = "0x5FbDB2315678afecb367f032d93F642f64180aa3";

export function useCreateAssetContract() {
    const { data: hash, writeContract, isPending, error } = useWriteContract();

    const { isLoading: isConfirming, isSuccess: isConfirmed } = useWaitForTransactionReceipt({
        hash,
    });

    const deployAsset = (name: string, symbol: string, initialSupply: string) => {
        writeContract({
            address: FACTORY_ADDRESS,
            abi: FACTORY_ABI,
            functionName: 'deployAsset',
            args: [name, symbol, parseEther(initialSupply)],
        });
    };

    return {
        deployAsset,
        hash,
        isPending,
        isConfirming,
        isConfirmed,
        error
    };
}
