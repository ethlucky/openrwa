"use client"

import { useEffect, useState, Suspense } from "react"
import { useParams, useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { ArrowLeft, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { getAsset, getBudgets, getExpenseRequests, getVendors, Asset, ExpenseBudget, ExpenseRequest, AssetVendor, API_BASE_URL } from "@/lib/api"
import { BudgetList as BudgetListComponent } from "@/components/expenses/BudgetList"
import { VendorList } from "@/components/expenses/VendorList"
import { ExpenseRequestForm } from "@/components/expenses/ExpenseRequestForm"

import {
    Card,
    CardContent,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import {
    Dialog,
    DialogContent,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { FileText, Building2, CreditCard, Calendar } from "lucide-react"
import Link from "next/link" // Added Link import

export default function AssetExpensesPage() {
    const params = useParams()
    const router = useRouter()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [budgets, setBudgets] = useState<ExpenseBudget[]>([])
    const [requests, setRequests] = useState<ExpenseRequest[]>([])
    const [vendors, setVendors] = useState<AssetVendor[]>([])
    const [loading, setLoading] = useState(true)
    const [selectedBudget, setSelectedBudget] = useState<number | null>(null)
    const [selectedRequest, setSelectedRequest] = useState<ExpenseRequest | null>(null)
    const [editingRequest, setEditingRequest] = useState<ExpenseRequest | null>(null)

    const fetchData = async () => {
        if (!params.id) return
        try {
            const assetId = parseInt(params.id as string)
            const [assetData, budgetsData, requestsData, vendorsData] = await Promise.all([
                getAsset(params.id as string),
                getBudgets(assetId),
                getExpenseRequests(assetId),
                getVendors(assetId)
            ])
            setAsset(assetData)
            setBudgets(budgetsData)
            setRequests(requestsData)
            setVendors(vendorsData)
        } catch (error) {
            console.error("Failed to load asset data:", error)
            toast.error("Failed to load asset details")
        } finally {
            setLoading(false)
        }
    }

    useEffect(() => {
        fetchData()
    }, [params.id])

    const filteredRequests = selectedBudget
        ? requests.filter(r => r.budget_id === selectedBudget)
        : requests

    if (loading) {
        return <div className="flex justify-center p-8"><Loader2 className="h-8 w-8 animate-spin" /></div>
    }

    if (!asset) {
        return <div className="p-8">Asset not found</div>
    }

    return (
        <div className="p-6 space-y-6">
            <div className="flex items-center space-x-4 mb-6">
                <Link href="/issuer/expenses">
                    <Button variant="ghost" size="icon"><ArrowLeft className="h-4 w-4" /></Button>
                </Link>
                <div>
                    <h1 className="text-2xl font-bold tracking-tight">{asset.name} - Expenses</h1>
                    <p className="text-muted-foreground">Manage renovation budget and expense requests</p>
                </div>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 space-y-6">
                    <BudgetListComponent
                        assetId={parseInt(params.id as string)}
                        budgets={budgets}
                        requests={requests}
                        selectedBudget={selectedBudget}
                        onSelectBudget={setSelectedBudget}
                        onRefresh={fetchData}
                    />

                    <Card>
                        <CardHeader><CardTitle>Expense Requests History {selectedBudget && "(Filtered)"}</CardTitle></CardHeader>
                        <CardContent>
                            {filteredRequests.length > 0 ? (
                                <div className="rounded-md border">
                                    <Table>
                                        <TableHeader>
                                            <TableRow>
                                                <TableHead>Date</TableHead>
                                                <TableHead>Budget Item</TableHead>
                                                <TableHead>Purpose</TableHead>
                                                <TableHead>Status</TableHead>
                                                <TableHead className="text-right">Amount</TableHead>
                                                <TableHead className="text-right">Actions</TableHead>
                                            </TableRow>
                                        </TableHeader>
                                        <TableBody>
                                            {filteredRequests.map(req => (
                                                <TableRow
                                                    key={req.id}
                                                    className="cursor-pointer hover:bg-muted/50"
                                                    onClick={() => setSelectedRequest(req)}
                                                >
                                                    <TableCell className="whitespace-nowrap">
                                                        {new Date(req.created_at).toLocaleDateString()}
                                                    </TableCell>
                                                    <TableCell>
                                                        <div className="font-medium text-blue-600">{req.budget?.item_name}</div>
                                                        <div className="text-xs text-muted-foreground">{req.budget?.category}</div>
                                                    </TableCell>
                                                    <TableCell className="max-w-[200px] truncate" title={req.purpose}>
                                                        {req.purpose}
                                                    </TableCell>
                                                    <TableCell>
                                                        <Badge variant={
                                                            req.status === 'PAID' ? 'default' :
                                                                req.status === 'REJECTED' ? 'destructive' : 'secondary'
                                                        }>{req.status}</Badge>
                                                    </TableCell>
                                                    <TableCell className="text-right font-bold">
                                                        ${req.amount.toLocaleString()}
                                                    </TableCell>
                                                    <TableCell className="text-right">
                                                        {req.status === 'REJECTED' && (
                                                            <Button
                                                                size="sm"
                                                                variant="outline"
                                                                onClick={(e) => {
                                                                    e.stopPropagation()
                                                                    setEditingRequest(req)
                                                                }}
                                                            >
                                                                Edit
                                                            </Button>
                                                        )}
                                                    </TableCell>
                                                </TableRow>
                                            ))}
                                        </TableBody>
                                    </Table>
                                </div>
                            ) : (
                                <div className="text-center py-8 text-muted-foreground">
                                    No expense requests found.
                                </div>
                            )}
                        </CardContent>
                    </Card>
                </div>

                <div className="space-y-6">
                    <Card>
                        <CardHeader><CardTitle>New Expense Request</CardTitle></CardHeader>
                        <CardContent>
                            <ExpenseRequestForm
                                assetId={parseInt(params.id as string)}
                                budgets={budgets}
                                requests={requests}
                                vendors={vendors}
                                onSuccess={fetchData}
                            />
                        </CardContent>
                    </Card>
                </div>
            </div>

            <Dialog open={!!selectedRequest} onOpenChange={(open) => !open && setSelectedRequest(null)}>
                <DialogContent className="max-w-2xl">
                    <DialogHeader>
                        <DialogTitle>Expense Request Details</DialogTitle>
                    </DialogHeader>
                    {selectedRequest && (
                        <div className="space-y-6">
                            <div className="grid grid-cols-2 gap-6">
                                <div className="space-y-1">
                                    <div className="text-sm text-muted-foreground">Purpose</div>
                                    <div className="font-medium text-lg">{selectedRequest.purpose}</div>
                                </div>
                                <div className="space-y-1 text-right">
                                    <div className="text-sm text-muted-foreground">Amount</div>
                                    <div className="font-bold text-2xl">${selectedRequest.amount.toLocaleString()}</div>
                                </div>
                            </div>

                            <div className="flex items-center justify-between p-4 bg-muted/50 rounded-lg">
                                <div className="flex items-center space-x-2">
                                    <Badge variant={
                                        selectedRequest.status === 'PAID' ? 'default' :
                                            selectedRequest.status === 'REJECTED' ? 'destructive' : 'secondary'
                                    }>{selectedRequest.status}</Badge>
                                    <span className="text-sm text-muted-foreground">
                                        Created on {new Date(selectedRequest.created_at).toLocaleDateString()}
                                    </span>
                                </div>
                                {selectedRequest.status === 'REJECTED' && (
                                    <Button
                                        size="sm"
                                        onClick={() => {
                                            setEditingRequest(selectedRequest)
                                            setSelectedRequest(null)
                                        }}
                                    >
                                        Edit Request
                                    </Button>
                                )}
                            </div>

                            <div className="grid md:grid-cols-2 gap-6">
                                <div className="space-y-4">
                                    <div className="flex items-center space-x-2 text-primary">
                                        <Building2 className="h-4 w-4" />
                                        <h3 className="font-semibold">Vendor Details</h3>
                                    </div>
                                    <div className="space-y-2 text-sm border p-3 rounded-md">
                                        <div className="grid grid-cols-3 gap-2">
                                            <span className="text-muted-foreground">Name:</span>
                                            <span className="col-span-2 font-medium">{selectedRequest.vendor_name}</span>
                                        </div>
                                        <div className="grid grid-cols-3 gap-2">
                                            <span className="text-muted-foreground">Bank:</span>
                                            <span className="col-span-2 font-medium">
                                                {(selectedRequest.vendor_account as any)?.bankName || 'N/A'}
                                            </span>
                                        </div>
                                    </div>
                                </div>

                                <div className="space-y-4">
                                    <div className="flex items-center space-x-2 text-primary">
                                        <CreditCard className="h-4 w-4" />
                                        <h3 className="font-semibold">Budget Allocation</h3>
                                    </div>
                                    <div className="space-y-2 text-sm border p-3 rounded-md">
                                        <div className="grid grid-cols-3 gap-2">
                                            <span className="text-muted-foreground">Item:</span>
                                            <span className="col-span-2 font-medium">{selectedRequest.budget?.item_name}</span>
                                        </div>
                                        <div className="grid grid-cols-3 gap-2">
                                            <span className="text-muted-foreground">Category:</span>
                                            <span className="col-span-2 font-medium">{selectedRequest.budget?.category}</span>
                                        </div>
                                    </div>
                                </div>
                            </div>

                            <div className="space-y-4">
                                <div className="flex items-center space-x-2 text-primary">
                                    <FileText className="h-4 w-4" />
                                    <h3 className="font-semibold">Documents</h3>
                                </div>
                                <div className="grid grid-cols-2 gap-4">
                                    {selectedRequest.invoice_doc_id ? (
                                        <a
                                            href={`${API_BASE_URL}/sensitive/${selectedRequest.invoice_doc_id}`}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                            className="flex items-center p-3 border rounded-md hover:bg-muted transition-colors group"
                                        >
                                            <FileText className="h-8 w-8 text-blue-500 mr-3 group-hover:scale-110 transition-transform" />
                                            <div>
                                                <div className="font-medium text-sm">Invoice</div>
                                                <div className="text-xs text-muted-foreground">Click to view</div>
                                            </div>
                                        </a>
                                    ) : (
                                        <div className="flex items-center p-3 border rounded-md bg-muted/20 opacity-50">
                                            <FileText className="h-8 w-8 text-muted-foreground mr-3" />
                                            <div className="text-sm text-muted-foreground">No Invoice</div>
                                        </div>
                                    )}

                                    {selectedRequest.contract_doc_id ? (
                                        <a
                                            href={`${API_BASE_URL}/sensitive/${selectedRequest.contract_doc_id}`}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                            className="flex items-center p-3 border rounded-md hover:bg-muted transition-colors group"
                                        >
                                            <FileText className="h-8 w-8 text-purple-500 mr-3 group-hover:scale-110 transition-transform" />
                                            <div>
                                                <div className="font-medium text-sm">Contract</div>
                                                <div className="text-xs text-muted-foreground">Click to view</div>
                                            </div>
                                        </a>
                                    ) : (
                                        <div className="flex items-center p-3 border rounded-md bg-muted/20 opacity-50">
                                            <FileText className="h-8 w-8 text-muted-foreground mr-3" />
                                            <div className="text-sm text-muted-foreground">No Contract</div>
                                        </div>
                                    )}
                                </div>
                            </div>
                        </div>
                    )}
                </DialogContent>
            </Dialog>

            <Dialog open={!!editingRequest} onOpenChange={(open) => !open && setEditingRequest(null)}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>Edit Expense Request</DialogTitle>
                    </DialogHeader>
                    {editingRequest && (
                        <ExpenseRequestForm
                            assetId={parseInt(params.id as string)}
                            budgets={budgets}
                            requests={requests}
                            vendors={vendors}
                            onSuccess={() => {
                                setEditingRequest(null)
                                fetchData()
                            }}
                            initialData={editingRequest}
                        />
                    )}
                </DialogContent>
            </Dialog>
        </div>
    )
}
