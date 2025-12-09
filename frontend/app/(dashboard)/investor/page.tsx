"use client"

import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { PieChart, Pie, Cell, ResponsiveContainer, Tooltip } from "recharts"
import { ArrowUpRight, DollarSign, Home, Building } from "lucide-react"
import Link from "next/link"
import { useTranslations } from "next-intl"
import { useEffect, useState } from "react"
import { getAssets, Asset, createOrder, User, recordDividendClaim, getDividendProof } from '@/lib/api'
import { useAccount, useReadContract, useReadContracts, useWriteContract } from "wagmi"
import { formatUnits, parseEther } from "viem"
import { CONTRACTS } from "@/lib/contracts"
import { ERC20_ABI } from "@/lib/abis/erc20-abi"
import { DIVIDEND_DISTRIBUTOR_ABI } from "@/lib/abis/dividend-distributor-abi"
import { getAssetDividends, DividendDistribution } from "@/lib/api"
import { toast } from "sonner"
import api from "@/lib/api"

// Helper to safely parse string amount to number
const parseAmount = (amountStr: string) => {
    if (!amountStr) return 0;
    return parseFloat(amountStr.replace(/,/g, ''));
};

const data = [
    { name: "Residential", value: 30, color: "#3b82f6" }, // Blue
    { name: "Commercial", value: 20, color: "#8b5cf6" }, // Purple
    { name: "Cash (USDT)", value: 50, color: "#10b981" }, // Green
]

