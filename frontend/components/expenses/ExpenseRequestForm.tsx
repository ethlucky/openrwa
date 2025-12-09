import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { createExpenseRequest, updateExpenseRequest, ExpenseBudget, ExpenseRequest, uploadFile, AssetVendor, API_BASE_URL } from "@/lib/api"
import { toast } from "sonner"
import { Loader2, Upload, X, Eye, FileText } from "lucide-react"
import Link from "next/link"

interface ExpenseRequestFormProps {
    assetId: number
    budgets: ExpenseBudget[]
    requests: ExpenseRequest[]
    vendors: AssetVendor[]
    onSuccess: () => void
    initialData?: ExpenseRequest
}

export function ExpenseRequestForm({ assetId, budgets, requests, vendors, onSuccess, initialData }: ExpenseRequestFormProps) {
    const [loading, setLoading] = useState(false)
    const [formData, setFormData] = useState({
        budgetID: "",
        vendorID: "",
        purpose: "",
        amount: "",
        invoiceFile: null as File | null,
        contractFile: null as File | null
    })
    const [existingInvoice, setExistingInvoice] = useState<string | null>(null)
    const [existingContract, setExistingContract] = useState<string | null>(null)

    useEffect(() => {
        if (initialData) {
            console.log('ExpenseRequestForm: initialData.vendor_id =', initialData.vendor_id)
            console.log('ExpenseRequestForm: initialData.vendor_name =', initialData.vendor_name)
            console.log('ExpenseRequestForm: vendors =', vendors.map(v => ({ id: v.id, name: v.name })))

            // Use vendor_id if available, otherwise fall back to name matching
            let vendorId = ""
            if (initialData.vendor_id) {
                const vendor = vendors.find(v => v.id === initialData.vendor_id)
                if (vendor) {
                    vendorId = vendor.id.toString()
                }
            }

            // Fallback to name matching if vendor_id not found
            if (!vendorId && initialData.vendor_name) {
                const vendor = vendors.find(v => v.name === initialData.vendor_name) ||
                    vendors.find(v => v.name.toLowerCase() === initialData.vendor_name.toLowerCase())
                if (vendor) {
                    vendorId = vendor.id.toString()
                }
            }

            console.log('ExpenseRequestForm: matched vendorId =', vendorId)

            setFormData({
                budgetID: initialData.budget_id.toString(),
                vendorID: vendorId,
                purpose: initialData.purpose,
                amount: initialData.amount.toString(),
                invoiceFile: null,
                contractFile: null
            })
            setExistingInvoice(initialData.invoice_doc_id || null)
            setExistingContract(initialData.contract_doc_id || null)
        }
    }, [initialData, vendors])

    const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>, type: 'invoice' | 'contract') => {
        if (e.target.files && e.target.files[0]) {
            setFormData(prev => ({ ...prev, [type === 'invoice' ? 'invoiceFile' : 'contractFile']: e.target.files![0] }))
        }
    }

    const FileUpload = ({ label, file, existingDoc, onRemove, onChange, required = false }: {
        label: string,
        file: File | null,
        existingDoc: string | null,
        onRemove: () => void,
        onChange: (e: React.ChangeEvent<HTMLInputElement>) => void,
        required?: boolean
    }) => {
        if (existingDoc) {
            return (
                <div className="space-y-2">
                    <Label>{label}</Label>
                    <div className="flex items-center justify-between p-3 border rounded-md bg-muted/20">
                        <div className="flex items-center gap-2 overflow-hidden">
                            <FileText className="h-4 w-4 text-blue-500 flex-shrink-0" />
                            <span className="text-sm text-muted-foreground truncate">Existing Document</span>
                        </div>
                        <div className="flex gap-2 flex-shrink-0">
                            <a
                                href={`${API_BASE_URL}/sensitive/${existingDoc}`}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                <Button type="button" variant="ghost" size="icon" className="h-8 w-8">
                                    <Eye className="h-4 w-4" />
                                </Button>
                            </a>
                            <Button type="button" variant="ghost" size="icon" className="h-8 w-8 text-destructive hover:text-destructive" onClick={onRemove}>
                                <X className="h-4 w-4" />
                            </Button>
                        </div>
                    </div>
                </div>
            )
        }

        return (
            <div className="space-y-2">
                <Label>{label} {required && <span className="text-destructive">*</span>}</Label>
                <div className="relative">
                    <Input
                        type="file"
                        onChange={onChange}
                        className="hidden"
                        id={`file-${label}`}
                        required={required && !file}
                    />
                    <label
                        htmlFor={`file-${label}`}
                        className={`flex flex-col items-center justify-center w-full h-32 border-2 border-dashed rounded-lg cursor-pointer hover:bg-muted/50 transition-colors ${file ? 'border-primary bg-primary/5' : 'border-muted-foreground/25'}`}
                    >
                        <div className="flex flex-col items-center justify-center pt-5 pb-6">
                            {file ? (
                                <>
                                    <FileText className="w-8 h-8 mb-2 text-primary" />
                                    <p className="text-sm text-foreground font-medium truncate max-w-[200px]">{file.name}</p>
                                    <p className="text-xs text-muted-foreground">Click to replace</p>
                                </>
                            ) : (
                                <>
                                    <Upload className="w-8 h-8 mb-2 text-muted-foreground" />
                                    <p className="text-sm text-muted-foreground"><span className="font-semibold">Click to upload</span> or drag and drop</p>
                                    <p className="text-xs text-muted-foreground">PDF, PNG, JPG (MAX. 10MB)</p>
                                </>
                            )}
                        </div>
                    </label>
                </div>
            </div>
        )
    }

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setLoading(true)

        try {
            // Validation: Check if amount exceeds budget
            const budgetId = parseInt(formData.budgetID)
            const budget = budgets.find(b => b.id === budgetId)
            if (!budget) {
                toast.error("Invalid budget selected")
                setLoading(false)
                return
            }

            // Get selected vendor
            const vendorId = parseInt(formData.vendorID)
            const vendor = vendors.find(v => v.id === vendorId)
            if (!vendor) {
                toast.error("Invalid vendor selected")
                setLoading(false)
                return
            }

            const newAmount = parseFloat(formData.amount)
            // Exclude current request from calculation if editing
            const existingRequests = requests.filter(r =>
                r.budget_id === budgetId &&
                r.status !== 'REJECTED' &&
                (initialData ? r.id !== initialData.id : true)
            )
            const usedAmount = existingRequests.reduce((sum, r) => sum + r.amount, 0)

            if (usedAmount + newAmount > budget.total_amount) {
                toast.error(`Amount exceeds budget limit. Available: $${(budget.total_amount - usedAmount).toLocaleString()}`)
                setLoading(false)
                return
            }

            // 1. Upload Files
            let invoiceDocID = existingInvoice || ""
            let contractDocID = existingContract || ""

            if (formData.invoiceFile) {
                const resp = await uploadFile(formData.invoiceFile, 'sensitive')
                invoiceDocID = resp.filename
            }
            if (formData.contractFile) {
                const resp = await uploadFile(formData.contractFile, 'sensitive')
                contractDocID = resp.filename
            }

            const requestData = {
                budget_id: budgetId,
                purpose: formData.purpose,
                amount: newAmount,
                vendor_id: vendorId,
                vendor_name: vendor.name,
                vendor_account: {
                    bank_name: vendor.bank_name,
                    account_number: vendor.account_number,
                    routing_number: vendor.routing_number
                },
                invoice_doc_id: invoiceDocID,
                contract_doc_id: contractDocID
            }

            // 2. Create or Update Request
            if (initialData) {
                await updateExpenseRequest(assetId, initialData.id, requestData)
                toast.success("Expense request updated")
            } else {
                await createExpenseRequest(assetId, requestData)
                toast.success("Expense request submitted")
            }

            if (!initialData) {
                setFormData({
                    budgetID: "",
                    vendorID: "",
                    purpose: "",
                    amount: "",
                    invoiceFile: null,
                    contractFile: null
                })
                setExistingInvoice(null)
                setExistingContract(null)
            }
            onSuccess()
        } catch (error) {
            console.error(error)
            toast.error(initialData ? "Failed to update request" : "Failed to submit request")
        } finally {
            setLoading(false)
        }
    }

    return (
        <form onSubmit={handleSubmit} className="space-y-6">
            <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                    <Label>Budget Item</Label>
                    {initialData ? (
                        <div className="p-3 border rounded-md bg-muted/50 text-sm">
                            {initialData.budget?.item_name || budgets.find(b => b.id === initialData.budget_id)?.item_name || 'Unknown'}
                        </div>
                    ) : (
                        <Select value={formData.budgetID} onValueChange={v => setFormData({ ...formData, budgetID: v })} required>
                            <SelectTrigger>
                                <SelectValue placeholder="Select budget item" />
                            </SelectTrigger>
                            <SelectContent>
                                {budgets.map(b => {
                                    const used = requests.filter(r =>
                                        r.budget_id === b.id &&
                                        r.status !== 'REJECTED'
                                    ).reduce((sum, r) => sum + r.amount, 0)
                                    const remaining = b.total_amount - used
                                    return (
                                        <SelectItem key={b.id} value={b.id.toString()}>
                                            {b.item_name} (Remaining: ${remaining.toLocaleString()})
                                        </SelectItem>
                                    )
                                })}
                            </SelectContent>
                        </Select>
                    )}
                </div>
                <div className="space-y-2">
                    <div className="flex items-center gap-2">
                        <Label>Vendor</Label>
                        {!initialData && (
                            <Link
                                href={`/issuer/expenses/${assetId}/vendors`}
                                className="text-xs text-muted-foreground hover:text-primary"
                            >
                                Manage
                            </Link>
                        )}
                    </div>
                    {initialData ? (
                        <div className="p-3 border rounded-md bg-muted/50 text-sm">
                            {initialData.vendor_name}
                        </div>
                    ) : (
                        <Select value={formData.vendorID} onValueChange={v => setFormData({ ...formData, vendorID: v })} required>
                            <SelectTrigger>
                                <SelectValue placeholder="Select vendor" />
                            </SelectTrigger>
                            <SelectContent>
                                {vendors.map(v => (
                                    <SelectItem key={v.id} value={v.id.toString()}>
                                        {v.name} ({v.bank_name})
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    )}
                </div>
            </div>

            <div className="space-y-2">
                <Label>Purpose</Label>
                <Textarea
                    placeholder="Describe the expense..."
                    value={formData.purpose}
                    onChange={e => setFormData({ ...formData, purpose: e.target.value })}
                    required
                    className="min-h-[100px]"
                />
            </div>

            <div className="space-y-2">
                <Label>Amount ($)</Label>
                <Input
                    type="number"
                    placeholder="0.00"
                    value={formData.amount}
                    onChange={e => setFormData({ ...formData, amount: e.target.value })}
                    required
                    className="text-lg font-medium"
                />
            </div>

            <div className="grid grid-cols-2 gap-4">
                <FileUpload
                    label="Invoice"
                    file={formData.invoiceFile}
                    existingDoc={existingInvoice}
                    onRemove={() => setExistingInvoice(null)}
                    onChange={e => handleFileChange(e, 'invoice')}
                    required={!initialData && !existingInvoice}
                />
                <FileUpload
                    label="Contract (Optional)"
                    file={formData.contractFile}
                    existingDoc={existingContract}
                    onRemove={() => setExistingContract(null)}
                    onChange={e => handleFileChange(e, 'contract')}
                />
            </div>

            <Button type="submit" className="w-full h-11 text-base" disabled={loading}>
                {loading ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                {initialData ? "Update Request" : "Submit Request"}
            </Button>
        </form>
    )
}
