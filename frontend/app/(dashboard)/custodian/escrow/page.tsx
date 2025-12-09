"use client"

import { useState, useEffect } from "react"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Wallet, ArrowUpRight, ArrowDownLeft, DollarSign, Lock, Loader2 } from "lucide-react"
import { toast } from "sonner"
import api from "@/lib/api"

interface EscrowAccount {
    id: number
    asset: string
    bank: string
    accountNo: string
    balance: string
    status: string
}

interface EscrowTransaction {
    id: number
    type: string
    asset: string
    amount: string
    date: string
    status: string
}

interface DashboardData {
    totalAssets: string
    pendingReleases: string
    escrowAccounts: EscrowAccount[]
    recentTransactions: EscrowTransaction[]
}

export default function CustodianEscrow() {
    const [isReleaseOpen, setIsReleaseOpen] = useState(false)
    const [data, setData] = useState<DashboardData | null>(null)
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        loadData()
    }, [])

    const loadData = async () => {
        try {
            const response = await api.get<DashboardData>('/custodian/escrow')
            setData(response.data)
        } catch (error) {
            console.error("Failed to load escrow data", error)
            toast.error("Failed to load dashboard data")
        } finally {
            setLoading(false)
        }
    }

    const handleRelease = () => {
        setIsReleaseOpen(false)
        toast.success("Funds Released", {
            description: "The funds have been successfully released to the issuer.",
        })
    }

    if (loading) {
        return (
            <div className="flex items-center justify-center h-full p-8">
                <Loader2 className="h-8 w-8 animate-spin" />
            </div>
        )
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Escrow Management</h2>
                <Dialog open={isReleaseOpen} onOpenChange={setIsReleaseOpen}>
                    <DialogTrigger asChild>
                        <Button variant="destructive">
                            <Lock className="mr-2 h-4 w-4" />
                            Release Funds
                        </Button>
                    </DialogTrigger>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>Authorize Fund Release</DialogTitle>
                            <DialogDescription>
                                Release funds from escrow to the issuer's operating account.
                            </DialogDescription>
                        </DialogHeader>
                        <div className="grid gap-4 py-4">
                            <div className="grid grid-cols-4 items-center gap-4">
                                <Label htmlFor="asset" className="text-right">
                                    Asset
                                </Label>
                                <Select>
                                    <SelectTrigger className="col-span-3">
                                        <SelectValue placeholder="Select asset" />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {(data?.escrowAccounts || []).map(acc => (
                                            <SelectItem key={acc.id} value={acc.id.toString()}>{acc.asset}</SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                            <div className="grid grid-cols-4 items-center gap-4">
                                <Label htmlFor="amount" className="text-right">
                                    Amount
                                </Label>
                                <Input id="amount" placeholder="$0.00" className="col-span-3" />
                            </div>
                            <div className="grid grid-cols-4 items-center gap-4">
                                <Label htmlFor="reason" className="text-right">
                                    Reason
                                </Label>
                                <Input id="reason" placeholder="e.g. Construction Milestone" className="col-span-3" />
                            </div>
                        </div>
                        <DialogFooter>
                            <Button variant="destructive" onClick={handleRelease}>Confirm Release</Button>
                        </DialogFooter>
                    </DialogContent>
                </Dialog>
            </div>

            {/* Summary Cards */}
            <div className="grid gap-4 md:grid-cols-2">
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Total Assets in Escrow</CardTitle>
                        <DollarSign className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{data?.totalAssets || "$0.00"}</div>
                        <p className="text-xs text-muted-foreground">Across {(data?.escrowAccounts || []).length} active accounts</p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Pending Releases</CardTitle>
                        <Lock className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{data?.pendingReleases || "$0.00"}</div>
                        <p className="text-xs text-muted-foreground">0 requests pending approval</p>
                    </CardContent>
                </Card>
            </div>

            <div className="grid gap-4 md:grid-cols-7">
                {/* Accounts Table */}
                <Card className="col-span-4">
                    <CardHeader>
                        <CardTitle>Escrow Accounts</CardTitle>
                        <CardDescription>Manage bank accounts held in trust.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Asset</TableHead>
                                    <TableHead>Bank</TableHead>
                                    <TableHead>Balance</TableHead>
                                    <TableHead>Status</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {(data?.escrowAccounts || []).length === 0 ? (
                                    <TableRow>
                                        <TableCell colSpan={4} className="text-center text-muted-foreground">
                                            No active escrow accounts
                                        </TableCell>
                                    </TableRow>
                                ) : (
                                    (data?.escrowAccounts || []).map((account) => (
                                        <TableRow key={account.id}>
                                            <TableCell className="font-medium">
                                                <div className="flex flex-col">
                                                    <span>{account.asset}</span>
                                                    <span className="text-xs text-muted-foreground">{account.accountNo}</span>
                                                </div>
                                            </TableCell>
                                            <TableCell>{account.bank}</TableCell>
                                            <TableCell>{account.balance}</TableCell>
                                            <TableCell>
                                                <Badge variant={account.status === 'Active' ? 'default' : 'secondary'}>
                                                    {account.status}
                                                </Badge>
                                            </TableCell>
                                        </TableRow>
                                    ))
                                )}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>

                {/* Transaction History */}
                <Card className="col-span-3">
                    <CardHeader>
                        <CardTitle>Recent Transactions</CardTitle>
                        <CardDescription>Latest inflows and outflows.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="space-y-8 max-h-[500px] overflow-y-auto pr-2">
                            {(data?.recentTransactions || []).length === 0 ? (
                                <p className="text-sm text-muted-foreground text-center py-4">No recent transactions</p>
                            ) : (
                                (data?.recentTransactions || []).map((tx) => (
                                    <div key={tx.id} className="flex items-center">
                                        <div className={`flex h-9 w-9 items-center justify-center rounded-full border ${tx.type === 'Deposit' ? 'bg-green-100 border-green-200' : 'bg-red-100 border-red-200'
                                            }`}>
                                            {tx.type === 'Deposit' ? (
                                                <ArrowDownLeft className="h-5 w-5 text-green-600" />
                                            ) : (
                                                <ArrowUpRight className="h-5 w-5 text-red-600" />
                                            )}
                                        </div>
                                        <div className="ml-4 space-y-1">
                                            <p className="text-sm font-medium leading-none">{tx.type}</p>
                                            <p className="text-sm text-muted-foreground">{tx.asset}</p>
                                        </div>
                                        <div className="ml-auto text-right">
                                            <p className={`text-sm font-medium ${tx.type === 'Deposit' ? 'text-green-600' : 'text-red-600'}`}>{tx.amount}</p>
                                            <p className="text-xs text-muted-foreground">{tx.date}</p>
                                        </div>
                                    </div>
                                ))
                            )}
                        </div>
                    </CardContent>
                </Card>
            </div>
        </div>
    )
}
