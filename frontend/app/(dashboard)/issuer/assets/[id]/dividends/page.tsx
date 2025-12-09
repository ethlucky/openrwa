"use client"

import React, { useState, useEffect, use } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle, CardDescription, CardFooter } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Loader2, CheckCircle2, XCircle, Upload, DollarSign, ArrowLeft, Eye, ExternalLink, History } from "lucide-react"
import { useAccount, useWriteContract, useWaitForTransactionReceipt } from "wagmi"
import { getAssetById, Asset, uploadFile, getAssetDividends, DividendDistribution, recordDividendDistribution } from "@/lib/api"
import { toast } from "sonner"
import { parseUnits } from "viem"
import { ERC20_ABI } from "@/lib/abis/erc20-abi"
import { DIVIDEND_DISTRIBUTOR_ABI } from "@/lib/abis/dividend-distributor-abi"
import { CONTRACTS } from "@/lib/contracts"
import Link from "next/link"

export default function DividendDistributionPage({ params }: { params: Promise<{ id: string }> }) {
    const { id } = use(params)
    const router = useRouter()
    const { address } = useAccount()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [title, setTitle] = useState("")
    const [distributableCash, setDistributableCash] = useState("")

    // Dividend distribution state
    const [bankStatement, setBankStatement] = useState<File | null>(null)
    const [uploading, setUploading] = useState(false)
    const [uploadedFileUrl, setUploadedFileUrl] = useState<string>("")
    const [isDistributing, setIsDistributing] = useState(false)
    const [currentStep, setCurrentStep] = useState<'idle' | 'approving' | 'depositing' | 'success' | 'error'>('idle')

    // History state
    const [dividends, setDividends] = useState<DividendDistribution[]>([])
    const [historyLoading, setHistoryLoading] = useState(true)
    const [selectedDividend, setSelectedDividend] = useState<DividendDistribution | null>(null)

    // Wagmi hooks
    const { writeContract, data: txHash } = useWriteContract()
    const { isSuccess: isTxSuccess } = useWaitForTransactionReceipt({ hash: txHash })

    const fetchData = async () => {
        try {
            const [assetData, dividendsData] = await Promise.all([
                getAssetById(parseInt(id)),
                getAssetDividends(parseInt(id))
            ])
            setAsset(assetData)
            setDividends(dividendsData)
        } catch (error) {
            console.error("Failed to fetch data:", error)
            toast.error("Failed to load asset details")
        } finally {
            setLoading(false)
            setHistoryLoading(false)
        }
    }

    useEffect(() => {
        fetchData()
    }, [id])

    // Handle transaction flow
    useEffect(() => {
        if (isTxSuccess && currentStep === 'approving' && asset) {
            setCurrentStep('depositing')
            toast.success('USDC approved! Now depositing dividend...')

            const depositDividend = async () => {
                try {
                    const amountInWei = parseUnits(distributableCash, 6)
                    const totalSupply = asset.tokenomics?.total_supply || '0'
                    const totalSupplyBigInt = parseUnits(totalSupply, 18)

                    toast.info('Step 2/2: Depositing dividend...')
                    writeContract({
                        address: CONTRACTS.DIVIDEND_DISTRIBUTOR as `0x${string}`,
                        abi: DIVIDEND_DISTRIBUTOR_ABI,
                        functionName: 'depositDividend',
                        args: [
                            asset.token_address as `0x${string}`,
                            amountInWei,
                            totalSupplyBigInt
                        ]
                    })
                } catch (error: any) {
                    console.error('Deposit error:', error)
                    toast.error(error.message || 'Failed to deposit dividend')
                    setCurrentStep('error')
                    setIsDistributing(false)
                }
            }
            depositDividend()
        } else if (isTxSuccess && currentStep === 'depositing') {
            const finishDistribution = async () => {
                try {
                    await recordDividendDistribution(parseInt(id), {
                        title: title,
                        amount: distributableCash,
                        tx_hash: txHash || ""
                    })

                    setCurrentStep('success')
                    toast.success('Dividend distributed and recorded successfully!')
                    setIsDistributing(false)
                    setDistributableCash('')
                    setTitle('')
                    setBankStatement(null)
                    setUploadedFileUrl('')
                    setCurrentStep('idle')
                    // Refresh history
                    fetchData()
                } catch (error) {
                    console.error("Failed to record dividend:", error)
                    toast.warning("Dividend distributed on-chain but failed to save record. Please contact support.")
                    setCurrentStep('idle') // Or success with warning?
                    setIsDistributing(false)
                }
            }
            finishDistribution()
        }
    }, [isTxSuccess, currentStep, asset, distributableCash, writeContract, title, id, txHash])

    const handleFileUpload = async (event: React.ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0]
        if (!file) return

        setBankStatement(file)
        setUploading(true)

        try {
            const result = await uploadFile(file, 'sensitive', 'dividend_statement')
            setUploadedFileUrl(result.url)
            toast.success('Bank statement uploaded successfully')
        } catch (error) {
            console.error('Failed to upload file:', error)
            toast.error('Failed to upload bank statement')
            setBankStatement(null)
        } finally {
            setUploading(false)
        }
    }

    const handleDistribute = async () => {
        if (!asset || !address) {
            toast.error('Please connect your wallet')
            return
        }
        if (!title) {
            toast.error('Please enter a distribution title')
            return
        }
        if (!distributableCash || parseFloat(distributableCash) <= 0) {
            toast.error('Please enter a valid amount')
            return
        }
        if (!bankStatement || !uploadedFileUrl) {
            toast.error('Please upload a bank statement')
            return
        }
        if (!asset.token_address) {
            toast.error('Asset token address not found')
            return
        }

        setIsDistributing(true)
        setCurrentStep('approving')

        try {
            const amountInWei = parseUnits(distributableCash, 6)
            toast.info('Step 1/2: Approving USDC...')
            writeContract({
                address: CONTRACTS.USDC as `0x${string}`,
                abi: ERC20_ABI,
                functionName: 'approve',
                args: [CONTRACTS.DIVIDEND_DISTRIBUTOR as `0x${string}`, amountInWei]
            })
        } catch (error: any) {
            console.error('Distribution error:', error)
            toast.error(error.message || 'Failed to distribute dividends')
            setCurrentStep('error')
            setIsDistributing(false)
        }
    }

    if (loading) {
        return <div className="flex justify-center items-center h-screen"><Loader2 className="h-8 w-8 animate-spin" /></div>
    }

    if (!asset) {
        return <div className="p-8">Asset not found</div>
    }

    return (
        <div className="flex-1 space-y-8 p-8 pt-6">
            <div className="flex items-center space-x-4">
                <Button variant="outline" size="icon" onClick={() => router.back()}>
                    <ArrowLeft className="h-4 w-4" />
                </Button>
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Dividend Management</h2>
                    <p className="text-muted-foreground">Manage distributions and view history for {asset.name}</p>
                </div>
            </div>

            <div className="grid gap-8 grid-cols-1 lg:grid-cols-3">
                {/* Distribution Form */}
                <div className="lg:col-span-1">
                    <Card>
                        <CardHeader>
                            <CardTitle>Distribute Dividends</CardTitle>
                            <CardDescription>
                                Calculate and distribute yield to token holders.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-6">
                            <div className="grid gap-2">
                                <Label htmlFor="title">Distribution Title</Label>
                                <Input
                                    id="title"
                                    placeholder="e.g. Q4 2024 Dividends"
                                    value={title}
                                    onChange={(e) => setTitle(e.target.value)}
                                    disabled={isDistributing}
                                />
                            </div>

                            <div className="grid gap-2">
                                <Label htmlFor="amount">Distribution Amount (USDC)</Label>
                                <Input
                                    id="amount"
                                    type="number"
                                    placeholder="0.00"
                                    value={distributableCash}
                                    onChange={(e) => setDistributableCash(e.target.value)}
                                    disabled={isDistributing}
                                />
                            </div>

                            <div className="grid gap-2">
                                <Label>Bank Statement</Label>
                                <div className="mt-2">
                                    <input
                                        type="file"
                                        id="bank-statement"
                                        accept=".pdf,.png,.jpg,.jpeg"
                                        onChange={handleFileUpload}
                                        className="hidden"
                                        disabled={uploading || isDistributing}
                                    />
                                    <label
                                        htmlFor="bank-statement"
                                        className={`border-2 border-dashed rounded-md p-6 flex flex-col items-center justify-center text-sm text-muted-foreground cursor-pointer hover:bg-muted transition-colors ${uploading || isDistributing ? 'opacity-50 cursor-not-allowed' : ''}`}
                                    >
                                        {uploading ? (
                                            <>
                                                <Loader2 className="h-6 w-6 mb-2 animate-spin" />
                                                Uploading...
                                            </>
                                        ) : bankStatement ? (
                                            <>
                                                <CheckCircle2 className="h-6 w-6 mb-2 text-green-600" />
                                                {bankStatement.name}
                                            </>
                                        ) : (
                                            <>
                                                <Upload className="h-6 w-6 mb-2" />
                                                Click to upload statement
                                            </>
                                        )}
                                    </label>
                                </div>
                            </div>

                            {isDistributing && (
                                <div className="bg-muted p-4 rounded-md space-y-2">
                                    <div className="flex items-center gap-3">
                                        {currentStep === 'approving' && (
                                            <>
                                                <Loader2 className="h-5 w-5 animate-spin text-blue-600" />
                                                <span>Approving USDC...</span>
                                            </>
                                        )}
                                        {currentStep === 'depositing' && (
                                            <>
                                                <Loader2 className="h-5 w-5 animate-spin text-blue-600" />
                                                <span>Depositing dividend...</span>
                                            </>
                                        )}
                                        {currentStep === 'success' && (
                                            <>
                                                <CheckCircle2 className="h-5 w-5 text-green-600" />
                                                <span className="text-green-600 font-medium">Distribution Successful!</span>
                                            </>
                                        )}
                                        {currentStep === 'error' && (
                                            <>
                                                <XCircle className="h-5 w-5 text-red-600" />
                                                <span className="text-red-600 font-medium">Transaction Failed</span>
                                            </>
                                        )}
                                    </div>
                                </div>
                            )}

                            {distributableCash && (
                                <div className="bg-green-50 p-4 rounded-md border border-green-100 space-y-1">
                                    <div className="flex justify-between items-center text-sm">
                                        <span className="text-green-800">Total Tokens:</span>
                                        <span className="font-medium text-green-800">{parseInt(asset.tokenomics?.total_supply || '0').toLocaleString()}</span>
                                    </div>
                                    <div className="flex justify-between items-center">
                                        <span className="text-green-800 font-medium">Yield per Token:</span>
                                        <span className="font-bold text-green-700 text-lg">
                                            ${asset.tokenomics?.total_supply && parseFloat(asset.tokenomics.total_supply) > 0
                                                ? (parseFloat(distributableCash) / parseFloat(asset.tokenomics.total_supply)).toFixed(6)
                                                : '0.00'}
                                        </span>
                                    </div>
                                </div>
                            )}
                        </CardContent>
                        <CardFooter>
                            <Button
                                onClick={handleDistribute}
                                className="w-full h-12 text-lg"
                                disabled={isDistributing || uploading || !bankStatement || !distributableCash}
                            >
                                {isDistributing ? 'Processing...' : (
                                    <>
                                        <DollarSign className="h-5 w-5 mr-2" />
                                        Execute Distribution
                                    </>
                                )}
                            </Button>
                        </CardFooter>
                    </Card>
                </div>

                {/* History Section */}
                <div className="lg:col-span-2">
                    <Card className="h-full">
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2">
                                <History className="h-5 w-5" />
                                Distribution History
                            </CardTitle>
                            <CardDescription>
                                Past dividend distributions for this asset.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Date</TableHead>
                                        <TableHead>Title</TableHead>
                                        <TableHead>Amount</TableHead>
                                        <TableHead>Per Token</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-right">Actions</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {historyLoading ? (
                                        <TableRow>
                                            <TableCell colSpan={6} className="text-center py-8">
                                                <Loader2 className="h-6 w-6 animate-spin mx-auto text-muted-foreground" />
                                            </TableCell>
                                        </TableRow>
                                    ) : dividends.length === 0 ? (
                                        <TableRow>
                                            <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                                                No distributions yet.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        dividends.map((dividend) => (
                                            <TableRow key={dividend.id}>
                                                <TableCell>{new Date(dividend.created_at).toLocaleDateString()}</TableCell>
                                                <TableCell className="font-medium">{dividend.title || '-'}</TableCell>
                                                <TableCell>${parseFloat(dividend.total_amount).toLocaleString()}</TableCell>
                                                <TableCell>${parseFloat(dividend.amount_per_token).toFixed(6)}</TableCell>
                                                <TableCell>
                                                    <Badge variant={dividend.status === 'completed' ? 'default' : 'secondary'}>
                                                        {dividend.status}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    <Dialog>
                                                        <DialogTrigger asChild>
                                                            <Button
                                                                variant="ghost"
                                                                size="sm"
                                                                onClick={() => setSelectedDividend(dividend)}
                                                            >
                                                                <Eye className="h-4 w-4 mr-1" />
                                                                View
                                                            </Button>
                                                        </DialogTrigger>
                                                        <DialogContent>
                                                            <DialogHeader>
                                                                <DialogTitle>Distribution Details</DialogTitle>
                                                                <DialogDescription>
                                                                    Transaction details for this distribution.
                                                                </DialogDescription>
                                                            </DialogHeader>
                                                            <div className="grid gap-4 py-4">
                                                                <div className="grid grid-cols-4 items-center gap-4">
                                                                    <Label className="text-right text-muted-foreground">Date</Label>
                                                                    <div className="col-span-3 font-medium">
                                                                        {new Date(dividend.created_at).toLocaleString()}
                                                                    </div>
                                                                </div>
                                                                <div className="grid grid-cols-4 items-center gap-4">
                                                                    <Label className="text-right text-muted-foreground">Total Amount</Label>
                                                                    <div className="col-span-3 font-medium text-lg text-green-600">
                                                                        ${parseFloat(dividend.total_amount).toLocaleString()}
                                                                    </div>
                                                                </div>
                                                                <div className="grid grid-cols-4 items-center gap-4">
                                                                    <Label className="text-right text-muted-foreground">Per Token</Label>
                                                                    <div className="col-span-3 font-medium">
                                                                        ${parseFloat(dividend.amount_per_token).toFixed(8)}
                                                                    </div>
                                                                </div>
                                                                <div className="grid grid-cols-4 items-center gap-4">
                                                                    <Label className="text-right text-muted-foreground">Transaction</Label>
                                                                    <div className="col-span-3 font-mono text-xs break-all">
                                                                        {dividend.tx_hash}
                                                                    </div>
                                                                </div>
                                                                {(dividend.tx_hash && dividend.tx_hash.startsWith('0x')) && (
                                                                    <div className="grid grid-cols-4 items-center gap-4">
                                                                        <div className="col-start-2 col-span-3">
                                                                            <Link
                                                                                href={`https://sepolia.etherscan.io/tx/${dividend.tx_hash}`}
                                                                                target="_blank"
                                                                                className="text-primary hover:underline flex items-center gap-1 text-sm"
                                                                            >
                                                                                View on Etherscan <ExternalLink className="h-3 w-3" />
                                                                            </Link>
                                                                        </div>
                                                                    </div>
                                                                )}
                                                            </div>
                                                        </DialogContent>
                                                    </Dialog>
                                                </TableCell>
                                            </TableRow>
                                        ))
                                    )}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </div>
    )
}
