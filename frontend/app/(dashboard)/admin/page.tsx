"use client"

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { DollarSign, Users, Shield, Activity, FileText, Clock, ArrowRight, TrendingUp } from "lucide-react"
import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { getPendingAssets, type Asset } from "@/lib/api"
import { Loader2 } from "lucide-react"

const riskLogs = [
    { id: 1, message: "User 0x8a...2b tried to buy from Blocked Country (Iran)", status: "blocked", time: "2 mins ago" },
    { id: 2, message: "Large transfer detected: 500,000 USDC", status: "warning", time: "15 mins ago" },
    { id: 3, message: "New asset deployment pending approval", status: "info", time: "1 hour ago" },
    { id: 4, message: "Oracle price update deviation > 5%", status: "warning", time: "3 hours ago" },
]

export default function AdminDashboard() {
    const router = useRouter()
    const [pendingAssets, setPendingAssets] = useState<Asset[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        const fetchAssets = async () => {
            try {
                const data = await getPendingAssets()
                setPendingAssets(data)
            } catch (error) {
                console.error("Failed to fetch pending assets:", error)
            } finally {
                setLoading(false)
            }
        }
        fetchAssets()
    }, [])

    // Limit to 10 most recent items
    const recentPendingAssets = pendingAssets.slice(0, 10)

    return (
        <div className="flex-1 space-y-6 p-8 pt-6">
            <div className="flex items-center justify-between">
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Admin Console</h2>
                    <p className="text-muted-foreground">Platform overview and management</p>
                </div>
                <div className="flex items-center gap-2 text-sm text-muted-foreground">
                    <Clock className="h-4 w-4" />
                    Last updated: {loading ? "..." : new Date().toLocaleTimeString()}
                </div>
            </div>

            {/* Stats Cards */}
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
                <Card className="hover:shadow-md transition-shadow">
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Total Value Locked</CardTitle>
                        <div className="h-8 w-8 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center">
                            <DollarSign className="h-4 w-4 text-green-600" />
                        </div>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">$12,450,000</div>
                        <div className="flex items-center text-xs text-green-600 mt-1">
                            <TrendingUp className="h-3 w-3 mr-1" />
                            +10% from last month
                        </div>
                    </CardContent>
                </Card>
                <Card className="hover:shadow-md transition-shadow">
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Platform Fees (24h)</CardTitle>
                        <div className="h-8 w-8 rounded-full bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center">
                            <DollarSign className="h-4 w-4 text-blue-600" />
                        </div>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">$1,240.00</div>
                        <div className="flex items-center text-xs text-green-600 mt-1">
                            <TrendingUp className="h-3 w-3 mr-1" />
                            +5% from yesterday
                        </div>
                    </CardContent>
                </Card>
                <Card className="hover:shadow-md transition-shadow">
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Gas Tank</CardTitle>
                        <div className="h-8 w-8 rounded-full bg-purple-100 dark:bg-purple-900/30 flex items-center justify-center">
                            <Activity className="h-4 w-4 text-purple-600" />
                        </div>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">4.2 ETH</div>
                        <Badge variant="outline" className="mt-1 text-green-600 border-green-600">Healthy</Badge>
                    </CardContent>
                </Card>
                <Card className="hover:shadow-md transition-shadow">
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Pending Reviews</CardTitle>
                        <div className="h-8 w-8 rounded-full bg-orange-100 dark:bg-orange-900/30 flex items-center justify-center">
                            <FileText className="h-4 w-4 text-orange-600" />
                        </div>
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{pendingAssets.length}</div>
                        <p className="text-xs text-muted-foreground mt-1">Awaiting action</p>
                    </CardContent>
                </Card>
            </div>

            {/* Main Content: Risk Feed and Review Center Side by Side */}
            <div className="grid gap-6 lg:grid-cols-2">
                {/* Risk Feed */}
                <Card className="flex flex-col">
                    <CardHeader className="pb-3">
                        <div className="flex items-center justify-between">
                            <CardTitle className="flex items-center gap-2 text-lg">
                                <Shield className="h-5 w-5 text-yellow-500" />
                                Real-time Risk Feed
                            </CardTitle>
                            <Badge variant="secondary">{riskLogs.length} alerts</Badge>
                        </div>
                    </CardHeader>
                    <CardContent className="flex-1">
                        <div className="space-y-3">
                            {riskLogs.map((log) => (
                                <div key={log.id} className="flex items-center justify-between p-3 border rounded-lg bg-muted/30 hover:bg-muted/50 transition-colors">
                                    <div className="flex items-center gap-3">
                                        <div className={`w-2 h-2 rounded-full flex-shrink-0 ${log.status === 'blocked' ? 'bg-red-500' :
                                            log.status === 'warning' ? 'bg-orange-500' : 'bg-blue-500'
                                            }`} />
                                        <span className="text-sm">{log.message}</span>
                                    </div>
                                    <span className="text-xs text-muted-foreground whitespace-nowrap ml-4">{log.time}</span>
                                </div>
                            ))}
                        </div>
                    </CardContent>
                </Card>

                {/* Review Center */}
                <Card className="flex flex-col">
                    <CardHeader className="pb-3">
                        <div className="flex items-center justify-between">
                            <CardTitle className="flex items-center gap-2 text-lg">
                                <FileText className="h-5 w-5 text-primary" />
                                Review Center
                            </CardTitle>
                            {pendingAssets.length > 10 && (
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    className="text-xs"
                                    onClick={() => router.push('/admin/approvals')}
                                >
                                    View All ({pendingAssets.length})
                                    <ArrowRight className="h-3 w-3 ml-1" />
                                </Button>
                            )}
                        </div>
                    </CardHeader>
                    <CardContent className="flex-1">
                        {loading ? (
                            <div className="flex justify-center py-8">
                                <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
                            </div>
                        ) : recentPendingAssets.length === 0 ? (
                            <div className="flex flex-col items-center justify-center py-8 text-center">
                                <div className="h-12 w-12 rounded-full bg-muted flex items-center justify-center mb-3">
                                    <FileText className="h-6 w-6 text-muted-foreground" />
                                </div>
                                <p className="text-sm text-muted-foreground">No pending reviews</p>
                                <p className="text-xs text-muted-foreground mt-1">All caught up!</p>
                            </div>
                        ) : (
                            <div className="space-y-3">
                                {recentPendingAssets.map((asset) => (
                                    <div
                                        key={asset.id}
                                        className="flex items-center justify-between p-3 border rounded-lg hover:bg-muted/50 transition-colors cursor-pointer group"
                                        onClick={() => router.push(`/admin/approvals?id=${asset.id}`)}
                                    >
                                        <div className="flex-1 min-w-0">
                                            <p className="text-sm font-medium truncate group-hover:text-primary transition-colors">
                                                {asset.name}
                                            </p>
                                            <p className="text-xs text-muted-foreground">
                                                {asset.owner_address.slice(0, 6)}...{asset.owner_address.slice(-4)}
                                            </p>
                                        </div>
                                        <Button size="sm" variant="outline" className="ml-3 flex-shrink-0">
                                            Review
                                        </Button>
                                    </div>
                                ))}
                            </div>
                        )}
                    </CardContent>
                </Card>
            </div>
        </div>
    )
}
