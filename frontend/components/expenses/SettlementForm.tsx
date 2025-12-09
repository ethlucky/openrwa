"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { createExpenseRequest, ExpenseBudget, uploadFile } from "@/lib/api"
import { FileUpload } from "@/components/ui/file-upload"
import { toast } from "sonner"
import { Loader2, AlertTriangle } from "lucide-react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"

interface SettlementFormProps {
    assetId: number
    budgets: ExpenseBudget[]
    onSuccess: () => void
}

export function SettlementForm({ assetId, budgets, onSuccess }: SettlementFormProps) {
    const [loading, setLoading] = useState(false)
    const [formData, setFormData] = useState({
        amount: "",
        beneficiaryName: "",
        bankName: "",
        accountNumber: "",
        routingNumber: "",
        reference: "",
        psaFile: null as File | null,
        wireFile: null as File | null
    })



    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setLoading(true)

        // Validation: Beneficiary Name should not look like a personal name (simple check)
        if (formData.beneficiaryName.split(' ').length < 2) {
            toast.error("Beneficiary Name must be a full company name (Title Company or Escrow Agent)")
            setLoading(false)
            return
        }

        try {
            // 1. Upload Files
            let contractDocID = ""
            let invoiceDocID = "" // We'll use this for Wire Instructions

            if (formData.psaFile) {
                const res = await uploadFile(formData.psaFile, 'sensitive', 'contract')
                contractDocID = res.filename
            } else {
                toast.error("Purchase Agreement (PSA) is required")
                setLoading(false)
                return
            }

            if (formData.wireFile) {
                const res = await uploadFile(formData.wireFile, 'sensitive', 'invoice')
                invoiceDocID = res.filename
            } else {
                toast.error("Wire Instructions are required")
                setLoading(false)
                return
            }

            // 2. Find or Create a "Settlement" Budget (For MVP, we might just pick the first one or a specific one)
            // Ideally, we should have a specific budget category for this. 
            // For now, we'll try to find one with "Settlement" or "Acquisition" in the name, or default to the first one with enough funds.
            const settlementBudget = budgets.find(b =>
                (b.item_name.toLowerCase().includes('settlement') || b.item_name.toLowerCase().includes('acquisition')) &&
                b.remaining_amount >= parseFloat(formData.amount)
            ) || budgets.find(b => b.remaining_amount >= parseFloat(formData.amount))

            if (!settlementBudget) {
                toast.error("No suitable budget found with sufficient funds for this settlement.")
                setLoading(false)
                return
            }

            // 3. Submit Request
            await createExpenseRequest(assetId, {
                budget_id: settlementBudget.id,
                purpose: `Settlement Payout: ${formData.reference}`,
                amount: parseFloat(formData.amount),
                vendor_id: 0,
                vendor_name: formData.beneficiaryName,
                vendor_account: {
                    bank_name: formData.bankName,
                    account_number: formData.accountNumber,
                    routing_number: formData.routingNumber,
                    reference: formData.reference
                },
                invoice_doc_id: invoiceDocID, // Wire Instructions
                contract_doc_id: contractDocID, // PSA
                type: 'SETTLEMENT'
            })

            toast.success("Settlement request submitted successfully")
            onSuccess()
            // Reset form
            setFormData({
                amount: "",
                beneficiaryName: "",
                bankName: "",
                accountNumber: "",
                routingNumber: "",
                reference: "",
                psaFile: null,
                wireFile: null
            })
        } catch (error) {
            console.error(error)
            toast.error("Failed to submit settlement request")
        } finally {
            setLoading(false)
        }
    }

    return (
        <form onSubmit={handleSubmit} className="space-y-6">
            <Alert variant="default" className="bg-blue-50 border-blue-200">
                <AlertTriangle className="h-4 w-4 text-blue-600" />
                <AlertTitle className="text-blue-800">Wire Instructions Requirement</AlertTitle>
                <AlertDescription className="text-blue-700">
                    Beneficiary Name must be the <strong>Title Company</strong> or <strong>Escrow Agent</strong>. Personal names are strictly prohibited.
                </AlertDescription>
            </Alert>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="space-y-2">
                    <Label>Amount ($)</Label>
                    <Input
                        type="number"
                        placeholder="0.00"
                        value={formData.amount}
                        onChange={e => setFormData({ ...formData, amount: e.target.value })}
                        required
                    />
                </div>

                <div className="space-y-2">
                    <Label>Beneficiary Name (Title Co / Escrow Agent)</Label>
                    <Input
                        placeholder="e.g. First American Title Insurance Company"
                        value={formData.beneficiaryName}
                        onChange={e => setFormData({ ...formData, beneficiaryName: e.target.value })}
                        required
                    />
                </div>

                <div className="space-y-2">
                    <Label>Bank Name</Label>
                    <Input
                        placeholder="e.g. Bank of America"
                        value={formData.bankName}
                        onChange={e => setFormData({ ...formData, bankName: e.target.value })}
                        required
                    />
                </div>

                <div className="space-y-2">
                    <Label>Account Number</Label>
                    <Input
                        placeholder="Account Number"
                        value={formData.accountNumber}
                        onChange={e => setFormData({ ...formData, accountNumber: e.target.value })}
                        required
                    />
                </div>

                <div className="space-y-2">
                    <Label>Routing / SWIFT Code</Label>
                    <Input
                        placeholder="Routing Number"
                        value={formData.routingNumber}
                        onChange={e => setFormData({ ...formData, routingNumber: e.target.value })}
                        required
                    />
                </div>

                <div className="space-y-2 md:col-span-2">
                    <Label>Reference / Memo</Label>
                    <Input
                        placeholder="e.g. Purchase of Property [Address] Ref#12345"
                        value={formData.reference}
                        onChange={e => setFormData({ ...formData, reference: e.target.value })}
                        required
                    />
                </div>

                <div className="space-y-2">
                    <Label>Purchase Agreement (PSA)</Label>
                    <FileUpload
                        value={formData.psaFile}
                        onChange={(file) => setFormData(prev => ({ ...prev, psaFile: file }))}
                        accept=".pdf"
                        label="Upload Signed PSA (PDF)"
                    />
                    <p className="text-xs text-muted-foreground">Upload the signed PSA as PDF.</p>
                </div>

                <div className="space-y-2">
                    <Label>Wire Instructions Letter</Label>
                    <FileUpload
                        value={formData.wireFile}
                        onChange={(file) => setFormData(prev => ({ ...prev, wireFile: file }))}
                        accept=".pdf"
                        label="Upload Wire Instructions (PDF)"
                    />
                    <p className="text-xs text-muted-foreground">Upload the official wire instructions from the Title Company.</p>
                </div>
            </div>

            <Button type="submit" className="w-full" disabled={loading}>
                {loading ? <><Loader2 className="mr-2 h-4 w-4 animate-spin" /> Submitting...</> : "Submit Settlement Request"}
            </Button>
        </form>
    )
}
