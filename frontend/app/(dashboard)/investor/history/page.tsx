"use client"

import { useEffect, useState } from "react"
import { useAccount } from "wagmi"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { format } from "date-fns"
import { ExternalLink, ScrollText } from "lucide-react"
import Link from "next/link"
import { DividendClaim, getDividendHistory, User } from "@/lib/api"
import api from "@/lib/api"
import { toast } from "sonner"

export default function DividendHistoryPage() {
    const { address } = useAccount()
    const [history, setHistory] = useState<DividendClaim[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        const fetchData = async () => {
            if (!address) return

            try {
                // 1. Get User Profile to get ID
                // Note: api.ts doesn't export getUserProfile, we call axis directly or need to add it.
                // Looking at routes: GET /users/:address
                const userRes = await api.get<User>(`/users/${address}`)
                const user = userRes.data

                if (user && user.id) {
                    // 2. Get History
                    const claims = await getDividendHistory(user.id)
                    setHistory(claims)
                }
            } catch (error) {
                console.error("Failed to fetch dividend history:", error)
                toast.error("Failed to load history")
            } finally {
                setLoading(false)
            }
        }

        if (address) {
            fetchData()
        } else {
            setLoading(false)
        }
    }, [address])

    if (!address) {
        return (
            <div className="flex-1 space-y-4 p-8 pt-6">
                <div className="flex items-center justify-between space-y-2">
                    <h2 className="text-3xl font-bold tracking-tight">Dividend History</h2>
                </div>
                <Card>
                    <CardContent className="py-8 text-center text-muted-foreground">
                        Please connect your wallet to view history.
                    </CardContent>
                </Card>
            </div>
        )
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Dividend History</h2>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        <ScrollText className="h-5 w-5" />
                        Claim Records
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    {loading ? (
                        <div className="py-8 text-center">Loading history...</div>
                    ) : history.length === 0 ? (
                        <div className="py-8 text-center text-muted-foreground">
                            No dividend claims found.
                        </div>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Date</TableHead>
                                    <TableHead>Asset</TableHead>
                                    <TableHead>Distribution Amount</TableHead>
                                    <TableHead>Claim Amount</TableHead>
                                    <TableHead>Transaction</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {history.map((claim) => (
                                    <TableRow key={claim.id}>
                                        <TableCell>
                                            {format(new Date(claim.claimed_at), "PPpp")}
                                        </TableCell>
                                        <TableCell>
                                            {claim.asset?.name || `Asset #${claim.asset_id}`}
                                        </TableCell>
                                        <TableCell>
                                            TODO: Dist Info
                                        </TableCell>
                                        <TableCell className="font-medium text-green-600">
                                            +${Number(claim.amount).toFixed(2)}
                                        </TableCell>
                                        <TableCell>
                                            <Link
                                                href={`https://sepolia.etherscan.io/tx/${claim.tx_hash}`}
                                                target="_blank"
                                                className="flex items-center gap-1 text-primary hover:underline"
                                            >
                                                View <ExternalLink className="h-3 w-3" />
                                            </Link>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </div>
    )
}
