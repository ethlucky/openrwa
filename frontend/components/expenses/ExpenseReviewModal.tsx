"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Badge } from "@/components/ui/badge"
import { ExpenseRequest, API_BASE_URL, approveExpenseRequest, rejectExpenseRequest, getAssetById } from "@/lib/api"
import { toast } from "sonner"
import { Loader2, CheckCircle, XCircle, ExternalLink, FileText } from "lucide-react"
import { Textarea } from "@/components/ui/textarea"
import { Label } from "@/components/ui/label"
import { useWriteContract, useWaitForTransactionReceipt, useAccount, useReadContract } from "wagmi"
import { parseUnits, isAddress, formatUnits } from "viem"
import { CONTRACTS } from "@/lib/contracts"
import { ERC20_ABI } from "@/lib/abis/erc20-abi"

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

interface ExpenseReviewModalProps {
    request: ExpenseRequest
    onClose: () => void
    onActionComplete: () => void
    readOnly?: boolean
}

export function ExpenseReviewModal({ request, onClose, onActionComplete, readOnly = false }: ExpenseReviewModalProps) {
    const [actionLoading, setActionLoading] = useState(false)
    const [rejectionReason, setRejectionReason] = useState("")
    const [recipientAddress, setRecipientAddress] = useState<string | null>(null)
    const [txHash, setTxHash] = useState<`0x${string}` | undefined>(undefined)

    // Wagmi hooks
    const { address: userAddress } = useAccount()
    const { writeContractAsync } = useWriteContract()
    const { isLoading: isConfirming, isSuccess: isConfirmed } = useWaitForTransactionReceipt({
        hash: txHash,
    })

    const { data: balanceData } = useReadContract({
        address: CONTRACTS.USDC as `0x${string}`,
        abi: ERC20_ABI,
        functionName: 'balanceOf',
        args: userAddress ? [userAddress] : undefined,
        query: {
            enabled: !!userAddress
        }
    })

    const userBalance = balanceData ? Number(formatUnits(balanceData, 6)) : undefined


    useEffect(() => {
        const resolveRecipient = async () => {
            // Strictly use Asset Owner (Issuer) as the recipient per user request
            if (request.asset_id) {
                try {
                    const asset = await getAssetById(request.asset_id)
                    if (asset.owner_address && isAddress(asset.owner_address)) {
                        setRecipientAddress(asset.owner_address)
                    }
                } catch (e) {
                    console.error("Failed to fetch asset for owner address", e)
                }
            }
        }

        resolveRecipient()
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
            toast.success("Request approved and funds released")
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
        if (!recipientAddress) {
            if (confirm("No valid wallet address found for recipient (Vendor or Issuer). Proceed with backend approval ONLY (no transfer)?")) {
                setActionLoading(true)
                try {
                    await approveExpenseRequest(request.id)
                    toast.success("Request approved (No Transfer)")
                    onActionComplete()
                } catch (error) {
                    toast.error("Failed to approve request")
                } finally {
                    setActionLoading(false)
                }
            }
            return
        }

        setActionLoading(true)
        try {
            const amountBigInt = parseUnits(request.amount.toString(), 6) // USDC 6 decimals

            const hash = await writeContractAsync({
                address: CONTRACTS.USDC as `0x${string}`,
                abi: ERC20_ABI,
                functionName: 'transfer',
                args: [recipientAddress as `0x${string}`, amountBigInt],
            })

            setTxHash(hash)
            toast.info("Transfer Transaction submitted. Waiting for confirmation...")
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
            toast.success("Request rejected")
            onActionComplete()
        } catch (error) {
            toast.error("Failed to reject request")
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

    let vendorAccount: any = null
    try {
        vendorAccount = typeof request.vendor_account === 'string'
            ? JSON.parse(request.vendor_account)
            : request.vendor_account
    } catch (e) {
        console.error("Failed to parse vendor account", e)
        vendorAccount = request.vendor_account
    }

    console.log("DEBUG vendorAccount:", vendorAccount, "typeof:", typeof request.vendor_account)

    const isSettlement = request.type === 'SETTLEMENT'

    return (
        <div className="fixed inset-0 z-50 bg-background/80 backdrop-blur-sm flex items-center justify-center p-4">
            <div className="bg-background border rounded-lg shadow-lg w-full max-w-2xl flex flex-col max-h-[90vh]">
                <div className="flex items-center justify-between p-6 border-b">
                    <div>
                        <div className="flex items-center gap-2">
                            <h2 className="text-xl font-bold">{isSettlement ? "Settlement" : "Expense"} {readOnly ? "Details" : "Review"}</h2>
                            {readOnly && getStatusBadge(request.status)}
                        </div>
                        <p className="text-sm text-muted-foreground">Request ID: {request.id} • {request.purpose}</p>
                    </div>
                    <Button variant="ghost" size="icon" onClick={onClose}>
                        <XCircle className="h-5 w-5" />
                    </Button>
                </div>

                <div className="flex-1 overflow-y-auto p-6 space-y-6">
                    {/* Payment & Vendor Details */}
                    <div className="grid grid-cols-2 gap-6">
                        <div className="space-y-4">
                            <h3 className="font-semibold text-sm text-muted-foreground uppercase tracking-wider">Payment Info</h3>
                            <div className="space-y-3">
                                <div>
                                    <div className="text-sm text-muted-foreground">Amount</div>
                                    <div className="text-2xl font-bold">${request.amount.toLocaleString()}</div>
                                </div>
                                <div>
                                    <div className="text-sm text-muted-foreground">Vendor</div>
                                    <div className="font-medium">{request.vendor_name}</div>
                                </div>
                                <div>
                                    <div className="text-sm text-muted-foreground">Recipient Wallet</div>
                                    <div className="font-mono text-xs break-all bg-muted p-1 rounded">
                                        {recipientAddress || "No wallet found via Vendor or Issuer"}
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div className="space-y-4">
                            <h3 className="font-semibold text-sm text-muted-foreground uppercase tracking-wider">Bank Details</h3>
                            <div className="space-y-3 bg-muted/50 p-3 rounded-md border">
                                {vendorAccount ? (
                                    <>
                                        <div>
                                            <div className="text-xs text-muted-foreground">Bank Name</div>
                                            <div className="font-medium text-sm">{vendorAccount.bankName || vendorAccount.bank_name || vendorAccount.bank || '-'}</div>
                                        </div>
                                        <div>
                                            <div className="text-xs text-muted-foreground">Account Number</div>
                                            <div className="font-mono text-sm">{vendorAccount.accountNumber || vendorAccount.account_number || vendorAccount.account || '-'}</div>
                                        </div>
                                        <div>
                                            <div className="text-xs text-muted-foreground">Routing Number</div>
                                            <div className="font-mono text-sm">{vendorAccount.routingNumber || vendorAccount.routing_number || vendorAccount.routing || '-'}</div>
                                        </div>
                                    </>
                                ) : (
                                    <div className="text-sm text-muted-foreground italic">No bank details available</div>
                                )}
                            </div>
                        </div>
                    </div>

                    <Separator />

                    {/* Rejection Reason (Read Only) */}
                    {readOnly && request.status === 'REJECTED' && request.rejection_reason && (
                        <>
                            <div className="space-y-4">
                                <h3 className="font-semibold text-sm text-destructive uppercase tracking-wider">Rejection Reason</h3>
                                <div className="p-4 rounded-md border border-destructive/50 bg-destructive/10 text-destructive text-sm">
                                    {request.rejection_reason}
                                </div>
                            </div>
                            <Separator />
                        </>
                    )}

                    {/* Documents */}
                    <div className="space-y-4">
                        <h3 className="font-semibold text-sm text-muted-foreground uppercase tracking-wider">Documents</h3>
                        <div className="grid grid-cols-2 gap-4">
                            {request.invoice_doc_id ? (
                                <div
                                    className="border rounded-lg p-4 flex items-center gap-3 hover:bg-muted/50 cursor-pointer transition-colors group"
                                    onClick={() => window.open(getDocUrl(request.invoice_doc_id), '_blank')}
                                >
                                    <div className="h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center text-blue-600 group-hover:bg-blue-200 transition-colors">
                                        <FileText className="h-5 w-5" />
                                    </div>
                                    <div>
                                        <div className="font-medium text-sm group-hover:underline">{isSettlement ? "Wire Instructions" : "Invoice"}</div>
                                        <div className="text-xs text-muted-foreground flex items-center gap-1">
                                            View Document <ExternalLink className="h-3 w-3" />
                                        </div>
                                    </div>
                                </div>
                            ) : (
                                <div className="border rounded-lg p-4 flex items-center gap-3 opacity-50 border-dashed">
                                    <div className="h-10 w-10 rounded-full bg-muted flex items-center justify-center text-muted-foreground">
                                        <FileText className="h-5 w-5" />
                                    </div>
                                    <div className="text-sm text-muted-foreground">No Invoice</div>
                                </div>
                            )}

                            {request.contract_doc_id ? (
                                <div
                                    className="border rounded-lg p-4 flex items-center gap-3 hover:bg-muted/50 cursor-pointer transition-colors group"
                                    onClick={() => window.open(getDocUrl(request.contract_doc_id), '_blank')}
                                >
                                    <div className="h-10 w-10 rounded-full bg-purple-100 flex items-center justify-center text-purple-600 group-hover:bg-purple-200 transition-colors">
                                        <FileText className="h-5 w-5" />
                                    </div>
                                    <div>
                                        <div className="font-medium text-sm group-hover:underline">{isSettlement ? "Purchase Agreement" : "Contract"}</div>
                                        <div className="text-xs text-muted-foreground flex items-center gap-1">
                                            View Document <ExternalLink className="h-3 w-3" />
                                        </div>
                                    </div>
                                </div>
                            ) : (
                                <div className="border rounded-lg p-4 flex items-center gap-3 opacity-50 border-dashed">
                                    <div className="h-10 w-10 rounded-full bg-muted flex items-center justify-center text-muted-foreground">
                                        <FileText className="h-5 w-5" />
                                    </div>
                                    <div className="text-sm text-muted-foreground">No Contract</div>
                                </div>
                            )}
                        </div>
                    </div>

                    {isSettlement && (
                        <>
                            <Separator />
                            <div className="space-y-4">
                                <h3 className="font-semibold text-sm text-muted-foreground uppercase tracking-wider">Verification Checklist</h3>
                                <div className="space-y-3 bg-yellow-50/50 p-4 rounded-md border border-yellow-100">
                                    <div className="flex items-start gap-3">
                                        <input type="checkbox" id="check1" className="mt-1 h-4 w-4 rounded border-gray-300 text-primary focus:ring-primary" />
                                        <label htmlFor="check1" className="text-sm leading-tight cursor-pointer select-none">Beneficiary matches Title Company / Escrow Agent name exactly.</label>
                                    </div>
                                    <div className="flex items-start gap-3">
                                        <input type="checkbox" id="check2" className="mt-1 h-4 w-4 rounded border-gray-300 text-primary focus:ring-primary" />
                                        <label htmlFor="check2" className="text-sm leading-tight cursor-pointer select-none">Account number matches Wire Instructions PDF.</label>
                                    </div>
                                    <div className="flex items-start gap-3">
                                        <input type="checkbox" id="check3" className="mt-1 h-4 w-4 rounded border-gray-300 text-primary focus:ring-primary" />
                                        <label htmlFor="check3" className="text-sm leading-tight cursor-pointer select-none">Routing number matches Wire Instructions PDF.</label>
                                    </div>
                                    <div className="flex items-start gap-3">
                                        <input type="checkbox" id="check4" className="mt-1 h-4 w-4 rounded border-gray-300 text-primary focus:ring-primary" />
                                        <label htmlFor="check4" className="text-sm leading-tight cursor-pointer select-none">PSA is signed and valid.</label>
                                    </div>
                                </div>
                            </div>
                        </>
                    )}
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
                                        Reject Request
                                    </Button>
                                </AlertDialogTrigger>
                                <AlertDialogContent>
                                    <AlertDialogHeader>
                                        <AlertDialogTitle>Reject Expense Request</AlertDialogTitle>
                                        <AlertDialogDescription>
                                            Are you sure you want to reject this request? This action cannot be undone.
                                        </AlertDialogDescription>
                                        <div className="space-y-2 py-4 text-left">
                                            <Label>Reason for Rejection *</Label>
                                            <Textarea
                                                placeholder="Please explain why this expense is rejected..."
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

                            <Button
                                className="flex-1"
                                onClick={handleApprove}
                                disabled={actionLoading || isConfirming}
                            >
                                {(actionLoading || isConfirming) ? <Loader2 className="h-4 w-4 animate-spin" /> : <CheckCircle className="mr-2 h-4 w-4" />}
                                Approve & Release Funds
                            </Button>
                        </div>
                        {userBalance !== undefined && (
                            <div className="mt-2 text-center text-sm">
                                <span className={userBalance < request.amount ? "text-destructive font-medium" : "text-muted-foreground"}>
                                    Wallet Balance: ${userBalance.toLocaleString()} USDC
                                    {userBalance < request.amount && " (Insufficient Funds)"}
                                </span>
                            </div>
                        )}
                    </div>
                ) : (
                    <div className="p-6 border-t bg-muted/20">
                        <Button variant="outline" className="w-full" onClick={onClose}>
                            Close
                        </Button>
                    </div>
                )}
            </div>
        </div>
    )
}
