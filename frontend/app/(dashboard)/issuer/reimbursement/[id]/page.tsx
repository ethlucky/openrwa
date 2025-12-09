"use client"

import { useState, useEffect } from "react"
import { useRouter, useParams } from "next/navigation"
import { useAccount } from "wagmi"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { ArrowLeft, Loader2, Upload, FileText, Plus, Trash2, DollarSign, CheckCircle2, AlertCircle, Eye } from "lucide-react"
import { toast } from "sonner"
import { getAssetById, Asset, uploadFile, createExpenseRequest, getBudgets, getVendors, getExpenseRequests, ExpenseBudget, AssetVendor, ExpenseRequest } from "@/lib/api"
import { Separator } from "@/components/ui/separator"
import { Badge } from "@/components/ui/badge"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { format } from "date-fns"
import { ReimbursementReviewModal } from "@/components/expenses/ReimbursementReviewModal"

interface ReimbursementItem {
    id: string
    type: string
    customType?: string
    amount: string
    notes: string
    file: File | null
}

export default function ReimbursementPage() {
    const router = useRouter()
    const params = useParams()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [submitting, setSubmitting] = useState(false)
    const [budgets, setBudgets] = useState<ExpenseBudget[]>([])
    const [vendors, setVendors] = useState<AssetVendor[]>([])
    const [requests, setRequests] = useState<ExpenseRequest[]>([])
    const [viewingRequest, setViewingRequest] = useState<ExpenseRequest | null>(null)

    // Multiple Items State
    const [items, setItems] = useState<ReimbursementItem[]>([
        { id: '1', type: '', customType: '', amount: '', notes: '', file: null }
    ])

    const { address } = useAccount()

    useEffect(() => {
        if (params.id) {
            loadData()
        }
    }, [params.id])

    const loadData = async () => {
        try {
            const assetId = parseInt(params.id as string)
            const [assetData, budgetData, vendorData, requestsData] = await Promise.all([
                getAssetById(assetId),
                getBudgets(assetId),
                getVendors(assetId),
                getExpenseRequests(assetId)
            ])
            setAsset(assetData)
            setBudgets(budgetData)
            setVendors(vendorData)
            setRequests(requestsData.filter(r => r.purpose?.startsWith("REIMBURSEMENT:")))
        } catch (error) {
            console.error("Failed to load data:", error)
            toast.error("Failed to load asset details")
        } finally {
            setLoading(false)
        }
    }

    const addItem = () => {
        setItems([...items, { id: Math.random().toString(36).substr(2, 9), type: '', customType: '', amount: '', notes: '', file: null }])
    }

    const removeItem = (id: string) => {
        if (items.length === 1) return
        setItems(items.filter(item => item.id !== id))
    }

    const updateItem = (id: string, field: keyof ReimbursementItem, value: any) => {
        setItems(items.map(item => item.id === id ? { ...item, [field]: value } : item))
    }

    const calculateTotal = () => {
        return items.reduce((sum, item) => sum + (parseFloat(item.amount) || 0), 0)
    }

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        if (!asset) return

        // Validation
        for (const item of items) {
            if (!item.type || !item.amount || !item.file) {
                toast.error("Please fill in all required fields for all items")
                return
            }
            if (item.type === 'Other' && !item.customType) {
                toast.error("Please specify the expense type for 'Other'")
                return
            }
        }

        setSubmitting(true)
        try {
            // Find dependencies (budget, vendor) - reusable for all
            const budget = budgets[0]
            if (!budget) {
                toast.error("No expense budget found for this asset. Please create a budget first.")
                setSubmitting(false)
                return
            }

            // Vendor is optional now. If not found, use dummy defaults but include wallet address.
            const vendor = vendors[0]
            const vendorId = vendor ? vendor.id : 0
            const vendorName = vendor ? vendor.name : "Issuer (Self-Reimbursement)"
            const vendorAccount = vendor ? {
                bank_name: vendor.bank_name,
                account_number: vendor.account_number,
                routing_number: vendor.routing_number
            } : {
                bank_name: "Issuer Wallet",
                account_number: address || "0x0000000000000000000000000000000000000000",
                routing_number: "ERC20"
            }

            // Process each item
            let completed = 0
            for (const item of items) {
                // 1. Upload Proof
                const uploadResp = await uploadFile(item.file!, 'sensitive')

                // Determine final type string
                const finalType = item.type === 'Other' ? item.customType : item.type

                // 2. Create Request
                await createExpenseRequest(asset.id, {
                    budget_id: budget.id,
                    vendor_id: vendorId,
                    vendor_name: vendorName,
                    vendor_account: vendorAccount,
                    amount: parseFloat(item.amount),
                    purpose: `REIMBURSEMENT: ${finalType} - ${item.notes}`,
                    invoice_doc_id: uploadResp.filename,
                    contract_doc_id: "",
                })
                completed++
            }

            toast.success(`Successfully submitted ${completed} reimbursement claims`)
            // Reload data to show new requests
            loadData()
            // Reset form
            setItems([{ id: Math.random().toString(36).substr(2, 9), type: '', customType: '', amount: '', notes: '', file: null }])

        } catch (error) {
            console.error("Failed to submit reimbursement:", error)
            toast.error("Failed to submit claims. Please try again.")
        } finally {
            setSubmitting(false)
        }
    }

    const getStatusBadge = (status: string) => {
        switch (status) {
            case "PAID":
                return <Badge className="bg-green-500">Approved (Paid)</Badge>
            case "REJECTED":
                return <Badge variant="destructive">Rejected</Badge>
            case "PENDING":
                return <Badge variant="secondary" className="bg-yellow-100 text-yellow-800 hover:bg-yellow-200">Pending Review</Badge>
            default:
                return <Badge variant="outline">{status}</Badge>
        }
    }

    if (loading) return <div className="flex justify-center p-10"><Loader2 className="animate-spin" /></div>
    if (!asset) return <div className="p-10">Asset not found</div>

    return (
        <div className="flex-1 space-y-8 p-8 pt-6">
            <div className="flex items-center gap-4">
                <Button variant="ghost" size="icon" onClick={() => router.back()}>
                    <ArrowLeft className="h-4 w-4" />
                </Button>
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Claim Reimbursement</h2>
                    <p className="text-muted-foreground">Submit claims for operations costs for {asset.name}</p>
                </div>
            </div>

            <div className="max-w-4xl mx-auto space-y-8">
                {/* Submission Form */}
                <form onSubmit={handleSubmit} className="space-y-6">

                    {items.map((item, index) => (
                        <Card key={item.id} className="relative">
                            <CardHeader className="pb-3">
                                <div className="flex justify-between items-center">
                                    <CardTitle className="text-base font-medium">Expense Item #{index + 1}</CardTitle>
                                    {items.length > 1 && (
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            className="text-red-500 hover:text-red-700 hover:bg-red-50 h-8 px-2"
                                            onClick={() => removeItem(item.id)}
                                            type="button"
                                        >
                                            <Trash2 className="h-4 w-4" />
                                        </Button>
                                    )}
                                </div>
                            </CardHeader>
                            <CardContent className="grid gap-4 md:grid-cols-2">
                                <div className="space-y-2">
                                    <Label>Expense Type</Label>
                                    <Select
                                        value={item.type}
                                        onValueChange={(v) => updateItem(item.id, 'type', v)}
                                    >
                                        <SelectTrigger>
                                            <SelectValue placeholder="Select type" />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem
                                                value="SPV Registration"
                                                disabled={items.some(i => i.type === "SPV Registration" && i.id !== item.id)}
                                            >
                                                SPV Registration
                                            </SelectItem>
                                            <SelectItem
                                                value="Legal Consulting"
                                                disabled={items.some(i => i.type === "Legal Consulting" && i.id !== item.id)}
                                            >
                                                Legal Consulting
                                            </SelectItem>
                                            <SelectItem
                                                value="SaaS Fees"
                                                disabled={items.some(i => i.type === "SaaS Fees" && i.id !== item.id)}
                                            >
                                                SaaS Fees
                                            </SelectItem>
                                            <SelectItem value="Other">Other</SelectItem>
                                        </SelectContent>
                                    </Select>
                                    {item.type === 'Other' && (
                                        <Input
                                            placeholder="Specify Other Type"
                                            value={item.customType || ''}
                                            onChange={(e) => updateItem(item.id, 'customType', e.target.value)}
                                            className="mt-2"
                                        />
                                    )}
                                </div>

                                <div className="space-y-2">
                                    <Label>Amount (USDC)</Label>
                                    <div className="relative">
                                        <DollarSign className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                                        <Input
                                            type="number"
                                            placeholder="0.00"
                                            className="pl-9"
                                            value={item.amount}
                                            onChange={e => updateItem(item.id, 'amount', e.target.value)}
                                            required
                                        />
                                    </div>
                                </div>

                                <div className="col-span-2 space-y-2">
                                    <Label>Proof of Payment (Invoice/Receipt)</Label>
                                    <div className="flex items-center gap-4">
                                        <Input
                                            id={`proof-${item.id}`}
                                            type="file"
                                            className="hidden"
                                            onChange={(e) => updateItem(item.id, 'file', e.target.files?.[0] || null)}
                                        />
                                        <label
                                            htmlFor={`proof-${item.id}`}
                                            className="flex-1"
                                        >
                                            <div className={`flex items-center justify-center p-4 border-2 border-dashed rounded-lg cursor-pointer bg-muted/50 transition-colors ${item.file ? 'border-green-500/50 bg-green-50/50' : 'border-muted-foreground/25 hover:bg-muted'}`}>
                                                {item.file ? (
                                                    <div className="flex items-center gap-2 text-sm text-green-700">
                                                        <CheckCircle2 className="h-4 w-4" />
                                                        <span className="truncate max-w-[200px] font-medium">{item.file.name}</span>
                                                        <span className="text-xs text-muted-foreground ml-2">(Click to replace)</span>
                                                    </div>
                                                ) : (
                                                    <div className="flex items-center gap-2 text-sm text-muted-foreground">
                                                        <Upload className="h-4 w-4" />
                                                        <span>Upload Invoice/Receipt</span>
                                                    </div>
                                                )}
                                            </div>
                                        </label>
                                    </div>
                                </div>

                                <div className="col-span-2 space-y-2">
                                    <Label>Notes (Optional)</Label>
                                    <Input
                                        placeholder="Additional details..."
                                        value={item.notes}
                                        onChange={e => updateItem(item.id, 'notes', e.target.value)}
                                    />
                                </div>
                            </CardContent>
                        </Card>
                    ))}

                    <Button
                        type="button"
                        variant="outline"
                        className="w-full border-dashed py-6"
                        onClick={addItem}
                    >
                        <Plus className="mr-2 h-4 w-4" />
                        Add Another Expense Item
                    </Button>

                    <Button type="submit" size="lg" className="w-full" disabled={submitting}>
                        {submitting ? (
                            <>
                                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                                Submitting Claims...
                            </>
                        ) : (
                            <>
                                Submit All Claims ({items.length} items, Total: ${calculateTotal().toLocaleString()})
                            </>
                        )}
                    </Button>
                </form>

                <Separator />

                {/* History Section */}
                <div className="space-y-4">
                    <h3 className="text-xl font-semibold">Reimbursement History</h3>
                    <Card>
                        <CardContent className="p-0">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Date</TableHead>
                                        <TableHead>Type</TableHead>
                                        <TableHead>Amount</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead>Notes</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {requests.length === 0 ? (
                                        <TableRow>
                                            <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                                                No reimbursement claims found.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        requests.map((req) => (
                                            <TableRow key={req.id}>
                                                <TableCell>{format(new Date(req.created_at), 'MMM d, yyyy')}</TableCell>
                                                <TableCell className="font-medium">
                                                    {req.purpose.replace("REIMBURSEMENT: ", "").split(" - ")[0]}
                                                </TableCell>
                                                <TableCell>${req.amount.toLocaleString()}</TableCell>
                                                <TableCell>{getStatusBadge(req.status)}</TableCell>
                                                <TableCell className="max-w-[250px] truncate text-muted-foreground">
                                                    {req.purpose.split(" - ")[1] || "-"}
                                                    {req.status === 'REJECTED' && (
                                                        <div className="text-red-500 text-xs mt-1 flex items-start gap-1">
                                                            <AlertCircle className="h-3 w-3 mt-0.5 min-w-[12px]" />
                                                            <span className="flex-1 break-words">{req.rejection_reason ? `Reason: ${req.rejection_reason}` : "Rejected (Check details)"}</span>
                                                        </div>
                                                    )}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    <Button variant="ghost" size="icon" onClick={() => setViewingRequest(req)}>
                                                        <Eye className="h-4 w-4" />
                                                    </Button>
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

            {viewingRequest && (
                <ReimbursementReviewModal
                    request={viewingRequest}
                    onClose={() => setViewingRequest(null)}
                    onActionComplete={() => setViewingRequest(null)}
                    readOnly
                />
            )}
        </div>
    )
}
