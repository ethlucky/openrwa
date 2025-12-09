"use client"

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useEffect, useState } from "react"
import { useAccount } from "wagmi"
import { getPortfolio, PortfolioItem } from "@/lib/api"
import Link from "next/link"
import { Button } from "@/components/ui/button"

export default function InvestorPortfolio() {
    const { address } = useAccount()
    const [portfolio, setPortfolio] = useState<PortfolioItem[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        const fetchPortfolio = async () => {
            if (!address) {
                setLoading(false)
                return
            }
            try {
                const data = await getPortfolio(address)
                setPortfolio(data || [])
            } catch (error) {
                console.error('Failed to fetch portfolio:', error)
            } finally {
                setLoading(false)
            }
        }

        fetchPortfolio()
    }, [address])

    const totalValue = portfolio.reduce((acc, item) => {
        return acc + parseFloat(item.value || "0")
    }, 0)

    const totalTokens = portfolio.reduce((acc, item) => {
        return acc + parseFloat(item.amount || "0")
    }, 0)

    if (loading) {
        return <div className="p-8">Loading portfolio...</div>
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">My Portfolio</h2>
            </div>

            {/* Summary Card */}
            <div className="grid gap-4 md:grid-cols-3">
                <Card>
                    <CardHeader>
                        <CardTitle>Total Portfolio Value</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">${totalValue.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</div>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Properties Owned</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{portfolio.length}</div>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Total Tokens</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">
                            {totalTokens.toLocaleString(undefined, { maximumFractionDigits: 4 })}
                        </div>
                    </CardContent>
                </Card>
            </div>

            {/* Holdings Table */}
            <Card>
                <CardHeader>
                    <CardTitle>My Holdings</CardTitle>
                </CardHeader>
                <CardContent>
                    {portfolio.length === 0 ? (
                        <div className="text-center py-8 text-muted-foreground">
                            No holdings yet. Browse the marketplace to invest.
                        </div>
                    ) : (
                        <div className="space-y-4">
                            {portfolio.map(item => (
                                <div key={item.asset_id} className="flex items-center justify-between border-b pb-4 last:border-0 last:pb-0">
                                    <div>
                                        <div className="font-semibold">{item.asset_name}</div>
                                        <div className="text-sm text-muted-foreground">{item.asset_symbol}</div>
                                    </div>
                                    <div className="text-right flex flex-col items-end gap-1">
                                        <div className="font-semibold">${parseFloat(item.value).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</div>
                                        <div className="text-sm text-muted-foreground">
                                            {parseFloat(item.amount).toLocaleString()} tokens
                                        </div>
                                        <Button variant="outline" size="sm" asChild className="h-6 text-xs">
                                            <Link href={`/investor/property/${item.asset_id}`}>
                                                View
                                            </Link>
                                        </Button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </CardContent>
            </Card>
        </div>
    )
}
