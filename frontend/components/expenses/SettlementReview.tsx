"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Separator } from "@/components/ui/separator"
import { Badge } from "@/components/ui/badge"
import { ExpenseRequest, API_BASE_URL, approveExpenseRequest, rejectExpenseRequest } from "@/lib/api"
import { toast } from "sonner"
import { Loader2, CheckCircle, XCircle, FileText, ExternalLink } from "lucide-react"

interface SettlementReviewProps {
    request: ExpenseRequest
    onClose: () => void
    onActionComplete: () => void
}

export function SettlementReview({ request, onClose, onActionComplete }: SettlementReviewProps) {
    const [actionLoading, setActionLoading] = useState(false)
    const [activeDoc, setActiveDoc] = useState<'invoice' | 'contract'>('invoice') // invoice = wire instructions, contract = PSA

    const handleApprove = async () => {
        setActionLoading(true)
        try {
            await approveExpenseRequest(request.id)
            toast.success("Settlement approved and funds released")
            onActionComplete()
        } catch (error) {
            toast.error("Failed to approve settlement")
        } finally {
            setActionLoading(false)
        }
    }

    const handleReject = async () => {
        setActionLoading(true)
        try {
            await rejectExpenseRequest(request.id)
            toast.success("Settlement request rejected")
            onActionComplete()
        } catch (error) {
            toast.error("Failed to reject settlement")
        } finally {
            setActionLoading(false)
        }
    }

    const getDocUrl = (docId: string) => {
        return `${API_BASE_URL}/sensitive/${docId}`
    }

    const vendorAccount = typeof request.vendor_account === 'string'
        ? JSON.parse(request.vendor_account)
        : request.vendor_account

    return (
        <div className="fixed inset-0 z-50 bg-background/80 backdrop-blur-sm flex items-center justify-center p-4">
            <div className="bg-background border rounded-lg shadow-lg w-full max-w-7xl h-[90vh] flex flex-col">
                <div className="flex items-center justify-between p-4 border-b">
                    <div>
                        <h2 className="text-xl font-bold">Settlement Review</h2>
                        <p className="text-sm text-muted-foreground">Request ID: {request.id} • {request.purpose}</p>
                    </div>
                    <div className="flex items-center gap-2">
                        <Button variant="ghost" onClick={onClose}>Close</Button>
                    </div>
                </div>

                <div className="flex-1 flex overflow-hidden">
                    {/* Left Panel: Details */}
                    <div className="w-1/3 border-r p-6 overflow-y-auto space-y-6">
                        <div className="space-y-4">
                            <h3 className="font-semibold text-lg">Wire Details</h3>
                            <div className="bg-muted p-4 rounded-md space-y-3 text-sm">
                                <div className="grid grid-cols-3 gap-2">
                                    <span className="text-muted-foreground">Amount:</span>
                                    <span className="col-span-2 font-bold text-lg">${request.amount.toLocaleString()}</span>
                                </div>
                                <Separator />
                                <div className="grid grid-cols-3 gap-2">
                                    <span className="text-muted-foreground">Beneficiary:</span>
                                    <span className="col-span-2 font-medium">{request.vendor_name}</span>
                                </div>
                                <div className="grid grid-cols-3 gap-2">
                                    <span className="text-muted-foreground">Bank Name:</span>
                                    <span className="col-span-2">{vendorAccount.bankName}</span>
                                </div>
                                <div className="grid grid-cols-3 gap-2">
                                    <span className="text-muted-foreground">Account #:</span>
                                    <span className="col-span-2 font-mono bg-background px-1 rounded">{vendorAccount.accountNumber}</span>
                                </div>
                                <div className="grid grid-cols-3 gap-2">
                                    <span className="text-muted-foreground">Routing:</span>
                                    <span className="col-span-2 font-mono bg-background px-1 rounded">{vendorAccount.routingNumber}</span>
                                </div>
                                <div className="grid grid-cols-3 gap-2">
                                    <span className="text-muted-foreground">Reference:</span>
                                    <span className="col-span-2 break-words">{vendorAccount.reference}</span>
                                </div>
                            </div>
                        </div>

                        <div className="space-y-4">
                            <h3 className="font-semibold text-lg">Verification Checklist</h3>
                            <div className="space-y-2 text-sm">
                                <div className="flex items-start gap-2">
                                    <input type="checkbox" id="check1" className="mt-1" />
                                    <label htmlFor="check1">Beneficiary matches Title Company / Escrow Agent name exactly.</label>
                                </div>
                                <div className="flex items-start gap-2">
                                    <input type="checkbox" id="check2" className="mt-1" />
                                    <label htmlFor="check2">Account number matches Wire Instructions PDF.</label>
                                </div>
                                <div className="flex items-start gap-2">
                                    <input type="checkbox" id="check3" className="mt-1" />
                                    <label htmlFor="check3">Routing number matches Wire Instructions PDF.</label>
                                </div>
                                <div className="flex items-start gap-2">
                                    <input type="checkbox" id="check4" className="mt-1" />
                                    <label htmlFor="check4">PSA is signed and valid.</label>
                                </div>
                            </div>
                        </div>

                        <div className="pt-4 flex gap-3">
                            <Button
                                variant="destructive"
                                className="w-full"
                                onClick={handleReject}
                                disabled={actionLoading}
                            >
                                {actionLoading ? <Loader2 className="h-4 w-4 animate-spin" /> : <XCircle className="mr-2 h-4 w-4" />}
                                Reject
                            </Button>
                            <Button
                                className="w-full"
                                onClick={handleApprove}
                                disabled={actionLoading}
                            >
                                {actionLoading ? <Loader2 className="h-4 w-4 animate-spin" /> : <CheckCircle className="mr-2 h-4 w-4" />}
                                Approve & Whitelist
                            </Button>
                        </div>
                    </div>

                    {/* Right Panel: Document Viewer */}
                    <div className="flex-1 flex flex-col bg-muted/20">
                        <div className="flex items-center border-b bg-background px-4">
                            <Button
                                variant={activeDoc === 'invoice' ? 'default' : 'ghost'}
                                className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary"
                                onClick={() => setActiveDoc('invoice')}
                            >
                                Wire Instructions
                            </Button>
                            <Button
                                variant={activeDoc === 'contract' ? 'default' : 'ghost'}
                                className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary"
                                onClick={() => setActiveDoc('contract')}
                            >
                                Purchase Agreement (PSA)
                            </Button>
                            <div className="ml-auto">
                                <Button variant="ghost" size="sm" onClick={() => window.open(getDocUrl(activeDoc === 'invoice' ? request.invoice_doc_id : request.contract_doc_id), '_blank')}>
                                    <ExternalLink className="h-4 w-4" /> Open in New Tab
                                </Button>
                            </div>
                        </div>
                        <div className="flex-1 p-4">
                            <iframe
                                src={getDocUrl(activeDoc === 'invoice' ? request.invoice_doc_id : request.contract_doc_id)}
                                className="w-full h-full border rounded bg-white"
                                title="Document Viewer"
                            />
                        </div>
                    </div>
                </div>
            </div>
        </div>
    )
}
