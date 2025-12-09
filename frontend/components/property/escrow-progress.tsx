"use client"

import { useEffect, useState } from "react"
import { Progress } from "@/components/ui/progress"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { getEscrowStatus, EscrowStatus } from "@/lib/api"
import { Clock, Users, Target, TrendingUp } from "lucide-react"

interface EscrowProgressProps {
    assetId: number
}

export function EscrowProgress({ assetId }: EscrowProgressProps) {
    const [escrow, setEscrow] = useState<EscrowStatus | null>(null)
    const [loading, setLoading] = useState(true)
    const [timeLeft, setTimeLeft] = useState("")

    useEffect(() => {
        loadEscrowStatus()
    }, [assetId])

    useEffect(() => {
        if (!escrow?.end_time) return

        const updateTimeLeft = () => {
            const end = new Date(escrow.end_time).getTime()
            const now = Date.now()
            const diff = end - now

            if (diff <= 0) {
                setTimeLeft("Ended")
                return
            }

            const days = Math.floor(diff / (1000 * 60 * 60 * 24))
            const hours = Math.floor((diff % (1000 * 60 * 60 * 24)) / (1000 * 60 * 60))
            const mins = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60))

            if (days > 0) {
                setTimeLeft(`${days}d ${hours}h left`)
            } else if (hours > 0) {
                setTimeLeft(`${hours}h ${mins}m left`)
            } else {
                setTimeLeft(`${mins}m left`)
            }
        }

        updateTimeLeft()
        const interval = setInterval(updateTimeLeft, 60000) // Update every minute
        return () => clearInterval(interval)
    }, [escrow?.end_time])

    const loadEscrowStatus = async () => {
        try {
            const data = await getEscrowStatus(assetId)
            setEscrow(data)
        } catch (error) {
            console.error("Failed to load escrow status:", error)
        } finally {
            setLoading(false)
        }
    }

    if (loading) {
        return (
            <Card className="animate-pulse">
                <CardContent className="p-6">
                    <div className="h-4 bg-muted rounded w-1/3 mb-4" />
                    <div className="h-2 bg-muted rounded w-full mb-2" />
                    <div className="h-4 bg-muted rounded w-1/4" />
                </CardContent>
            </Card>
        )
    }

    if (!escrow || escrow.status === 'not_started') {
        return null // Don't show progress if sale hasn't started
    }

    const formatAmount = (val: string) => {
        const num = parseFloat(val)
        if (num >= 1000000) return `$${(num / 1000000).toFixed(2)}M`
        if (num >= 1000) return `$${(num / 1000).toFixed(0)}K`
        return `$${num.toFixed(2)}`
    }

    const getStatusColor = () => {
        switch (escrow.status) {
            case 'soft_cap_reached': return 'text-green-500'
            case 'finalized': return 'text-blue-500'
            case 'cancelled': return 'text-red-500'
            default: return 'text-primary'
        }
    }

    const getStatusLabel = () => {
        switch (escrow.status) {
            case 'active': return 'Fundraising'
            case 'soft_cap_reached': return '✓ Soft Cap Reached'
            case 'finalized': return '✓ Completed'
            case 'cancelled': return '✗ Cancelled'
            default: return escrow.status
        }
    }

    return (
        <Card className="border-2 border-primary/20">
            <CardHeader className="pb-2">
                <div className="flex items-center justify-between">
                    <CardTitle className="text-lg flex items-center gap-2">
                        <TrendingUp className="h-5 w-5" />
                        Fundraising Progress
                    </CardTitle>
                    <span className={`text-sm font-semibold ${getStatusColor()}`}>
                        {getStatusLabel()}
                    </span>
                </div>
            </CardHeader>
            <CardContent className="space-y-4">
                {/* Progress Bar */}
                <div className="space-y-2">
                    <div className="flex justify-between text-sm">
                        <span className="font-medium">{formatAmount(escrow.total_raised)} raised</span>
                        <span className="text-muted-foreground">of {formatAmount(escrow.hard_cap)}</span>
                    </div>
                    <Progress
                        value={escrow.progress}
                        className="h-3"
                    />
                    <div className="flex justify-between text-xs text-muted-foreground">
                        <span>Soft Cap: {formatAmount(escrow.soft_cap)} ({Math.round((parseFloat(escrow.soft_cap) / parseFloat(escrow.hard_cap)) * 100)}%)</span>
                        <span>{escrow.progress.toFixed(1)}%</span>
                    </div>
                </div>

                {/* Stats Row */}
                <div className="grid grid-cols-3 gap-4 pt-2 border-t">
                    <div className="text-center">
                        <div className="flex items-center justify-center gap-1 text-muted-foreground text-sm">
                            <Users className="h-4 w-4" />
                            <span>Investors</span>
                        </div>
                        <p className="font-bold text-lg">{escrow.investor_count}</p>
                    </div>
                    <div className="text-center">
                        <div className="flex items-center justify-center gap-1 text-muted-foreground text-sm">
                            <Target className="h-4 w-4" />
                            <span>Progress</span>
                        </div>
                        <p className="font-bold text-lg">{escrow.progress.toFixed(0)}%</p>
                    </div>
                    <div className="text-center">
                        <div className="flex items-center justify-center gap-1 text-muted-foreground text-sm">
                            <Clock className="h-4 w-4" />
                            <span>Time</span>
                        </div>
                        <p className="font-bold text-lg">{timeLeft || "—"}</p>
                    </div>
                </div>

                {/* Soft Cap Indicator */}
                {escrow.soft_cap_reached && (
                    <div className="bg-green-500/10 border border-green-500/20 rounded-lg p-3 text-center">
                        <p className="text-green-600 font-medium text-sm">
                            🎉 Soft cap reached! Investment secured.
                        </p>
                    </div>
                )}

                {/* Refund Available */}
                {escrow.can_refund && (
                    <div className="bg-yellow-500/10 border border-yellow-500/20 rounded-lg p-3 text-center">
                        <p className="text-yellow-600 font-medium text-sm">
                            ⚠️ Soft cap not reached. Refunds available.
                        </p>
                    </div>
                )}
            </CardContent>
        </Card>
    )
}
