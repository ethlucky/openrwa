"use client"

import { useEffect, useState } from "react"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { toast } from "sonner"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Loader2, ArrowLeft, Save, Globe, PauseCircle, PlayCircle, Wallet, Copy } from "lucide-react"
import { Separator } from "@/components/ui/separator"
import { getAssetById, updateSalesConfig, publishAsset, finalizeSale, pauseAsset, unpauseAsset, getAssetBalance, Asset } from "@/lib/api"
import { format } from "date-fns"
import { useWriteContract, useWaitForTransactionReceipt } from "wagmi"
import { parseUnits } from "viem"
import { REAL_ESTATE_TOKEN_ABI } from "@/lib/abis/real-estate-token-abi"
import { CONTRACTS } from "@/lib/contracts"
import { EscrowManagement } from "@/components/escrow-management"

export default function AssetManagementPage() {
    const router = useRouter()
    const params = useParams()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [publishing, setPublishing] = useState(false)
    const [pausing, setPausing] = useState(false)
    const [isPublishModalOpen, setIsPublishModalOpen] = useState(false)
    const [isPauseModalOpen, setIsPauseModalOpen] = useState(false)
    const [isFinalizeModalOpen, setIsFinalizeModalOpen] = useState(false)
    const [contractBalance, setContractBalance] = useState("0")
    const [finalizeReason, setFinalizeReason] = useState("")

    const [finalizeAmount, setFinalizeAmount] = useState("")

    // Sourcing Fee State
    const [sourcingFeeAmount, setSourcingFeeAmount] = useState("")
    const [feeRecipient, setFeeRecipient] = useState("")
    const [isFeeModalOpen, setIsFeeModalOpen] = useState(false)

    // Wagmi hooks
    const { writeContract, data: txHash, isPending: isWritePending } = useWriteContract()
    const { isLoading: isTxLoading, isSuccess: isTxSuccess } = useWaitForTransactionReceipt({ hash: txHash })

    useEffect(() => {
        if (isTxSuccess) {
            toast.success("Transaction confirmed successfully")
            setIsFeeModalOpen(false)
            loadAsset() // Refresh balance
        }
    }, [isTxSuccess])

    // Form state
    const [startDate, setStartDate] = useState<Date>()
    const [endDate, setEndDate] = useState<Date>()
    const [minInvestment, setMinInvestment] = useState("50")
    const [maxInvestment, setMaxInvestment] = useState("10000")
    const [paymentToken, setPaymentToken] = useState("USDC")

    useEffect(() => {
        if (params.id) {
            loadAsset()
        }
    }, [params.id])

    const loadAsset = async () => {
        try {
            const data = await getAssetById(parseInt(params.id as string))
            setAsset(data)
            if (data.start_date) setStartDate(new Date(data.start_date))
            if (data.end_date) setEndDate(new Date(data.end_date))
            if (data.min_investment) setMinInvestment(data.min_investment)
            if (data.max_investment) setMaxInvestment(data.max_investment)
            if (data.payment_token) setPaymentToken(data.payment_token)

            // Load balance
            try {
                const balanceData = await getAssetBalance(data.id)
                setContractBalance(balanceData.balance || "0")
            } catch (e) {
                console.error("Failed to load balance", e)
            }
        } catch (error) {
            toast.error("Failed to load asset")
        } finally {
            setLoading(false)
        }
    }



    const handlePublish = async () => {
        if (!startDate || !endDate) {
            toast.error("Please select start and end dates")
            return
        }

        setPublishing(true)
        try {
            // 1. Save Configuration
            await updateSalesConfig(parseInt(params.id as string), {
                startDate: startDate.toISOString(),
                endDate: endDate.toISOString(),
                minInvestment,
                maxInvestment,
                paymentToken,
                chainID: 137 // Polygon Mainnet
            })

            // 2. Publish Asset
            await publishAsset(parseInt(params.id as string))

            toast.success("Asset published successfully")
            setIsPublishModalOpen(false)
            router.push("/admin/management")
        } catch (error) {
            console.error(error)
            toast.error("Failed to publish asset")
        } finally {
            setPublishing(false)
        }
    }

    const handlePauseClick = () => {
        setIsPauseModalOpen(true)
    }

    const confirmPause = async () => {
        if (!asset) return
        setPausing(true)
        try {
            if (asset.sales_status === "paused") {
                await unpauseAsset(asset.id)
                toast.success("Asset fundraising resumed")
            } else {
                await pauseAsset(asset.id)
                toast.success("Asset fundraising paused")
            }
            loadAsset()
            setIsPauseModalOpen(false)
        } catch (error) {
            toast.error("Failed to update asset status")
        } finally {
            setPausing(false)
        }
    }

    const [finalizing, setFinalizing] = useState(false)

    const handleFinalizeClick = () => {
        setIsFinalizeModalOpen(true)
    }

    const confirmFinalize = async () => {
        if (!finalizeAmount || parseFloat(finalizeAmount) <= 0) {
            toast.error("Please enter a valid amount")
            return
        }
        if (parseFloat(finalizeAmount) > parseFloat(contractBalance)) {
            toast.error("Amount cannot exceed contract balance")
            return
        }

        setFinalizing(true)
        try {
            await finalizeSale(parseInt(params.id as string), finalizeAmount, finalizeReason)
            toast.success("Sale finalized successfully")
            loadAsset()
            setIsFinalizeModalOpen(false)
        } catch (error) {
            toast.error("Failed to finalize sale")
        } finally {
            setFinalizing(false)
        }
    }
    const handleWithdrawFee = async () => {
        if (!asset || !asset.token_address) return
        if (!sourcingFeeAmount || parseFloat(sourcingFeeAmount) <= 0) {
            toast.error("Please enter a valid amount")
            return
        }
        if (!feeRecipient) {
            toast.error("Please enter a recipient address")
            return
        }

        try {
            const amountInWei = parseUnits(sourcingFeeAmount, 6) // Assuming 6 decimals for Payment Token (USDC/USDT)
            // Note: In production, fetch decimals dynamically

            writeContract({
                address: asset.token_address as `0x${string}`,
                abi: REAL_ESTATE_TOKEN_ABI,
                functionName: 'withdrawFee',
                args: [feeRecipient as `0x${string}`, amountInWei]
            })
        } catch (error) {
            console.error(error)
            toast.error("Failed to initiate fee withdrawal")
        }
    }

    if (loading) return <div className="flex justify-center p-8"><Loader2 className="animate-spin" /></div>
    if (!asset) return <div className="p-8">Asset not found</div>

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center gap-4">
                <Button variant="ghost" size="icon" onClick={() => router.back()}>
                    <ArrowLeft className="h-4 w-4" />
                </Button>
                <h2 className="text-3xl font-bold tracking-tight">Manage Asset: {asset.name}</h2>
            </div>

            <div className="grid gap-6 lg:grid-cols-3">
                {/* Main Fundraising Management Card */}
                <div className="lg:col-span-2 space-y-6">
                    <Card>
                        <CardHeader className="pb-4">
                            <div className="flex items-center justify-between">
                                <div>
                                    <CardTitle className="text-xl">Fundraising Management</CardTitle>
                                    <CardDescription>Configure and manage the token sale for this asset</CardDescription>
                                </div>
                                <div className={`px-3 py-1.5 rounded-full text-xs font-semibold ${asset.sales_status === "fundraising" || asset.sales_status === "live" ? "bg-green-500/20 text-green-400 border border-green-500/30" :
                                        asset.sales_status === "paused" ? "bg-yellow-500/20 text-yellow-400 border border-yellow-500/30" :
                                            asset.sales_status === "completed" || asset.sales_status === "finalized" ? "bg-blue-500/20 text-blue-400 border border-blue-500/30" :
                                                asset.sales_status === "scheduled" ? "bg-purple-500/20 text-purple-400 border border-purple-500/30" :
                                                    "bg-muted text-muted-foreground border border-border"
                                    }`}>
                                    {asset.sales_status === "fundraising" ? "● Fundraising" :
                                        asset.sales_status === "live" ? "● Live" :
                                            asset.sales_status === "paused" ? "◐ Paused" :
                                                asset.sales_status === "completed" || asset.sales_status === "finalized" ? "✓ Completed" :
                                                    asset.sales_status === "scheduled" ? "◷ Scheduled" :
                                                        "○ Draft"}
                                </div>
                            </div>
                        </CardHeader>
                        <CardContent className="space-y-6">
                            {/* Progress Section */}
                            <div className="rounded-xl border bg-gradient-to-br from-muted/50 to-muted/20 p-5">
                                <div className="flex justify-between items-end mb-3">
                                    <div>
                                        <p className="text-sm text-muted-foreground mb-1">Amount Raised</p>
                                        <p className="text-3xl font-bold">${parseFloat(contractBalance || "0").toLocaleString()}</p>
                                    </div>
                                    <div className="text-right">
                                        <p className="text-sm text-muted-foreground mb-1">Target</p>
                                        <p className="text-xl font-semibold">${(asset.tokenomics?.hard_cap || 0).toLocaleString()}</p>
                                    </div>
                                </div>
                                <div className="h-3 bg-background/50 rounded-full overflow-hidden mb-4">
                                    <div
                                        className="h-full bg-gradient-to-r from-primary to-primary/70 rounded-full transition-all duration-500"
                                        style={{ width: `${Math.min(100, (parseFloat(contractBalance || "0") / (Number(asset.tokenomics?.hard_cap) || 1)) * 100)}%` }}
                                    />
                                </div>
                                <div className="grid grid-cols-3 gap-4 text-center">
                                    <div className="p-3 rounded-lg bg-background/50">
                                        <p className="text-2xl font-bold text-primary">{((parseFloat(contractBalance || "0") / (Number(asset.tokenomics?.hard_cap) || 1)) * 100).toFixed(1)}%</p>
                                        <p className="text-xs text-muted-foreground">Progress</p>
                                    </div>
                                    <div className="p-3 rounded-lg bg-background/50">
                                        <p className="text-2xl font-bold">${(asset.tokenomics?.soft_cap || 0).toLocaleString()}</p>
                                        <p className="text-xs text-muted-foreground">Soft Cap</p>
                                    </div>
                                    <div className="p-3 rounded-lg bg-background/50">
                                        <p className="text-2xl font-bold">{paymentToken}</p>
                                        <p className="text-xs text-muted-foreground">Currency</p>
                                    </div>
                                </div>
                            </div>

                            <Separator />

                            {/* Configuration Section */}
                            <div className="space-y-4">
                                <h3 className="text-sm font-semibold text-muted-foreground uppercase tracking-wide">Sale Configuration</h3>
                                <div className="grid grid-cols-2 gap-4">
                                    <div className="space-y-2">
                                        <Label className="text-xs">Start Date</Label>
                                        <Input
                                            type="datetime-local"
                                            value={startDate ? format(startDate, "yyyy-MM-dd'T'HH:mm") : ""}
                                            onChange={e => setStartDate(new Date(e.target.value))}
                                            className="h-9"
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs">End Date</Label>
                                        <Input
                                            type="datetime-local"
                                            value={endDate ? format(endDate, "yyyy-MM-dd'T'HH:mm") : ""}
                                            onChange={e => setEndDate(new Date(e.target.value))}
                                            className="h-9"
                                        />
                                    </div>
                                </div>
                                <div className="grid grid-cols-3 gap-4">
                                    <div className="space-y-2">
                                        <Label className="text-xs">Min Investment</Label>
                                        <Input value={minInvestment} onChange={e => setMinInvestment(e.target.value)} className="h-9" />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs">Max Investment</Label>
                                        <Input value={maxInvestment} onChange={e => setMaxInvestment(e.target.value)} className="h-9" />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs">Payment Token</Label>
                                        <Select value={paymentToken} onValueChange={setPaymentToken}>
                                            <SelectTrigger className="h-9">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectContent>
                                                <SelectItem value="USDC">USDC</SelectItem>
                                                <SelectItem value="USDT">USDT</SelectItem>
                                                <SelectItem value="ETH">ETH</SelectItem>
                                            </SelectContent>
                                        </Select>
                                    </div>
                                </div>
                            </div>

                            <Separator />

                            {/* Action Buttons */}
                            <div className="flex gap-3">
                                {asset.sales_status === "fundraising" || asset.sales_status === "scheduled" || asset.sales_status === "paused" ? (
                                    <>
                                        <Button
                                            onClick={handlePauseClick}
                                            disabled={pausing}
                                            className="flex-1"
                                            variant={asset.sales_status === "paused" ? "default" : "outline"}
                                        >
                                            {pausing ? (
                                                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                                            ) : asset.sales_status === "paused" ? (
                                                <PlayCircle className="mr-2 h-4 w-4" />
                                            ) : (
                                                <PauseCircle className="mr-2 h-4 w-4" />
                                            )}
                                            {asset.sales_status === "paused" ? "Resume" : "Pause"}
                                        </Button>
                                        <Button
                                            onClick={handleFinalizeClick}
                                            disabled={finalizing || asset.sales_status === "paused"}
                                            className="flex-1"
                                            variant="destructive"
                                        >
                                            {finalizing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                                            Finalize Sale
                                        </Button>
                                    </>
                                ) : (
                                    <Button
                                        onClick={() => setIsPublishModalOpen(true)}
                                        disabled={publishing}
                                        className="w-full"
                                        variant="default"
                                    >
                                        {publishing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                                        <Globe className="mr-2 h-4 w-4" />
                                        Publish to Marketplace
                                    </Button>
                                )}
                            </div>
                        </CardContent>
                    </Card>
                </div>

                {/* Right Column - Blockchain Info */}
                <div className="space-y-6">
                    {asset.token_address && (
                        <Card>
                            <CardHeader className="pb-3">
                                <CardTitle className="text-base">Blockchain Details</CardTitle>
                            </CardHeader>
                            <CardContent className="space-y-4">
                                <div className="space-y-2">
                                    <Label className="text-xs text-muted-foreground">Contract Address</Label>
                                    <div className="flex items-center gap-2">
                                        <div className="font-mono text-xs bg-muted p-2 rounded border flex-1 truncate">
                                            {asset.token_address}
                                        </div>
                                        <Button
                                            variant="outline"
                                            size="icon"
                                            className="h-8 w-8 shrink-0"
                                            onClick={() => {
                                                navigator.clipboard.writeText(asset.token_address)
                                                toast.success("Address copied")
                                            }}
                                        >
                                            <Copy className="h-3 w-3" />
                                        </Button>
                                    </div>
                                </div>

                                {asset.tokenomics && (
                                    <div className="space-y-3 pt-2">
                                        <div className="flex justify-between text-sm">
                                            <span className="text-muted-foreground">Symbol</span>
                                            <span className="font-medium">{asset.tokenomics.token_symbol}</span>
                                        </div>
                                        <div className="flex justify-between text-sm">
                                            <span className="text-muted-foreground">Total Supply</span>
                                            <span className="font-medium">{asset.tokenomics.total_supply?.toLocaleString()}</span>
                                        </div>
                                        <div className="flex justify-between text-sm">
                                            <span className="text-muted-foreground">Token Price</span>
                                            <span className="font-medium">${asset.tokenomics.token_price}</span>
                                        </div>
                                        <div className="flex justify-between text-sm">
                                            <span className="text-muted-foreground">Network</span>
                                            <span className="font-medium">Polygon Amoy</span>
                                        </div>
                                    </div>
                                )}
                            </CardContent>
                        </Card>
                    )}

                    {/* Quick Stats Card */}
                    <Card className="bg-gradient-to-br from-primary/10 to-primary/5 border-primary/20">
                        <CardContent className="pt-6">
                            <div className="space-y-4">
                                <div className="flex items-center justify-between">
                                    <span className="text-sm text-muted-foreground">Contract Balance</span>
                                    <Wallet className="h-4 w-4 text-primary" />
                                </div>
                                <div className="text-3xl font-bold text-primary">
                                    ${parseFloat(contractBalance || "0").toLocaleString()}
                                </div>
                                <p className="text-xs text-muted-foreground">
                                    Funds locked in smart contract
                                </p>
                            </div>
                        </CardContent>
                    </Card>
                </div>
            </div>

            <Dialog open={isPublishModalOpen} onOpenChange={setIsPublishModalOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Confirm Publication</DialogTitle>
                        <DialogDescription>
                            You are about to publish asset <strong>{asset.name}</strong>.
                            Once published, it will be visible to users in the marketplace.
                            Fundraising will automatically start on <strong>{startDate ? format(startDate, "yyyy-MM-dd HH:mm") : "N/A"}</strong>.
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setIsPublishModalOpen(false)}>Cancel</Button>
                        <Button onClick={handlePublish} disabled={publishing}>
                            {publishing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                            Confirm Publish
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={isPauseModalOpen} onOpenChange={setIsPauseModalOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{asset.sales_status === "paused" ? "Resume Fundraising?" : "Pause Fundraising?"}</DialogTitle>
                        <DialogDescription>
                            {asset.sales_status === "paused"
                                ? "Are you sure you want to resume fundraising? Investors will be able to invest again."
                                : "Are you sure you want to pause fundraising? This will prevent any new investments until you resume."}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setIsPauseModalOpen(false)}>Cancel</Button>
                        <Button
                            onClick={confirmPause}
                            disabled={pausing}
                            variant={asset.sales_status === "paused" ? "default" : "destructive"}
                        >
                            {pausing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                            {asset.sales_status === "paused" ? "Confirm Resume" : "Confirm Pause"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={isFinalizeModalOpen} onOpenChange={setIsFinalizeModalOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Finalize Sale & Release Funds?</DialogTitle>
                        <DialogDescription>
                            Are you sure you want to finalize the sale? This action will:
                        </DialogDescription>
                    </DialogHeader>
                    <div className="space-y-4">
                        <ul className="list-disc list-inside space-y-1 text-sm text-muted-foreground">
                            <li>Stop any further investments</li>
                            <li>Transfer all collected funds ({contractBalance} {paymentToken}) to the custodian</li>
                            <li>Mark the asset sale as closed</li>
                        </ul>
                        <div className="space-y-2">
                            <Label htmlFor="finalizeAmount">Amount to Withdraw ({paymentToken})</Label>
                            <Input
                                id="finalizeAmount"
                                type="number"
                                placeholder={`Max: ${contractBalance}`}
                                value={finalizeAmount}
                                onChange={(e) => setFinalizeAmount(e.target.value)}
                            />
                            <p className="text-xs text-muted-foreground">
                                Available Balance: {contractBalance} {paymentToken}
                            </p>
                        </div>
                        <div className="space-y-2">
                            <Label htmlFor="finalizeReason">Reason for Finalization</Label>
                            <Input
                                id="finalizeReason"
                                placeholder="e.g., Funding goal reached, Sale period ended..."
                                value={finalizeReason}
                                onChange={(e) => setFinalizeReason(e.target.value)}
                            />
                        </div>
                        <div className="p-3 bg-yellow-500/10 text-yellow-600 dark:text-yellow-400 rounded-md text-sm border border-yellow-500/20">
                            <strong>Warning:</strong> This action cannot be undone.
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setIsFinalizeModalOpen(false)}>Cancel</Button>
                        <Button
                            onClick={confirmFinalize}
                            disabled={finalizing}
                            variant="destructive"
                        >
                            {finalizing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                            Confirm Finalize
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div >
    )
}
