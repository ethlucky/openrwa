"use client"

import React, { useState, useEffect } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { DollarSign } from "lucide-react"
import { useAccount } from "wagmi"
import { getMyAssets, Asset, getAssetsPaginated } from "@/lib/api"
import { toast } from "sonner"

export default function ExpensesListPage() {
    const router = useRouter()
    const { address } = useAccount()
    const [assets, setAssets] = useState<Asset[]>([])
    const [loading, setLoading] = useState(true)

    // Pagination & Filtering State
    const [page, setPage] = useState(1)
    const [totalPages, setTotalPages] = useState(1)
    const [search, setSearch] = useState("")
    const [statusFilter, setStatusFilter] = useState("all")
    const limit = 50

    useEffect(() => {
        const fetchAssets = async () => {
            if (!address) {
                setLoading(false)
                return
            }

            try {
                setLoading(true)
                const data = await getAssetsPaginated({
                    page,
                    limit,
                    owner: address,
                    status: statusFilter === "all" ? undefined : statusFilter,
                    search: search || undefined
                })
                setAssets(data.data)
                setTotalPages(data.pagination.totalPages)
            } catch (error) {
                console.error("Failed to fetch assets:", error)
                toast.error("Failed to load assets")
            } finally {
                setLoading(false)
            }
        }

        // Debounce search
        const timeoutId = setTimeout(() => {
            fetchAssets()
        }, 300)

        return () => clearTimeout(timeoutId)
    }, [address, page, statusFilter, search])

    const getStatusBadge = (status: string) => {
        const variants: Record<string, { variant: "default" | "secondary" | "destructive" | "outline", label: string }> = {
            active: { variant: "default", label: "Active" },
            pending: { variant: "secondary", label: "Pending Review" },
            pending_admin: { variant: "secondary", label: "Pending Admin" },
            pending_custodian: { variant: "secondary", label: "Pending Custodian" },
            verified: { variant: "default", label: "Verified" },
            approved: { variant: "default", label: "Approved" },
            deployed: { variant: "default", label: "Deployed" },
            rejected: { variant: "destructive", label: "Rejected" },
            pending_changes: { variant: "outline", label: "Changes Requested" }
        }

        const config = variants[status] || { variant: "outline", label: status }
        return <Badge variant={config.variant}>{config.label}</Badge>
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Expenses Management</h2>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Select an Asset to Manage Expenses</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="flex items-center gap-4 mb-6">
                        <div className="flex-1">
                            <Label htmlFor="search" className="sr-only">Search</Label>
                            <Input
                                id="search"
                                placeholder="Search by asset name..."
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                                className="max-w-sm"
                            />
                        </div>
                        <div className="w-[200px]">
                            <Label htmlFor="status" className="sr-only">Status</Label>
                            <select
                                id="status"
                                className="flex h-10 w-full items-center justify-between rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                                value={statusFilter}
                                onChange={(e) => setStatusFilter(e.target.value)}
                            >
                                <option value="all">All Statuses</option>
                                <option value="pending_admin">Pending Admin</option>
                                <option value="pending_custodian">Pending Custodian</option>
                                <option value="verified">Verified</option>
                                <option value="approved">Approved</option>
                                <option value="deployed">Deployed</option>
                                <option value="rejected">Rejected</option>
                            </select>
                        </div>
                    </div>

                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Asset Name</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Location</TableHead>
                                <TableHead className="text-right">Actions</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {loading ? (
                                <TableRow>
                                    <TableCell colSpan={4} className="text-center py-4">Loading assets...</TableCell>
                                </TableRow>
                            ) : assets.length === 0 ? (
                                <TableRow>
                                    <TableCell colSpan={4} className="text-center py-4">
                                        {!address ? "Please connect your wallet to view assets" : "No assets found"}
                                    </TableCell>
                                </TableRow>
                            ) : (
                                assets.map((asset) => (
                                    <TableRow key={asset.id}>
                                        <TableCell className="font-medium">{asset.name}</TableCell>
                                        <TableCell>
                                            {getStatusBadge(asset.status)}
                                        </TableCell>
                                        <TableCell>{asset.location || "N/A"}</TableCell>
                                        <TableCell className="text-right">
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                onClick={() => router.push(`/issuer/expenses/${asset.id}`)}
                                            >
                                                <DollarSign className="h-4 w-4 mr-2" />
                                                Manage Expenses
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))
                            )}
                        </TableBody>
                    </Table>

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
                </CardContent>
            </Card>
        </div>
    )
}
