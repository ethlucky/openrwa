"use client"

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Shield, FileSignature, CheckCircle, DollarSign } from "lucide-react"
import Link from "next/link"

import { getAssets, getPendingExpenseRequests, Asset, ExpenseRequest } from "@/lib/api"
import { useEffect, useState } from "react"


export default function CustodianDashboard() {
    const [assets, setAssets] = useState<Asset[]>([])
    const [expenseRequests, setExpenseRequests] = useState<ExpenseRequest[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        const fetchData = async () => {
            try {
                const [assetsData, expensesData] = await Promise.all([
                    getAssets(),
                    getPendingExpenseRequests()
                ])
                setAssets(assetsData)
                setExpenseRequests(expensesData)
            } catch (error) {
                console.error("Failed to fetch data:", error)
            } finally {
                setLoading(false)
            }
        }

        fetchData()
    }, [])

    const pendingAssets = assets.filter(asset => asset.status === 'pending_custodian')
    const totalAssetsValue = assets.length // For MVP, just counting assets. In real app, sum(NAV * supply)

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Custodian Portal</h2>
            </div>

            {/* Stats Cards */}
            <div className="grid gap-4 md:grid-cols-3">
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Assets Under Custody</CardTitle>
                        <Shield className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{assets.length}</div>
                        <p className="text-xs text-muted-foreground">Total assets tracked</p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Pending Actions</CardTitle>
                        <FileSignature className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{pendingAssets.length + expenseRequests.length}</div>
                        <p className="text-xs text-muted-foreground">
                            {pendingAssets.length} Assets, {expenseRequests.length} Expenses
                        </p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Reserve Ratio</CardTitle>
                        <CheckCircle className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">100%</div>
                        <p className="text-xs text-muted-foreground">Fully backed</p>
                    </CardContent>
                </Card>
            </div>

            {/* Signature Inbox */}
            <Card className="col-span-3">
                <CardHeader>
                    <CardTitle>Notification Center</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="space-y-4">
                        {loading ? (
                            <p>Loading tasks...</p>
                        ) : (pendingAssets.length === 0 && expenseRequests.length === 0) ? (
                            <p className="text-muted-foreground">No pending tasks.</p>
                        ) : (
                            <>
                                {pendingAssets.map((asset) => (
                                    <div key={`asset-${asset.id}`} className="flex items-center justify-between p-4 border rounded-lg hover:bg-muted/50 transition-colors">
                                        <div className="flex items-center gap-4">
                                            <FileSignature className="h-5 w-5 text-blue-600" />
                                            <div>
                                                <div className="flex items-center gap-2">
                                                    <p className="font-medium">New Asset Verification: {asset.name}</p>
                                                    <span className="text-xs bg-red-100 text-red-600 px-2 py-0.5 rounded-full">
                                                        Action Required
                                                    </span>
                                                </div>
                                                <p className="text-sm text-muted-foreground">
                                                    Verify ownership documents for '{asset.name}' ({asset.symbol})
                                                </p>
                                            </div>
                                        </div>
                                        <Button size="sm" variant="secondary" asChild>
                                            <Link href={`/custodian/verification/${asset.id}`}>Verify</Link>
                                        </Button>
                                    </div>
                                ))}

                                {expenseRequests.map((req) => (
                                    <div key={`expense-${req.id}`} className="flex items-center justify-between p-4 border rounded-lg hover:bg-muted/50 transition-colors">
                                        <div className="flex items-center gap-4">
                                            <DollarSign className="h-5 w-5 text-green-600" />
                                            <div>
                                                <div className="flex items-center gap-2">
                                                    <p className="font-medium">Expense Request: {req.purpose}</p>
                                                    <span className="text-xs bg-amber-100 text-amber-600 px-2 py-0.5 rounded-full">
                                                        Approval Needed
                                                    </span>
                                                </div>
                                                <p className="text-sm text-muted-foreground">
                                                    {req.vendor_name} • ${req.amount.toLocaleString()}
                                                </p>
                                            </div>
                                        </div>
                                        <Button size="sm" variant="secondary" asChild>
                                            <Link href={`/custodian/expenses?requestId=${req.id}`}>Review</Link>
                                        </Button>
                                    </div>
                                ))}
                            </>
                        )}
                    </div>
                </CardContent>
            </Card>
        </div>
    )
}
