"use client"

import { useEffect, useState } from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { toast } from "sonner"
import { getExpenseRequestsPaginated, ExpenseRequest } from "@/lib/api"
import { Loader2, FileText, CheckCircle2, XCircle, AlertCircle } from "lucide-react"
import { ReimbursementReviewModal } from "@/components/expenses/ReimbursementReviewModal"
import { useSearchParams } from "next/navigation"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"

export default function CustodianReimbursementsPage() {
    const [requests, setRequests] = useState<ExpenseRequest[]>([])
    const [loading, setLoading] = useState(true)
    const [reviewingRequest, setReviewingRequest] = useState<ExpenseRequest | null>(null)
    const [viewingRequest, setViewingRequest] = useState<ExpenseRequest | null>(null)
    const searchParams = useSearchParams()

    // Pagination & Filtering State
    const [page, setPage] = useState(1)
    const [totalPages, setTotalPages] = useState(1)
    const [search, setSearch] = useState("")
    const [assetName, setAssetName] = useState("")
    const [startDate, setStartDate] = useState("")
    const [endDate, setEndDate] = useState("")
    const [statusFilter, setStatusFilter] = useState("PENDING")
    const [startDateType, setStartDateType] = useState("text")
    const [endDateType, setEndDateType] = useState("text")
    const limit = 50

    const fetchRequests = async () => {
        try {
            setLoading(true)
            const data = await getExpenseRequestsPaginated({
                page,
                limit,
                status: statusFilter === "all" ? undefined : statusFilter,
                search: search || undefined,
                assetName: assetName || undefined,
                startDate: startDate || undefined,
                endDate: endDate || undefined
            })
            // FILTER: Only show "REIMBURSEMENT:" requests
            const reimbursementRequests = data.data.filter(r => r.purpose?.startsWith("REIMBURSEMENT:"))

            // Note: Client-side filtering applies after pagination fetch, which isn't ideal but works for small datasets. 
            // Ideally backend should support "type" filter or "purpose prefix" filter.
            // For now, consistent with existing "Expenses" page logic (which we will also update).

            setRequests(reimbursementRequests)
            setTotalPages(data.pagination.totalPages)

            // Check for requestId in URL (only on first load or if needed)
            const requestId = searchParams.get('requestId')
            if (requestId && !reviewingRequest) {
                const req = reimbursementRequests.find(r => r.id === parseInt(requestId))
                if (req) {
                    setReviewingRequest(req)
                }
            }
        } catch (error) {
            console.error("Failed to load requests:", error)
            toast.error("Failed to load requests")
        } finally {
            setLoading(false)
        }
    }

    useEffect(() => {
        // Debounce search
        const timeoutId = setTimeout(() => {
            fetchRequests()
        }, 300)

        return () => clearTimeout(timeoutId)
    }, [page, statusFilter, search, assetName, startDate, endDate, searchParams])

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
        <div className="flex-1 space-y-6 p-8 pt-6">
            <div className="flex items-center justify-between">
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Reimbursement Approvals</h2>
                    <p className="text-muted-foreground">Manage issuer reimbursement claims (SPV, Legal, SaaS, etc.)</p>
                </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-4 mb-6">
                <div className="space-y-2">
                    <Label htmlFor="search">Search</Label>
                    <Input
                        id="search"
                        placeholder="Search purpose..."
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </div>
                <div className="space-y-2">
                    <Label htmlFor="assetName">Asset Name</Label>
                    <Input
                        id="assetName"
                        placeholder="Asset Name..."
                        value={assetName}
                        onChange={(e) => setAssetName(e.target.value)}
                    />
                </div>
                <div className="space-y-2">
                    <Label htmlFor="status">Status</Label>
                    <select
                        id="status"
                        className="flex h-10 w-full items-center justify-between rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                        value={statusFilter}
                        onChange={(e) => setStatusFilter(e.target.value)}
                    >
                        <option value="all">All Statuses</option>
                        <option value="PENDING">Pending</option>
                        <option value="APPROVED">Approved</option>
                        <option value="PAID">Paid</option>
                        <option value="REJECTED">Rejected</option>
                    </select>
                </div>
                <div className="space-y-2">
                    <Label htmlFor="startDate">Start Date</Label>
                    <Input
                        id="startDate"
                        type={startDateType}
                        placeholder="Select Date"
                        value={startDate}
                        onFocus={() => setStartDateType("date")}
                        onBlur={() => !startDate && setStartDateType("text")}
                        onChange={(e) => setStartDate(e.target.value)}
                    />
                </div>
                <div className="space-y-2">
                    <Label htmlFor="endDate">End Date</Label>
                    <Input
                        id="endDate"
                        type={endDateType}
                        placeholder="Select Date"
                        value={endDate}
                        onFocus={() => setEndDateType("date")}
                        onBlur={() => !endDate && setEndDateType("text")}
                        onChange={(e) => setEndDate(e.target.value)}
                    />
                </div>
            </div>

            <div className="border rounded-md">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Date</TableHead>
                            <TableHead>Asset</TableHead>
                            <TableHead>Type / Purpose</TableHead>
                            <TableHead>Amount</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead className="text-right">Actions</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell colSpan={6} className="h-24 text-center">
                                    <Loader2 className="h-6 w-6 animate-spin mx-auto" />
                                </TableCell>
                            </TableRow>
                        ) : requests.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={6} className="h-24 text-center">
                                    No reimbursement requests found.
                                </TableCell>
                            </TableRow>
                        ) : (
                            requests.map((req) => (
                                <TableRow key={req.id}>
                                    <TableCell>{new Date(req.created_at).toLocaleDateString()}</TableCell>
                                    <TableCell>
                                        <div className="font-medium">{req.asset?.name || `ID: ${req.asset_id}`}</div>
                                    </TableCell>
                                    <TableCell>
                                        <div className="font-medium">
                                            {req.purpose.replace("REIMBURSEMENT: ", "").split(" - ")[0]}
                                        </div>
                                        <div className="text-xs text-muted-foreground w-[300px] truncate">
                                            {req.purpose.split(" - ")[1] || req.purpose}
                                        </div>
                                    </TableCell>
                                    <TableCell className="font-medium">${req.amount.toLocaleString()}</TableCell>
                                    <TableCell>
                                        {getStatusBadge(req.status)}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        {req.status === 'PENDING' ? (
                                            <div className="flex justify-end gap-2">
                                                <Button size="sm" onClick={() => setReviewingRequest(req)}>
                                                    Audit
                                                </Button>
                                            </div>
                                        ) : (
                                            <Button size="sm" variant="outline" onClick={() => setViewingRequest(req)}>
                                                View
                                            </Button>
                                        )}
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
            </div>

            {/* Pagination Controls */}
            <div className="flex items-center justify-end space-x-2 py-4">
                <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setPage(p => Math.max(1, p - 1))}
                    disabled={page === 1}
                >
                    Previous
                </Button>
                <div className="text-sm text-muted-foreground">
                    Page {page} of {Math.max(1, totalPages)}
                </div>
                <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setPage(p => Math.min(totalPages, p + 1))}
                    disabled={page === totalPages || totalPages === 0}
                >
                    Next
                </Button>
            </div>

            {reviewingRequest && (
                <ReimbursementReviewModal
                    request={reviewingRequest}
                    onClose={() => setReviewingRequest(null)}
                    onActionComplete={() => {
                        setReviewingRequest(null)
                        fetchRequests()
                    }}
                />
            )}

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
