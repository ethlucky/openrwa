"use client"

import { useState, useEffect } from "react"
import { useRouter } from "next/navigation"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { FileText, Eye, ChevronLeft, ChevronRight, Coins, CheckCircle2, Settings } from "lucide-react"
import { getAssetsPaginated, type Asset, type PaginatedResponse } from "@/lib/api"
import { toast } from "sonner"

export default function AdminManagementPage() {
    const router = useRouter()
    const [activeTab, setActiveTab] = useState("assets")
    const [assets, setAssets] = useState<Asset[]>([])
    const [currentPage, setCurrentPage] = useState(1)
    const [itemsPerPage, setItemsPerPage] = useState(10)
    const [totalPages, setTotalPages] = useState(0)
    const [total, setTotal] = useState(0)
    const [statusFilter, setStatusFilter] = useState<string>("")
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        fetchAssets()
    }, [currentPage, itemsPerPage, statusFilter])

    const fetchAssets = async () => {
        setLoading(true)
        try {
            const params: any = {
                page: currentPage,
                limit: itemsPerPage,
            }
            if (statusFilter) {
                params.status = statusFilter
            }
            const response = await getAssetsPaginated(params)
            setAssets(response.data)
            setTotal(response.pagination.total)
            setTotalPages(response.pagination.totalPages)
        } catch (error) {
            console.error("Failed to fetch assets:", error)
            toast.error("Failed to load assets")
        } finally {
            setLoading(false)
        }
    }

    const getStatusBadge = (status: string) => {
        const variants: Record<string, { variant: "default" | "secondary" | "destructive" | "outline", className: string }> = {
            pending_admin: { variant: "outline", className: "border-yellow-500 text-yellow-700" },
            pending_custodian: { variant: "outline", className: "border-blue-500 text-blue-700" },
            verified: { variant: "secondary", className: "bg-purple-500 hover:bg-purple-600 text-white" },
            deployed: { variant: "default", className: "bg-green-500 hover:bg-green-600" },
            rejected: { variant: "destructive", className: "" },
            // Legacy statuses for backward compatibility
            pending: { variant: "outline", className: "border-yellow-500 text-yellow-700" },
            approved: { variant: "default", className: "bg-green-500 hover:bg-green-600" },
            pending_changes: { variant: "secondary", className: "bg-orange-500 hover:bg-orange-600 text-white" },
        }
        const config = variants[status] || { variant: "outline" as const, className: "" }
        return (
            <Badge variant={config.variant} className={config.className}>
                {status.replace(/_/g, ' ').toUpperCase()}
            </Badge>
        )
    }

    const getSalesStatusBadge = (salesStatus?: string) => {
        if (!salesStatus) return null
        const variants: Record<string, { variant: "default" | "secondary" | "destructive" | "outline", className: string }> = {
            draft: { variant: "outline", className: "border-gray-400 text-gray-600" },
            scheduled: { variant: "secondary", className: "bg-blue-500 hover:bg-blue-600 text-white" },
            fundraising: { variant: "default", className: "bg-emerald-500 hover:bg-emerald-600" },
            closed: { variant: "secondary", className: "bg-gray-500 hover:bg-gray-600 text-white" },
        }
        const config = variants[salesStatus] || { variant: "outline" as const, className: "" }
        const displayLabel = salesStatus.toUpperCase()
        return (
            <Badge variant={config.variant} className={config.className}>
                {displayLabel}
            </Badge>
        )
    }

    const truncateAddress = (address: string) => {
        if (!address) return ""
        return `${address.slice(0, 6)}...${address.slice(-4)}`
    }

    const handleView = (assetId: number, status: string) => {
        if (status === 'deployed' || status === 'draft' || status === 'scheduled' || status === 'fundraising') {
            router.push(`/admin/management/${assetId}`)
        } else {
            router.push(`/admin/approvals?id=${assetId}`)
        }
    }

    const renderPagination = () => {
        const pages = []
        const maxVisiblePages = 5
        let startPage = Math.max(1, currentPage - 2)
        let endPage = Math.min(totalPages, startPage + maxVisiblePages - 1)

        if (endPage - startPage < maxVisiblePages - 1) {
            startPage = Math.max(1, endPage - maxVisiblePages + 1)
        }

        for (let i = startPage; i <= endPage; i++) {
            pages.push(
                <Button
                    key={i}
                    variant={currentPage === i ? "default" : "outline"}
                    size="sm"
                    onClick={() => setCurrentPage(i)}
                >
                    {i}
                </Button>
            )
        }

        return (
            <div className="flex items-center justify-between mt-4">
                <div className="text-sm text-muted-foreground">
                    Showing {((currentPage - 1) * itemsPerPage) + 1} to {Math.min(currentPage * itemsPerPage, total)} of {total} results
                </div>
                <div className="flex items-center gap-2">
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setCurrentPage(prev => Math.max(1, prev - 1))}
                        disabled={currentPage === 1}
                    >
                        <ChevronLeft className="h-4 w-4" />
                        Previous
                    </Button>
                    {pages}
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setCurrentPage(prev => Math.min(totalPages, prev + 1))}
                        disabled={currentPage === totalPages}
                    >
                        Next
                        <ChevronRight className="h-4 w-4" />
                    </Button>
                </div>
            </div>
        )
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Management</h2>
            </div>

            <Tabs value={activeTab} onValueChange={setActiveTab}>
                <TabsList>
                    <TabsTrigger value="assets">Assets</TabsTrigger>
                    <TabsTrigger value="kyc">KYC</TabsTrigger>
                </TabsList>

                {/* Assets Tab */}
                <TabsContent value="assets" className="space-y-4">
                    <Card>
                        <CardHeader>
                            <CardTitle>All Assets</CardTitle>
                            <CardDescription>Manage and review all asset submissions</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {/* Filters */}
                            <div className="flex items-center gap-4 mb-4">
                                <div className="flex items-center gap-2">
                                    <label className="text-sm font-medium">Status:</label>
                                    <Select value={statusFilter} onValueChange={(value) => {
                                        setStatusFilter(value === "all" ? "" : value)
                                        setCurrentPage(1)
                                    }}>
                                        <SelectTrigger className="w-[180px]">
                                            <SelectValue placeholder="All" />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="all">All</SelectItem>
                                            <SelectItem value="pending_admin">Pending Admin</SelectItem>
                                            <SelectItem value="pending_custodian">Pending Custodian</SelectItem>
                                            <SelectItem value="verified">Verified</SelectItem>
                                            <SelectItem value="deployed">Deployed</SelectItem>
                                            <SelectItem value="rejected">Rejected</SelectItem>
                                        </SelectContent>
                                    </Select>
                                </div>
                                <div className="flex items-center gap-2 ml-auto">
                                    <label className="text-sm font-medium">Per page:</label>
                                    <Select value={itemsPerPage.toString()} onValueChange={(value) => {
                                        setItemsPerPage(parseInt(value))
                                        setCurrentPage(1)
                                    }}>
                                        <SelectTrigger className="w-[100px]">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="10">10</SelectItem>
                                            <SelectItem value="25">25</SelectItem>
                                            <SelectItem value="50">50</SelectItem>
                                            <SelectItem value="100">100</SelectItem>
                                        </SelectContent>
                                    </Select>
                                </div>
                            </div>

                            {/* Table */}
                            {loading ? (
                                <div className="text-center py-8 text-muted-foreground">Loading...</div>
                            ) : assets.length === 0 ? (
                                <div className="text-center py-8 text-muted-foreground">No assets found</div>
                            ) : (
                                <>
                                    <Table>
                                        <TableHeader>
                                            <TableRow>
                                                <TableHead>ID</TableHead>
                                                <TableHead>Name</TableHead>
                                                <TableHead>Asset Type</TableHead>
                                                <TableHead>Owner</TableHead>
                                                <TableHead>Status</TableHead>
                                                <TableHead>Sales Status</TableHead>
                                                <TableHead>Created</TableHead>
                                                <TableHead className="text-right">Actions</TableHead>
                                            </TableRow>
                                        </TableHeader>
                                        <TableBody>
                                            {assets.map((asset) => (
                                                <TableRow key={asset.id}>
                                                    <TableCell className="font-medium">{asset.id}</TableCell>
                                                    <TableCell>{asset.name}</TableCell>
                                                    <TableCell className="capitalize">
                                                        {asset.asset_type?.replace(/_/g, ' ') || 'Real Estate'}
                                                    </TableCell>
                                                    <TableCell>
                                                        <code className="text-xs bg-muted px-2 py-1 rounded">
                                                            {truncateAddress(asset.owner_address)}
                                                        </code>
                                                    </TableCell>
                                                    <TableCell>{getStatusBadge(asset.status)}</TableCell>
                                                    <TableCell>{getSalesStatusBadge(asset.sales_status)}</TableCell>
                                                    <TableCell>
                                                        {new Date(asset.created_at).toLocaleDateString()}
                                                    </TableCell>
                                                    <TableCell className="text-right">
                                                        {(() => {
                                                            const config = (status: string) => {
                                                                switch (status) {
                                                                    case 'pending_admin':
                                                                    case 'pending':
                                                                        return { label: 'Review', icon: FileText, variant: 'default' as const }
                                                                    case 'verified':
                                                                        return { label: 'Approve', icon: CheckCircle2, variant: 'default' as const }
                                                                    case 'approved':
                                                                        return { label: 'Deploy', icon: Coins, variant: 'default' as const }
                                                                    case 'deployed':
                                                                        return { label: 'Manage', icon: Settings, variant: 'outline' as const }
                                                                    default:
                                                                        return { label: 'View', icon: Eye, variant: 'ghost' as const }
                                                                }
                                                            }
                                                            const action = config(asset.status)
                                                            const Icon = action.icon

                                                            return (
                                                                <Button
                                                                    variant={action.variant}
                                                                    size="sm"
                                                                    onClick={() => handleView(asset.id, asset.status)}
                                                                >
                                                                    <Icon className="h-4 w-4 mr-1" />
                                                                    {action.label}
                                                                </Button>
                                                            )
                                                        })()}
                                                    </TableCell>
                                                </TableRow>
                                            ))}
                                        </TableBody>
                                    </Table>

                                    {/* Pagination */}
                                    {renderPagination()}
                                </>
                            )}
                        </CardContent>
                    </Card>
                </TabsContent>

                {/* KYC Tab (Placeholder) */}
                <TabsContent value="kyc">
                    <Card>
                        <CardContent className="p-12 text-center">
                            <FileText className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
                            <h3 className="text-lg font-semibold mb-2">KYC Management Coming Soon</h3>
                            <p className="text-muted-foreground">
                                KYC review and management features will be available in a future update.
                            </p>
                        </CardContent>
                    </Card>
                </TabsContent>
            </Tabs>
        </div>
    )
}
