"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { Badge } from "@/components/ui/badge"
import { ExpenseRequest, approveExpenseRequest, rejectExpenseRequest, API_BASE_URL, getAssetById } from "@/lib/api"
import { toast } from "sonner"
import { Loader2, CheckCircle, XCircle, FileText, DollarSign, Upload, CheckCircle2 } from "lucide-react"
import { Textarea } from "@/components/ui/textarea"
import { useWriteContract, useWaitForTransactionReceipt } from "wagmi"
import { parseUnits, isAddress } from "viem"
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from "@/components/ui/alert-dialog"

interface ReimbursementReviewModalProps {
    request: ExpenseRequest
    onClose: () => void
    onActionComplete: () => void
    readOnly?: boolean
}

// Minimal ABI for withdrawFee
const REAL_ESTATE_TOKEN_ABI = [
    {
        inputs: [
            { internalType: "address", name: "recipient", type: "address" },
            { internalType: "uint256", name: "amount", type: "uint256" }
        ],
        name: "withdrawFee",
        outputs: [],
        stateMutability: "nonpayable",
        type: "function"
    }
] as const

export function ReimbursementReviewModal({ request, onClose, onActionComplete, readOnly = false }: ReimbursementReviewModalProps) {
    const [actionLoading, setActionLoading] = useState(false)
    const [rejectionReason, setRejectionReason] = useState("")
    const [contractAddress, setContractAddress] = useState<string | null>(null)
    const [recipientAddress, setRecipientAddress] = useState<string | null>(null)
    const [txHash, setTxHash] = useState<`0x${string}` | undefined>(undefined)

    // Wagmi hooks
    const { writeContractAsync } = useWriteContract()
    const { isLoading: isConfirming, isSuccess: isConfirmed } = useWaitForTransactionReceipt({
        hash: txHash,
    })

    // Parse purpose to extract Type and Notes
    const purposeContent = request.purpose.replace("REIMBURSEMENT: ", "")
    const [type, ...notesParts] = purposeContent.split(" - ")
    const notes = notesParts.join(" - ")

    useEffect(() => {
        // Fetch Asset Data to get Contract Address
        const fetchAsset = async () => {
            if (request.asset_id) {
                try {
                    const asset = await getAssetById(request.asset_id)
                    setContractAddress(asset.token_address)
                } catch (e) {
                    console.error("Failed to fetch asset", e)
                }
            }
        }
        fetchAsset()

        // Parse Recipient Address
        try {
            const vendorAccount = typeof request.vendor_account === 'string'
                ? JSON.parse(request.vendor_account)
                : request.vendor_account

            if (vendorAccount && vendorAccount.account_number && isAddress(vendorAccount.account_number)) {
                setRecipientAddress(vendorAccount.account_number)
            }
        } catch (e) {
            console.error("Failed to parse recipient address", e)
        }
    }, [request])

    // Effect to handle post-tx approval in backend
    useEffect(() => {
        if (isConfirmed && txHash) {
            finalizeApproval()
        }
    }, [isConfirmed, txHash])

    const finalizeApproval = async () => {
        try {
            await approveExpenseRequest(request.id)
            toast.success("Reimbursement approved & Funds Transferred")
            onActionComplete()
        } catch (error) {
            console.error(error)
            toast.error("Funds transferred but backend update failed. Please contact support.")
        } finally {
            setActionLoading(false)
            setTxHash(undefined)
        }
    }

    const handleApprove = async () => {
        if (!contractAddress) {
            toast.error("Asset contract address not found")
            return
        }

        if (!recipientAddress) {
            // Fallback for old requests without wallet address?
            // Ask user if they want to proceed without transfer (just DB update) or abort
            // For now, let's block and warn
            if (confirm("No valid wallet address found for recipient. Proceed with backend approval ONLY (no transfer)?")) {
                // Manual bypass
                setActionLoading(true)
                try {
                    await approveExpenseRequest(request.id)
                    toast.success("Reimbursement approved (No Transfer)")
                    onActionComplete()
                } catch (e) {
                    toast.error("Failed")
                } finally {
                    setActionLoading(false)
                }
                return
            }
            return
        }

        setActionLoading(true)
        try {
            // 1. Trigger Blockchain Transfer
            // Assuming USDC (6 decimals)
            const amountBigInt = parseUnits(request.amount.toString(), 6)

            const hash = await writeContractAsync({
                address: contractAddress as `0x${string}`,
                abi: REAL_ESTATE_TOKEN_ABI,
                functionName: 'withdrawFee',
                args: [recipientAddress as `0x${string}`, amountBigInt],
            })

            setTxHash(hash)
            toast.info("Transaction submitted. Waiting for confirmation...")
            // The useEffect will handle the rest when confirmed

        } catch (error) {
            console.error("Transaction failed:", error)
            toast.error("Transaction failed or rejected")
            setActionLoading(false)
        }
    }

    const handleReject = async () => {
        if (!rejectionReason.trim()) {
            toast.error("Please provide a rejection reason")
            return
        }

        setActionLoading(true)
        try {
            await rejectExpenseRequest(request.id, rejectionReason)
            toast.success("Reimbursement rejected")
            onActionComplete()
        } catch (error) {
            toast.error("Failed to reject reimbursement")
        } finally {
            setActionLoading(false)
        }
    }

    const getDocUrl = (docId: string) => {
        return `${API_BASE_URL}/sensitive/${docId}`
    }

    const getStatusBadge = (status: string) => {
        const variants: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
            PENDING: "secondary",
            APPROVED: "default",
            PAID: "default",
            REJECTED: "destructive",
        }
        return <Badge variant={variants[status] || "outline"}>{status}</Badge>
    }

    return (
        <div className="fixed inset-0 z-50 bg-background/80 backdrop-blur-sm flex items-center justify-center p-4">
            <div className="bg-background border rounded-lg shadow-lg w-full max-w-2xl flex flex-col max-h-[90vh]">
                <div className="flex items-center justify-between p-6 border-b">
                    <div className="flex items-center gap-2">
                        <h2 className="text-xl font-bold">Reimbursement Review</h2>
                        {readOnly && getStatusBadge(request.status)}
                    </div>
                    <Button variant="ghost" size="icon" onClick={onClose}>
                        <XCircle className="h-5 w-5" />
                    </Button>
                </div>

                <div className="flex-1 overflow-y-auto p-6 space-y-6">
                    <Card className="relative shadow-none border-0 ring-1 ring-border">
                        <CardHeader className="pb-3">
                            <div className="flex justify-between items-center">
                                <CardTitle className="text-base font-medium">Expense Item Details</CardTitle>
                                <div className="text-sm text-muted-foreground">
                                    Date: {new Date(request.created_at).toLocaleDateString()}
                                </div>
                            </div>
                        </CardHeader>
                        <CardContent className="grid gap-4 md:grid-cols-2">
                            <div className="space-y-2">
                                <Label>Expense Type</Label>
                                <div className="flex h-10 w-full rounded-md border border-input bg-muted px-3 py-2 text-sm ring-offset-background cursor-not-allowed opacity-100">
                                    {type}
                                </div>
                            </div>

                            <div className="space-y-2">
                                <Label>Amount (USDC)</Label>
                                <div className="relative">
                                    <DollarSign className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                                    <div className="flex h-10 w-full rounded-md border border-input bg-muted pl-9 pr-3 py-2 text-sm ring-offset-background cursor-not-allowed opacity-100">
                                        {request.amount.toLocaleString()}
                                    </div>
                                </div>
                            </div>

                            <div className="col-span-2 space-y-2">
                                <Label>Proof of Payment</Label>
                                {request.invoice_doc_id ? (
                                    <div
                                        className="flex items-center justify-center p-4 border-2 border-dashed rounded-lg cursor-pointer bg-muted/50 bg-green-50/50 border-green-500/50 hover:bg-green-100/50 transition-colors"
                                        onClick={() => window.open(getDocUrl(request.invoice_doc_id), '_blank')}
                                    >
                                        <div className="flex items-center gap-2 text-sm text-green-700">
                                            <CheckCircle2 className="h-4 w-4" />
                                            <span className="font-medium">View Uploaded Invoice/Receipt</span>
                                        </div>
                                    </div>
                                ) : (
                                    <div className="flex items-center justify-center p-4 border-2 border-dashed rounded-lg bg-muted/50 border-muted-foreground/25">
                                        <div className="flex items-center gap-2 text-sm text-muted-foreground">
                                            <XCircle className="h-4 w-4" />
                                            <span>No Proof Uploaded</span>
                                        </div>
                                    </div>
                                )}
                            </div>

                            <div className="col-span-2 space-y-2">
                                <Label>Notes</Label>
                                <div className="flex min-h-[40px] w-full rounded-md border border-input bg-muted px-3 py-2 text-sm ring-offset-background cursor-not-allowed opacity-100">
                                    {notes || "No notes provided"}
                                </div>
                            </div>

                            {readOnly && request.status === 'REJECTED' && request.rejection_reason && (
                                <div className="col-span-2 space-y-2">
                                    <Label className="text-destructive">Rejection Reason (Admin)</Label>
                                    <div className="flex min-h-[40px] w-full rounded-md border border-destructive/50 bg-destructive/10 px-3 py-2 text-sm text-destructive ring-offset-background cursor-not-allowed opacity-100">
                                        {request.rejection_reason}
                                    </div>
                                </div>
                            )}

                            {!readOnly && !recipientAddress && (
                                <div className="col-span-2 p-3 bg-yellow-50 text-yellow-800 text-sm rounded-md border border-yellow-200">
                                    Warning: No distinct wallet address found for recipient. Approval may not trigger automatic transfer.
                                </div>
                            )}
                        </CardContent>
                    </Card>

                    <div className="grid grid-cols-2 gap-4 text-sm text-muted-foreground">
                        <div>
                            <span className="font-semibold">Vendor/Issuer:</span> {request.vendor_name}
                        </div>
                        <div>
                            <span className="font-semibold">Asset:</span> {request.asset?.name || request.asset_id}
                        </div>
                    </div>
                </div>

                {!readOnly ? (
                    <div className="p-6 border-t bg-muted/20">
                        <div className="flex gap-4">
                            <AlertDialog>
                                <AlertDialogTrigger asChild>
                                    <Button
                                        variant="outline"
                                        className="flex-1 border-destructive text-destructive hover:bg-destructive/10 hover:text-destructive"
                                        disabled={actionLoading || isConfirming}
                                    >
                                        {actionLoading ? <Loader2 className="h-4 w-4 animate-spin" /> : <XCircle className="mr-2 h-4 w-4" />}
                                        Reject
                                    </Button>
                                </AlertDialogTrigger>
                                <AlertDialogContent>
                                    <AlertDialogHeader>
                                        <AlertDialogTitle>Reject Reimbursement</AlertDialogTitle>
                                        <AlertDialogDescription>
                                            Are you sure you want to reject this reimbursement request? This action cannot be undone.
                                        </AlertDialogDescription>
                                        <div className="space-y-2 py-4 text-left">
                                            <Label>Reason for Rejection *</Label>
                                            <Textarea
                                                placeholder="Please explain why (e.g. proof invalid)..."
                                                value={rejectionReason}
                                                onChange={(e) => setRejectionReason(e.target.value)}
                                                className="resize-none"
                                            />
                                        </div>
                                    </AlertDialogHeader>
                                    <AlertDialogFooter>
                                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                                        <AlertDialogAction onClick={handleReject} className="bg-destructive text-destructive-foreground hover:bg-destructive/90">
                                            Confirm Reject
                                        </AlertDialogAction>
                                    </AlertDialogFooter>
                                </AlertDialogContent>
                            </AlertDialog>

                            <AlertDialog>
                                <AlertDialogTrigger asChild>
                                    <Button
                                        className="flex-1"
                                        disabled={actionLoading || isConfirming}
                                    >
                                        {(actionLoading || isConfirming) ? <Loader2 className="h-4 w-4 animate-spin" /> : <CheckCircle className="mr-2 h-4 w-4" />}
                                        Approve & Pay
                                    </Button>
                                </AlertDialogTrigger>
                                <AlertDialogContent>
                                    <AlertDialogHeader>
                                        <AlertDialogTitle>Approve Reimbursement</AlertDialogTitle>
                                        <AlertDialogDescription>
                                            Are you sure you want to approve this request?
                                            {recipientAddress
                                                ? " This will trigger a USDC transfer from the Asset Contract to the Issuer's wallet."
                                                : " No wallet address detected - this will only update the record."}
                                        </AlertDialogDescription>
                                    </AlertDialogHeader>
                                    <AlertDialogFooter>
                                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                                        <AlertDialogAction onClick={handleApprove}>
                                            Confirm Approve
                                        </AlertDialogAction>
                                    </AlertDialogFooter>
                                </AlertDialogContent>
                            </AlertDialog>
                        </div>
                    </div>
                ) : (
                    <div className="p-6 border-t bg-muted/20">
                        <div className="w-full flex justify-end">
                            <Button variant="outline" onClick={onClose}>
                                Close
                            </Button>
                        </div>
                    </div>
                )}
            </div>
        </div>
    )
}
