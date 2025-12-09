"use client"

import { useState, useEffect } from "react"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Loader2, ChevronLeft, ChevronRight } from "lucide-react"
import { toast } from "sonner"
import api, { Asset, PaginatedResponse } from "@/lib/api"
import { useRouter } from "next/navigation"

export default function CustodyAssetsPage() {
    const router = useRouter()
    const [loading, setLoading] = useState(true)
    const [assets, setAssets] = useState<Asset[]>([])
    const [pagination, setPagination] = useState({
        page: 1,
        limit: 10,
        total: 0,
        totalPages: 0
    })

    useEffect(() => {
        loadAssets(1)
    }, [])

    const loadAssets = async (page: number) => {
        setLoading(true)
        try {
            const response = await api.get<PaginatedResponse<Asset>>(`/custodian/assets/history?page=${page}&limit=${pagination.limit}`)
            setAssets(response.data.data)
            setPagination(response.data.pagination)
        } catch (error) {
            console.error("Failed to load assets", error)
            toast.error("Failed to load custody assets")
        } finally {
            setLoading(false)
        }
    }

    const handlePageChange = (newPage: number) => {
        if (newPage >= 1 && newPage <= pagination.totalPages) {
            loadAssets(newPage)
        }
    }

    const getStatusBadge = (status: string) => {
        switch (status) {
            case 'verified':
                return <Badge variant="default" className="bg-blue-500">Verified</Badge>
            case 'approved':
                return <Badge variant="default" className="bg-green-500">Approved</Badge>
            case 'deployed':
                return <Badge variant="default" className="bg-purple-500">Deployed</Badge>
            default:
                return <Badge variant="secondary">{status}</Badge>
        }
    }

    const getSalesStatusBadge = (salesStatus: string) => {
        if (!salesStatus) return <Badge variant="outline">-</Badge>

        const displayLabel = salesStatus.toUpperCase()

        switch (salesStatus) {
            case 'fundraising':
                return <Badge variant="default" className="bg-green-600">FUNDRAISING</Badge>
            case 'scheduled':
                return <Badge variant="default" className="bg-blue-600">SCHEDULED</Badge>
            case 'paused':
                return <Badge variant="secondary" className="bg-yellow-600">PAUSED</Badge>
            case 'ended':
            case 'closed':
                return <Badge variant="secondary" className="bg-gray-600">CLOSED</Badge>
            case 'draft':
                return <Badge variant="outline">DRAFT</Badge>
            default:
                return <Badge variant="outline">{displayLabel}</Badge>
        }
    }

    if (loading && assets.length === 0) {
        return (
            <div className="flex items-center justify-center h-full p-8">
                <Loader2 className="h-8 w-8 animate-spin" />
            </div>
        )
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Custody Assets</h2>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Assets Under Custody</CardTitle>
                    <CardDescription>
                        List of all assets that have been verified and are under custody.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Asset Name</TableHead>
                                <TableHead>Purchase Price</TableHead>
                                <TableHead>SPV Name</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Sales Status</TableHead>
                                <TableHead>Verified At</TableHead>
                                <TableHead>Actions</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {assets.length === 0 ? (
                                <TableRow>
                                    <TableCell colSpan={7} className="text-center text-muted-foreground py-8">
                                        No assets found
                                    </TableCell>
                                </TableRow>
                            ) : (
                                assets.map((asset) => (
                                    <TableRow key={asset.id}>
                                        <TableCell className="font-medium">{asset.name}</TableCell>
                                        <TableCell>${asset.purchase_price || '-'}</TableCell>
                                        <TableCell>{asset.spv_name}</TableCell>
                                        <TableCell>{getStatusBadge(asset.status)}</TableCell>
                                        <TableCell>{getSalesStatusBadge(asset.sales_status)}</TableCell>
                                        <TableCell>
                                            {asset.verified_at ? new Date(asset.verified_at).toLocaleDateString() : '-'}
                                        </TableCell>
                                        <TableCell>
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                onClick={() => router.push(`/custodian/assets/${asset.id}`)}
                                            >
                                                View Details
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))
                            )}
                        </TableBody>
                    </Table>

                    {/* Pagination Controls */}
                    {pagination.totalPages > 1 && (
                        <div className="flex items-center justify-end space-x-2 py-4">
                            <Button
                                variant="outline"
                                size="sm"
                                onClick={() => handlePageChange(pagination.page - 1)}
                                disabled={pagination.page <= 1}
                            >
                                <ChevronLeft className="h-4 w-4" />
                                Previous
                            </Button>
                            <div className="text-sm text-muted-foreground">
                                Page {pagination.page} of {pagination.totalPages}
                            </div>
                            <Button
                                variant="outline"
                                size="sm"
                                onClick={() => handlePageChange(pagination.page + 1)}
                                disabled={pagination.page >= pagination.totalPages}
                            >
                                Next
                                <ChevronRight className="h-4 w-4" />
                            </Button>
                        </div>
                    )}
                </CardContent>
            </Card>
        </div>
    )
}