export default function InvestorDashboard() {
    const { address } = useAccount()
    const { writeContractAsync } = useWriteContract()

    const { data: balanceData } = useReadContract({
        address: CONTRACTS.USDC as `0x${string}`,
        abi: ERC20_ABI,
        functionName: 'balanceOf',
        args: address ? [address] : undefined,
        query: {
            enabled: !!address,
            refetchInterval: 5000 // Refresh every 5s
        }
    })

    const balance = balanceData ? Number(formatUnits(balanceData, 6)) : 0

    const [assets, setAssets] = useState<Asset[]>([])
    const [distributions, setDistributions] = useState<(DividendDistribution & { assetContract: string })[]>([])
    const [user, setUser] = useState<User | null>(null)
    const [loading, setLoading] = useState(true)
    const [claiming, setClaiming] = useState(false)

    // Filter for deployed assets with token addresses
    const deployedAssets = assets.filter(a => a.token_address && (a.status === 'deployed' || a.status === 'fundraising' || a.status === 'live' || a.status === 'scheduled'));

    // 1. Fetch Asset Balances
    const { data: assetBalances, isLoading: balancesLoading } = useReadContracts({
        contracts: deployedAssets.map(asset => ({
            address: asset.token_address as `0x${string}`,
            abi: ERC20_ABI,
            functionName: 'balanceOf',
            args: [address],
        })),
        query: {
            enabled: deployedAssets.length > 0 && !!address,
            refetchInterval: 10000
        }
    })

    // 2. Fetch Claim Status for Distributions
    const { data: claimStatuses } = useReadContracts({
        contracts: distributions.map(dist => ({
            address: CONTRACTS.DIVIDEND_DISTRIBUTOR as `0x${string}`,
            abi: DIVIDEND_DISTRIBUTOR_ABI,
            functionName: 'isClaimed',
            args: [BigInt(dist.distribution_id || dist.id), address], // Try distribution_id (onchain) first
        })),
        query: {
            enabled: distributions.length > 0 && !!address,
            refetchInterval: 10000
        }
    })

    // Calculate Values
    let portfolioValue = 0;
    let unclaimedDividends = 0;
    let unclaimedCount = 0;

    // A. Principal Value
    if (assetBalances) {
        portfolioValue = deployedAssets.reduce((total, asset, index) => {
            const result = assetBalances[index]?.result;
            if (result === undefined || result === null) return total;

            const balanceBigInt = result as unknown as bigint;
            const balance = Number(formatUnits(balanceBigInt, asset.tokenomics?.decimals || 18));
            const price = parseAmount(asset.tokenomics?.token_price || "0");
            return total + (balance * price);
        }, 0);
    }

    // B. Unclaimed Dividends
    const assetBalanceMap = new Map<number, number>();
    if (assetBalances) {
        deployedAssets.forEach((asset, index) => {
            const result = assetBalances[index]?.result;
            if (result) {
                const bal = Number(formatUnits(result as unknown as bigint, asset.tokenomics?.decimals || 18));
                assetBalanceMap.set(asset.id, bal);
            }
        });
    }

    if (claimStatuses && assetBalances) {
        unclaimedDividends = distributions.reduce((total, dist, index) => {
            const isClaimed = claimStatuses[index]?.result as boolean;
            if (isClaimed) return total; // Already claimed

            // Calculate share: Balance * AmountPerToken
            const balance = assetBalanceMap.get(dist.asset_id) || 0;
            const perToken = parseFloat(dist.amount_per_token || "0");
            const share = balance * perToken;

            if (share > 0) unclaimedCount++;
            return total + share;
        }, 0);
    }

    // Total Balance = Portfolio Value + Claimed (DB) + Unclaimed (Calculated)
    // NOTE: User requested "Invested + Total Earnings" (Claimed). We include Unclaimed too for "Total Value".
    const claimedTotal = user?.total_earnings ? parseFloat(user.total_earnings) : 0;
    const totalBalance = portfolioValue + claimedTotal + unclaimedDividends;

    useEffect(() => {
        const loadData = async () => {
            try {
                // Fetch User Profile
                if (address) {
                    try {
                        const userRes = await api.get<User>(`/users/${address}`)
                        setUser(userRes.data)
                    } catch (e) {
                        console.error("Failed to fetch user profile", e)
                    }
                }

                const assetData = await getAssets();
                setAssets(assetData);

                // Fetch dividends for deployed assets
                const deployed = assetData.filter(a => a.token_address);
                const allDistributions: (DividendDistribution & { assetContract: string })[] = [];

                await Promise.all(deployed.map(async (asset) => {
                    try {
                        const divs = await getAssetDividends(asset.id);
                        // Filter for 'completed' distributions (meaning deposited)
                        divs.forEach(d => {
                            if (d.status === 'completed') {
                                allDistributions.push({ ...d, assetContract: asset.token_address });
                            }
                        });
                    } catch (e) {
                        console.error(`Failed to fetch dividends for asset ${asset.id}`, e);
                    }
                }));

                setDistributions(allDistributions);
            } catch (err) {
                console.error("Failed to fetch dashboard data", err)
            } finally {
                setLoading(false)
            }
        };

        if (address) {
            loadData();
        } else {
            setLoading(false);
        }
    }, [address])

    const handleClaimAll = async () => {
        if (!user || !distributions.length || !claimStatuses) return;
        setClaiming(true);

        try {
            let processed = 0;
            // Iterate all distributions
            for (let i = 0; i < distributions.length; i++) {
                const dist = distributions[i];
                const isClaimed = claimStatuses[i]?.result as boolean;

                // Skip if claimed
                if (isClaimed) continue;

                // Determine amount
                const balance = assetBalanceMap.get(dist.asset_id) || 0;
                const perToken = parseFloat(dist.amount_per_token || "0");
                const amount = balance * perToken;

                if (amount <= 0) continue;

                try {
                    // 1. Fetch Merkle Proof from Backend
                    let proof: `0x${string}`[] = [];
                    let amountBigInt: bigint;

                    try {
                        const proofData = await getDividendProof(dist.asset_id, address!);
                        proof = proofData.proof as `0x${string}`[];
                        // Use the amount from the Merkle tree (in wei)
                        amountBigInt = BigInt(proofData.amount);
                        console.log(`Fetched Merkle proof for ${dist.title}:`, proofData);
                    } catch (proofError) {
                        console.warn(`Failed to fetch Merkle proof for ${dist.title}, trying without proof:`, proofError);
                        // Fallback: Assuming 6 decimals for USDC if no proof available
                        amountBigInt = BigInt(Math.floor(amount * 1_000_000));
                    }

                    // 2. Call Smart Contract
                    const tx = await writeContractAsync({
                        address: CONTRACTS.DIVIDEND_DISTRIBUTOR as `0x${string}`,
                        abi: DIVIDEND_DISTRIBUTOR_ABI,
                        functionName: 'claim',
                        args: [BigInt(dist.distribution_id || dist.id), amountBigInt, proof],
                    });

                    toast.info(`Claim submitted for ${dist.title}. Tx: ${tx.slice(0, 6)}...`);

                    // 3. Record in Backend
                    await recordDividendClaim({
                        userId: user.id,
                        assetId: dist.asset_id,
                        distributionId: dist.distribution_id || dist.id,
                        amount: amount.toString(),
                        txHash: tx
                    });

                    processed++;
                } catch (e) {
                    console.error(`Failed to claim ${dist.title}`, e);
                    toast.error(`Failed to claim ${dist.title}`);
                }
            }

            if (processed > 0) {
                toast.success(`Successfully processed ${processed} claims.`);
                // Reload Page/Data?
                window.location.reload();
            } else {
                toast.info("No claimable dividends found.");
            }

        } catch (error) {
            console.error("ClaimAll Error", error);
            toast.error("Claim process failed.");
        } finally {
            setClaiming(false);
        }
    };

    const handleInvest = async (asset: Asset) => {
        try {
            // 1. Create order via backend API
            const order = await createOrder({
                assetId: asset.id.toString(),
                amount: 1, // Default to 1 token for now
                orderType: 'buy'
            });

            toast.success(`Order created! Order ID: ${order.id}`);

            // 2. Refresh assets list
            if (address) {
                const data = await getAssets();
                setAssets(data);
            }
        } catch (error) {
            console.error('Failed to create order:', error);
            toast.error('Failed to create order. Please try again.');
        }
    };

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Investor Dashboard</h2>
            </div>

            {/* Hero Section */}
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-2">
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Total Balance</CardTitle>
                        <DollarSign className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">
                            {!address ? "$0.00" : (loading || balancesLoading ? "Checking..." : `$${totalBalance.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`)}
                        </div>
                        <p className="text-xs text-muted-foreground">Invested Principal + Earned Dividends (Claimed & Unclaimed)</p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Unclaimed Yield</CardTitle>
                        <Button
                            size="sm"
                            className="bg-green-600 hover:bg-green-700 text-white"
                            onClick={handleClaimAll}
                            disabled={claiming || unclaimedDividends <= 0}
                        >
                            {claiming ? "Claiming..." : "Claim All"}
                        </Button>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">
                            {!address ? "$0.00" : (loading || balancesLoading ? "Checking..." : `$${unclaimedDividends.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`)}
                        </div>
                        <p className="text-xs text-muted-foreground">Accumulated from {unclaimedCount} assets</p>
                    </CardContent>
                </Card>
            </div>

            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-7">
                {/* Asset Allocation Chart */}
                <Card className="col-span-4">
                    <CardHeader>
                        <CardTitle>Asset Allocation</CardTitle>
                    </CardHeader>
                    <CardContent className="pl-2">
                        <div className="h-[300px] w-full">
                            <ResponsiveContainer width="100%" height="100%">
                                <PieChart>
                                    <Pie
                                        data={data}
                                        cx="50%"
                                        cy="50%"
                                        innerRadius={60}
                                        outerRadius={80}
                                        paddingAngle={5}
                                        dataKey="value"
                                    >
                                        {data.map((entry, index) => (
                                            <Cell key={`cell-${index}`} fill={entry.color} />
                                        ))}
                                    </Pie>
                                    <Tooltip />
                                </PieChart>
                            </ResponsiveContainer>
                        </div>
                        <div className="flex justify-center gap-4 text-sm">
                            {data.map((item) => (
                                <div key={item.name} className="flex items-center gap-2">
                                    <div className="h-3 w-3 rounded-full" style={{ backgroundColor: item.color }} />
                                    <span>{item.name} ({item.value}%)</span>
                                </div>
                            ))}
                        </div>
                    </CardContent>
                </Card>

                {/* Available Assets */}
                <Card className="col-span-3">
                    <CardHeader>
                        <CardTitle>Available Assets</CardTitle>
                        <CardDescription>
                            Active fundraising opportunities.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="space-y-4">
                            {loading ? (
                                <div>Loading...</div>
                            ) : assets
                                .filter(a => a.sales_status === 'fundraising')
                                .slice(0, 20)
                                .map((asset) => (
                                    <div key={asset.id} className="flex items-center justify-between border-b pb-4 last:border-0 last:pb-0">
                                        <div className="space-y-1">
                                            <p className="text-sm font-medium leading-none">{asset.name}</p>
                                            <p className="text-xs text-muted-foreground">{asset.symbol}</p>
                                        </div>
                                        <Button size="sm" asChild>
                                            <Link href={`/investor/property/${asset.id}`}>
                                                View
                                            </Link>
                                        </Button>
                                    </div>
                                ))}
                            {assets.filter(a => a.sales_status === 'fundraising').length === 0 && !loading && (
                                <div className="text-sm text-muted-foreground text-center py-4">No active assets found.</div>
                            )}
                        </div>
                    </CardContent>
                </Card>
            </div>
        </div>
    )
}
