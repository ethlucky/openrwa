"use client"

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import Link from "next/link"
import { DollarSign, Building2, Users, AlertCircle, Clock } from "lucide-react"
import { useEffect, useState } from "react"
import { useAccount } from "wagmi"
import { getMyAssets, Asset } from "@/lib/api"
import { formatEther } from "viem"

export default function IssuerDashboard() {
    const { address } = useAccount()
    const [assets, setAssets] = useState<Asset[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        if (address) {
            getMyAssets(address).then(data => {
                setAssets(data)
                setLoading(false)
            }).catch(err => {
                console.error("Failed to fetch assets", err)
                setLoading(false)
            })
        }
    }, [address])

    const totalRaised = assets.reduce((acc, asset) => {
        // Assuming total_supply represents raised amount for simplicity in MVP, 
        // or we would need a separate 'raised' field.
        // Let's assume total_supply is in Wei
        return acc + parseFloat(asset.tokenomics?.total_supply || "0") // This is rough, ideally use BigInt
    }, 0)

    const activeAssetsCount = assets.length

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Issuer Dashboard</h2>
            </div>

            {/* Stats Cards */}
            <div className="grid gap-4 md:grid-cols-3">
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Total Issued Value</CardTitle>
                        <DollarSign className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">
                            {loading ? "..." : `$${totalRaised.toLocaleString()}`}
                        </div>
                        <p className="text-xs text-muted-foreground">Across {activeAssetsCount} assets</p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Active Assets</CardTitle>
                        <Building2 className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{loading ? "..." : activeAssetsCount}</div>
                        <p className="text-xs text-muted-foreground">Managed by you</p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Investors</CardTitle>
                        <Users className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">--</div>
                        <p className="text-xs text-muted-foreground">Unique wallet addresses</p>
                    </CardContent>
                </Card>
            </div>

            {/* Assets List (New Section to show fetched assets) */}
            <Card className="col-span-3">
                <CardHeader>
                    <CardTitle>Your Assets</CardTitle>
                </CardHeader>
                <CardContent>
                    {loading ? (
                        <div className="text-sm text-muted-foreground">Loading assets...</div>
                    ) : assets.length === 0 ? (
                        <div className="text-sm text-muted-foreground">No assets found. Create one to get started.</div>
                    ) : (
                        <div className="space-y-4">
                            {assets.map(asset => (
                                <div key={asset.id} className="flex items-center justify-between p-4 border rounded-lg">
                                    <div>
                                        <p className="font-medium">{asset.name} ({asset.tokenomics?.token_symbol || asset.symbol})</p>
                                        <p className="text-sm text-muted-foreground">Supply: {asset.tokenomics?.total_supply || '0'}</p>
                                    </div>
                                    <div className="flex gap-2">
                                        <Button variant="outline" size="sm" asChild>
                                            <Link href={`/issuer/assets/${asset.id}`}>Manage</Link>
                                        </Button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </CardContent>
            </Card>

            {/* Action Required */}
            <Card className="col-span-3">
                <CardHeader>
                    <CardTitle>Action Required</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="space-y-4">
                        <div className="flex items-center justify-between p-4 border rounded-lg bg-red-500/10 border-red-500/20">
                            <div className="flex items-center gap-4">
                                <AlertCircle className="h-5 w-5 text-red-600" />
                                <div>
                                    <p className="font-medium text-red-900 dark:text-red-200">[Urgent] Verify Wallet for Asset #102</p>
                                    <p className="text-sm text-red-700 dark:text-red-300">Custodian requires wallet signature confirmation.</p>
                                </div>
                            </div>
                            <Button variant="destructive" size="sm">Verify Now</Button>
                        </div>

                        <div className="flex items-center justify-between p-4 border rounded-lg bg-orange-500/10 border-orange-500/20">
                            <div className="flex items-center gap-4">
                                <Clock className="h-5 w-5 text-orange-600" />
                                <div>
                                    <p className="font-medium text-orange-900 dark:text-orange-200">[Pending] Upload Q3 Financial Report for Asset #005</p>
                                    <p className="text-sm text-orange-700 dark:text-orange-300">Due in 3 days.</p>
                                </div>
                            </div>
                            <Button variant="outline" size="sm" className="border-orange-500 text-orange-600 hover:bg-orange-500/20">Upload</Button>
                        </div>
                    </div>
                </CardContent>
            </Card>
        </div>
    )
}
