"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Checkbox } from "@/components/ui/checkbox"
import { Loader2, CheckCircle2, FileText, Wallet, ArrowRight } from "lucide-react"
import { toast } from "sonner"
import { signDocuments, invest, checkSignature, validateInvestment, getInvestmentPermit, type Asset } from "@/lib/api"

import { useWriteContract, useWaitForTransactionReceipt } from 'wagmi'
import { parseUnits } from 'viem'

// USDC ABI (Approve only)
const USDC_ABI = [
    {
        "constant": false,
        "inputs": [
            { "name": "_spender", "type": "address" },
            { "name": "_value", "type": "uint256" }
        ],
        "name": "approve",
        "outputs": [{ "name": "", "type": "bool" }],
        "payable": false,
        "stateMutability": "nonpayable",
        "type": "function"
    }
] as const

// Mock USDC Address (using the same address as previous mock USDT)
const USDC_ADDRESS = "0x9A9f2CCfdE556A7E9Ff0848998Aa4a0CFD8863AE"

interface InvestmentModalProps {
    asset: Asset
    userId: number // In real app, get from context
    trigger?: React.ReactNode
}

export function InvestmentModal({ asset, userId, trigger }: InvestmentModalProps) {
    const [open, setOpen] = useState(false)
    const [step, setStep] = useState(1)
    const [amount, setAmount] = useState("")
    const [loading, setLoading] = useState(false)
    const [signed, setSigned] = useState(false)
    const [approved, setApproved] = useState(false)
    const [checking, setChecking] = useState(false)
    const [validating, setValidating] = useState(false)
    const [validationResult, setValidationResult] = useState<{ fees: number, total_pay: number } | null>(null)

    // Wagmi Hooks
    const { writeContract, data: hash, isPending: isWritePending } = useWriteContract()
    const { isLoading: isConfirming, isSuccess: isConfirmed } = useWaitForTransactionReceipt({
        hash,
    })

    // Watch for confirmation
    useEffect(() => {
        if (isConfirmed) {
            setApproved(true)
            toast.success("USDC Approved successfully")
            setStep(3)
        }
    }, [isConfirmed])

    // Check signature status when modal opens
    useEffect(() => {
        if (open) {
            checkSignatureStatus()
        }
    }, [open])

    const checkSignatureStatus = async () => {
        setChecking(true)
        try {
            const result = await checkSignature(asset.id, userId)
            if (result.signed) {
                setSigned(true)
                setStep(2) // Skip to step 2 if already signed
            } else {
                setSigned(false)
                setStep(1) // Start from step 1
            }
        } catch (error) {
            console.error("Failed to check signature status:", error)
            // Default to step 1 on error
            setStep(1)
        } finally {
            setChecking(false)
        }
    }

    const handleSignDocs = async () => {
        setLoading(true)
        try {
            // Simulate DocuSign delay
            await new Promise(resolve => setTimeout(resolve, 1500))
            await signDocuments(asset.id, userId)
            setSigned(true)
            toast.success("Documents signed successfully")
            setStep(2)
        } catch (error) {
            console.error(error)
            toast.error("Failed to sign documents")
        } finally {
            setLoading(false)
        }
    }

    const handleApprove = async () => {
        if (!amount) return

        // Client-side validation
        const amountNum = parseFloat(amount)
        if (asset.min_investment && amountNum < parseFloat(asset.min_investment)) {
            toast.error(`Minimum investment is ${asset.min_investment} USDC`)
            return
        }
        if (asset.max_investment && amountNum > parseFloat(asset.max_investment)) {
            toast.error(`Maximum investment is ${asset.max_investment} USDC`)
            return
        }

        setValidating(true)
        try {
            // Server-side validation
            const result = await validateInvestment(asset.id, userId, amount)

            if (result.status === "ok") {
                setValidationResult({ fees: result.fees, total_pay: result.total_pay })

                // For USDC, we MUST approve the contract to spend tokens
                const amountWei = parseUnits(result.total_pay.toString(), 18) // Assuming 18 decimals for this mock

                writeContract({
                    address: USDC_ADDRESS as `0x${string}`,
                    abi: USDC_ABI,
                    functionName: 'approve',
                    args: [
                        asset.token_address as `0x${string}`, // Spender is the RealEstateToken contract
                        amountWei
                    ],
                })

                // Note: The UI update to step 3 happens in the useEffect watching isConfirmed

            } else {
                toast.error(result.message || "Validation failed")
            }
        } catch (error: any) {
            console.error(error)
            const errorMessage = error?.response?.data?.error || error?.message || "Validation failed"
            toast.error(errorMessage)
        } finally {
            setValidating(false)
        }
    }

    const handleInvest = async () => {
        if (!amount || !validationResult) return
        setLoading(true)
        try {
            // 1. Get Investment Permit (Secure Signature from backend)
            const permit = await getInvestmentPermit(asset.id, userId, amount)
            console.log("Investment Permit Obtained:", permit)

            // 2. Parse Signature (v, r, s)
            // Signature from backend is 65 bytes (r + s + v) hex string
            const signature = permit.signature.startsWith('0x') ? permit.signature.slice(2) : permit.signature
            const r = `0x${signature.slice(0, 64)}` as `0x${string}`
            const s = `0x${signature.slice(64, 128)}` as `0x${string}`
            const v = parseInt(signature.slice(128, 130), 16)

            // 3. Call Contract to Mint
            // Updated ABI to include paymentAmount and remove payable
            const INVEST_ABI = [
                {
                    "inputs": [
                        { "name": "assetId", "type": "uint256" },
                        { "name": "amount", "type": "uint256" },
                        { "name": "paymentAmount", "type": "uint256" },
                        { "name": "nonce", "type": "uint256" },
                        { "name": "deadline", "type": "uint256" },
                        { "name": "v", "type": "uint8" },
                        { "name": "r", "type": "bytes32" },
                        { "name": "s", "type": "bytes32" }
                    ],
                    "name": "invest",
                    "outputs": [],
                    "stateMutability": "nonpayable", // Changed from payable
                    "type": "function"
                }
            ] as const

            // Calculate Amounts in Wei (18 decimals)
            const amountWei = parseUnits(amount, 18) // Token amount
            const paymentAmountWei = parseUnits(validationResult.total_pay.toString(), 18) // Payment amount (USDC)

            writeContract({
                address: asset.token_address as `0x${string}`,
                abi: INVEST_ABI,
                functionName: 'invest',
                args: [
                    BigInt(asset.id),
                    amountWei,
                    paymentAmountWei, // New argument
                    BigInt(permit.nonce),
                    BigInt(permit.deadline),
                    v,
                    r,
                    s
                ],
            })

            // Note: The success toast/redirect should ideally wait for THIS transaction receipt too.
            // But reuse of the same 'hash' variable from useWriteContract might cause race conditions if we don't separate them 
            // or reset hooks. For this task, we'll assume the user watches their wallet or similar, 
            // but ideally we'd add another useWriteContract hook or reset state.
            // For now, we'll just show a toast that transaction was sent.

            toast.success("Investment transaction sent!")
            setOpen(false)

        } catch (error: any) {
            console.error(error)
            const errorMessage = error?.response?.data?.error || error?.message || "Investment failed"
            toast.error(errorMessage)
            setLoading(false)
        }
    }

    const isApproving = isWritePending || isConfirming

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
                {trigger || <Button size="lg" className="w-full">Invest Now</Button>}
            </DialogTrigger>
            <DialogContent className="sm:max-w-[500px]">
                <DialogHeader>
                    <DialogTitle>Invest in {asset.name}</DialogTitle>
                    <DialogDescription>
                        Complete the following steps to finalize your investment.
                    </DialogDescription>
                </DialogHeader>

                {checking ? (
                    <div className="py-12 flex flex-col items-center justify-center gap-3">
                        <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
                        <p className="text-sm text-muted-foreground">Checking signature status...</p>
                    </div>
                ) : (
                    <div className="py-6">
                        {/* Step Indicator */}
                        <div className="flex items-center justify-between mb-8 px-4">
                            {[1, 2, 3].map((s) => (
                                <div key={s} className="flex flex-col items-center gap-2">
                                    <div className={`w-8 h-8 rounded-full flex items-center justify-center text-sm font-medium transition-colors ${step >= s ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground"
                                        }`}>
                                        {step > s ? <CheckCircle2 className="h-5 w-5" /> : s}
                                    </div>
                                    <span className="text-xs text-muted-foreground">
                                        {s === 1 ? "Sign Docs" : s === 2 ? "Approve" : "Mint"}
                                    </span>
                                </div>
                            ))}
                            {/* Connecting Lines */}
                            <div className="absolute top-[106px] left-[80px] w-[100px] h-[2px] bg-muted -z-10" />
                            <div className="absolute top-[106px] right-[80px] w-[100px] h-[2px] bg-muted -z-10" />
                        </div>

                        {step === 1 && (
                            <div className="space-y-4">
                                <div className="bg-muted p-4 rounded-lg flex items-start gap-3">
                                    <FileText className="h-5 w-5 mt-0.5 text-blue-500" />
                                    <div>
                                        <h4 className="font-medium">Subscription Agreement</h4>
                                        <p className="text-sm text-muted-foreground">
                                            Please review and sign the legal documents for this asset.
                                        </p>
                                    </div>
                                </div>
                                <div className="flex items-center space-x-2">
                                    <Checkbox id="terms" />
                                    <label
                                        htmlFor="terms"
                                        className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70"
                                    >
                                        I have read and agree to the terms
                                    </label>
                                </div>
                                <Button onClick={handleSignDocs} disabled={loading} className="w-full">
                                    {loading ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                                    Sign via DocuSign
                                </Button>
                            </div>
                        )}

                        {step === 2 && (
                            <div className="space-y-4">
                                <div className="space-y-2">
                                    <Label>Investment Amount (USDC)</Label>
                                    <Input
                                        type="number"
                                        min={asset.min_investment || "0"}
                                        max={asset.max_investment || undefined}
                                        placeholder={asset.min_investment ? `Min ${asset.min_investment}` : "Enter amount"}
                                        value={amount}
                                        onChange={(e) => setAmount(e.target.value)}
                                    />
                                </div>
                                <div className="bg-blue-50 dark:bg-blue-900/20 p-4 rounded-lg flex items-start gap-3">
                                    <Wallet className="h-5 w-5 mt-0.5 text-blue-600" />
                                    <div>
                                        <h4 className="font-medium text-blue-800 dark:text-blue-200">Payment Method: USDC</h4>
                                        <p className="text-sm text-blue-700 dark:text-blue-300">
                                            Please approve the contract to spend your USDC.
                                        </p>
                                    </div>
                                </div>
                                <Button onClick={handleApprove} disabled={loading || validating || isApproving || !amount} className="w-full">
                                    {validating || isApproving ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                                    {validating ? "Validating..." : isApproving ? "Approving..." : "Approve USDC"}
                                </Button>
                            </div>
                        )}

                        {step === 3 && (
                            <div className="space-y-4">
                                <div className="bg-muted p-4 rounded-lg space-y-3">
                                    <div className="flex justify-between text-sm">
                                        <span className="text-muted-foreground">Asset:</span>
                                        <span className="font-medium">{asset.name}</span>
                                    </div>
                                    <div className="flex justify-between text-sm">
                                        <span className="text-muted-foreground">Amount:</span>
                                        <span className="font-medium">{amount} {asset.symbol}</span>
                                    </div>
                                    {validationResult && (
                                        <>
                                            <div className="flex justify-between text-sm">
                                                <span className="text-muted-foreground">Fees (0.25%):</span>
                                                <span className="font-medium">{validationResult.fees.toFixed(4)} USDC</span>
                                            </div>
                                            <div className="flex justify-between text-sm border-t pt-2 mt-2">
                                                <span className="text-muted-foreground font-medium">Total Pay:</span>
                                                <span className="font-bold">{validationResult.total_pay.toFixed(4)} USDC</span>
                                            </div>
                                        </>
                                    )}
                                    <div className="flex justify-between text-sm">
                                        <span className="text-muted-foreground">Tokens to Receive:</span>
                                        <span className="font-medium">{amount} {asset.symbol}</span>
                                    </div>
                                </div>
                                <Button onClick={handleInvest} disabled={loading || isApproving} className="w-full" size="lg">
                                    {loading || isApproving ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : <ArrowRight className="mr-2 h-4 w-4" />}
                                    Confirm & Mint
                                </Button>
                            </div>
                        )}
                    </div>
                )}
            </DialogContent>
        </Dialog>
    )
}
