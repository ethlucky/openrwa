"use client"

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useEffect, useState } from "react"
import { useAccount } from "wagmi"
import { getMyAssets, Asset } from "@/lib/api"

export default function CapTable() {
    const { address } = useAccount()
    const [assets, setAssets] = useState<Asset[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        const fetchData = async () => {
            try {
                if (address) {
                    const data = await getMyAssets(address)
                    setAssets(data)
                }
            } catch (error) {
                console.error('Failed to fetch cap table:', error)
            } finally {
                setLoading(false)
            }
        }
        fetchData()
    }, [address])

    if (loading) {
        return <div className="p-8">Loading cap table...</div>
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <h2 className="text-3xl font-bold tracking-tight">Cap Table</h2>

            {assets.map(asset => (
                <Card key={asset.id}>
                    <CardHeader>
                        <CardTitle>{asset.name} ({asset.tokenomics?.token_symbol || asset.symbol})</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <div className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div>
                                    <div className="text-sm text-muted-foreground">Total Supply</div>
                                    <div className="text-lg font-semibold">
                                        {parseFloat(asset.tokenomics?.total_supply || "0").toLocaleString()} tokens
                                    </div>
                                </div>
                                <div>
                                    <div className="text-sm text-muted-foreground">NAV Per Token</div>
                                    <div className="text-lg font-semibold">
                                        ${parseFloat(asset.tokenomics?.nav || "0").toLocaleString()}
                                    </div>
                                </div>
                            </div>

                            <div>
                                <h3 className="font-semibold mb-2">Shareholders</h3>
                                <div className="text-sm text-muted-foreground">
                                    Cap table details will be populated from blockchain data
                                </div>
                            </div>
                        </div>
                    </CardContent>
                </Card>
            ))}

            {assets.length === 0 && (
                <Card>
                    <CardContent className="py-8 text-center text-muted-foreground">
                        No assets found. Create an asset to view cap table.
                    </CardContent>
                </Card>
            )}
        </div>
    )
}
