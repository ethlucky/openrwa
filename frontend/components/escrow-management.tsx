"use client"

import { useState, useEffect } from "react"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import { Progress } from "@/components/ui/progress"
import { getEscrowStatus, configureEscrow, cancelSale, finalizeEscrowSale, EscrowStatus } from "@/lib/api"
import { toast } from "sonner"
import { AlertCircle, Check, X, Play, Clock, Settings } from "lucide-react"
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from "@/components/ui/dialog"

interface EscrowManagementProps {
    assetId: number
    assetName: string
}

export function EscrowManagement({ assetId, assetName }: EscrowManagementProps) {
    const [escrow, setEscrow] = useState<EscrowStatus | null>(null)
    const [loading, setLoading] = useState(true)
    const [configOpen, setConfigOpen] = useState(false)
    const [processing, setProcessing] = useState(false)

    // Config form state
    const [softCap, setSoftCap] = useState("70000")
    const [hardCap, setHardCap] = useState("100000")
    const [startDate, setStartDate] = useState("")
    const [endDate, setEndDate] = useState("")
    const [minInvestment, setMinInvestment] = useState("100")
    const [maxInvestment, setMaxInvestment] = useState("50000")

    useEffect(() => {
        loadEscrowStatus()
    }, [assetId])

    const loadEscrowStatus = async () => {
        try {
            const data = await getEscrowStatus(assetId)
            setEscrow(data)
        } catch (error) {
            console.error("Failed to load escrow status:", error)
        } finally {
            setLoading(false)
        }
    }

    const handleConfigure = async () => {
        if (!startDate || !endDate) {
            toast.error("Please set start and end dates")
            return
        }

        setProcessing(true)
        try {
            await configureEscrow(assetId, {
                soft_cap: softCap,
                hard_cap: hardCap,
                start_time: new Date(startDate).toISOString(),
                end_time: new Date(endDate).toISOString(),
                min_investment: minInvestment,
                max_investment: maxInvestment,
            })
            toast.success("Escrow configured successfully!")
            setConfigOpen(false)
            loadEscrowStatus()
        } catch (error) {
            console.error("Failed to configure escrow:", error)
            toast.error("Failed to configure escrow")
        } finally {
            setProcessing(false)
        }
    }

    const handleCancel = async () => {
        if (!confirm("Are you sure you want to cancel this sale? Investors will be able to request refunds.")) {
            return
        }

        setProcessing(true)
        try {
            await cancelSale(assetId)
            toast.success("Sale cancelled. Refunds are now available.")
            loadEscrowStatus()
        } catch (error) {
            console.error("Failed to cancel sale:", error)
            toast.error("Failed to cancel sale")
        } finally {
            setProcessing(false)
        }
    }

    const handleFinalize = async () => {
        if (!confirm("Are you sure you want to finalize this sale? Funds will be transferred to the custodian.")) {
            return
        }

        setProcessing(true)
        try {
            await finalizeEscrowSale(assetId)
            toast.success("Sale finalized successfully!")
            loadEscrowStatus()
        } catch (error) {
            console.error("Failed to finalize sale:", error)
            toast.error("Failed to finalize sale")
        } finally {
            setProcessing(false)
        }
    }

    const getStatusBadge = () => {
        if (!escrow) return null

        switch (escrow.status) {
            case 'not_started':
                return <Badge variant="secondary"><Clock className="w-3 h-3 mr-1" /> Not Started</Badge>
            case 'active':
                return <Badge className="bg-blue-500"><Play className="w-3 h-3 mr-1" /> Active</Badge>
            case 'soft_cap_reached':
                return <Badge className="bg-green-500"><Check className="w-3 h-3 mr-1" /> Soft Cap Reached</Badge>
            case 'finalized':
                return <Badge className="bg-purple-500"><Check className="w-3 h-3 mr-1" /> Finalized</Badge>
            case 'cancelled':
                return <Badge variant="destructive"><X className="w-3 h-3 mr-1" /> Cancelled</Badge>
            default:
                return null
        }
    }

    const formatAmount = (val: string) => {
        const num = parseFloat(val)
        return `$${num.toLocaleString()}`
    }

    if (loading) {
        return (
            <Card className="animate-pulse">
                <CardContent className="p-6">
                    <div className="h-4 bg-muted rounded w-1/3 mb-4" />
                </CardContent>
            </Card>
        )
    }

    return (
        <Card>
            <CardHeader>
                <div className="flex items-center justify-between">
                    <div>
                        <CardTitle className="text-lg">Escrow Management</CardTitle>
                        <CardDescription>Configure and manage the fundraising for {assetName}</CardDescription>
                    </div>
                    {getStatusBadge()}
                </div>
            </CardHeader>
            <CardContent className="space-y-4">
                {/* Status Display */}
                {escrow && escrow.status !== 'not_started' && (
                    <div className="space-y-3">
                        <div className="flex justify-between text-sm">
                            <span>Raised: {formatAmount(escrow.total_raised)}</span>
                            <span>Target: {formatAmount(escrow.hard_cap)}</span>
                        </div>
                        <Progress value={escrow.progress} className="h-2" />
                        <div className="grid grid-cols-3 gap-2 text-center text-sm">
                            <div>
                                <p className="text-muted-foreground">Soft Cap</p>
                                <p className="font-medium">{formatAmount(escrow.soft_cap)}</p>
                            </div>
                            <div>
                                <p className="text-muted-foreground">Investors</p>
                                <p className="font-medium">{escrow.investor_count}</p>
                            </div>
                            <div>
                                <p className="text-muted-foreground">Progress</p>
                                <p className="font-medium">{escrow.progress.toFixed(1)}%</p>
                            </div>
                        </div>
                    </div>
                )}

                {/* Action Buttons */}
                <div className="flex gap-2 pt-2">
                    {(!escrow || escrow.status === 'not_started') && (
                        <Dialog open={configOpen} onOpenChange={setConfigOpen}>
                            <DialogTrigger asChild>
                                <Button className="flex-1">
                                    <Settings className="w-4 h-4 mr-2" />
                                    Configure & Start Sale
                                </Button>
                            </DialogTrigger>
                            <DialogContent>
                                <DialogHeader>
                                    <DialogTitle>Configure Escrow</DialogTitle>
                                    <DialogDescription>Set up the fundraising parameters for {assetName}</DialogDescription>
                                </DialogHeader>
                                <div className="grid gap-4 py-4">
                                    <div className="grid grid-cols-2 gap-4">
                                        <div className="space-y-2">
                                            <Label>Soft Cap ($)</Label>
                                            <Input
                                                type="number"
                                                value={softCap}
                                                onChange={(e) => setSoftCap(e.target.value)}
                                            />
                                        </div>
                                        <div className="space-y-2">
                                            <Label>Hard Cap ($)</Label>
                                            <Input
                                                type="number"
                                                value={hardCap}
                                                onChange={(e) => setHardCap(e.target.value)}
                                            />
                                        </div>
                                    </div>
                                    <div className="grid grid-cols-2 gap-4">
                                        <div className="space-y-2">
                                            <Label>Start Date</Label>
                                            <Input
                                                type="datetime-local"
                                                value={startDate}
                                                onChange={(e) => setStartDate(e.target.value)}
                                            />
                                        </div>
                                        <div className="space-y-2">
                                            <Label>End Date</Label>
                                            <Input
                                                type="datetime-local"
                                                value={endDate}
                                                onChange={(e) => setEndDate(e.target.value)}
                                            />
                                        </div>
                                    </div>
                                    <div className="grid grid-cols-2 gap-4">
                                        <div className="space-y-2">
                                            <Label>Min Investment ($)</Label>
                                            <Input
                                                type="number"
                                                value={minInvestment}
                                                onChange={(e) => setMinInvestment(e.target.value)}
                                            />
                                        </div>
                                        <div className="space-y-2">
                                            <Label>Max Investment ($)</Label>
                                            <Input
                                                type="number"
                                                value={maxInvestment}
                                                onChange={(e) => setMaxInvestment(e.target.value)}
                                            />
                                        </div>
                                    </div>
                                </div>
                                <DialogFooter>
                                    <Button variant="outline" onClick={() => setConfigOpen(false)}>Cancel</Button>
                                    <Button onClick={handleConfigure} disabled={processing}>
                                        {processing ? "Starting..." : "Start Sale"}
                                    </Button>
                                </DialogFooter>
                            </DialogContent>
                        </Dialog>
                    )}

                    {escrow && (escrow.status === 'active' || escrow.status === 'soft_cap_reached') && (
                        <>
                            <Button variant="destructive" onClick={handleCancel} disabled={processing} className="flex-1">
                                <X className="w-4 h-4 mr-2" />
                                Cancel Sale
                            </Button>
                            {escrow.can_finalize && (
                                <Button className="flex-1 bg-green-600 hover:bg-green-700" onClick={handleFinalize} disabled={processing}>
                                    <Check className="w-4 h-4 mr-2" />
                                    Finalize Sale
                                </Button>
                            )}
                        </>
                    )}

                    {escrow?.status === 'finalized' && (
                        <div className="w-full text-center py-2 text-sm text-muted-foreground">
                            Sale completed. Funds transferred to custodian.
                        </div>
                    )}

                    {escrow?.status === 'cancelled' && (
                        <div className="w-full text-center py-2 text-sm text-red-500 flex items-center justify-center gap-2">
                            <AlertCircle className="w-4 h-4" />
                            Sale cancelled. Refunds available for investors.
                        </div>
                    )}
                </div>
            </CardContent>
        </Card>
    )
}
