"use client"

import { useState, useMemo } from "react"
import { useRouter } from "next/navigation"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Button } from "@/components/ui/button"
import { CheckCircle2, Calculator, AlertTriangle, Clock, XCircle } from "lucide-react"
import { EnrichedAsset } from "@/lib/asset-helper"
import { InvestmentModal } from "@/components/investment-modal"

interface InvestmentActionCardProps {
    asset: EnrichedAsset
    userId: number
    kycStatus?: string
}

export function InvestmentActionCard({ asset, userId, kycStatus }: InvestmentActionCardProps) {
    const [amount, setAmount] = useState<string>("")
    const router = useRouter()

    // Simple calculator
    const investmentAmount = parseFloat(amount) || 0
    const annualReturn = (investmentAmount * asset.projected_apy) / 100
    const monthlyReturn = annualReturn / 12

    const isKYCVerified = kycStatus === 'verified'

    // Investment timing validation
    const now = new Date()
    const startDate = asset.start_date ? new Date(asset.start_date) : null
    const endDate = asset.end_date ? new Date(asset.end_date) : null

    const saleStatus = useMemo(() => {
        // Check sales_status first
        if (asset.sales_status === 'paused') {
            return { status: 'paused', message: 'Investment Paused', canInvest: false }
        }
        if (asset.sales_status === 'completed' || asset.sales_status === 'finalized') {
            return { status: 'completed', message: 'Investment Completed', canInvest: false }
        }

        // Check dates
        if (startDate && now < startDate) {
            return {
                status: 'scheduled',
                message: `Opens ${startDate.toLocaleDateString()} at ${startDate.toLocaleTimeString()}`,
                canInvest: false
            }
        }
        if (endDate && now > endDate) {
            return {
                status: 'ended',
                message: `Ended ${endDate.toLocaleDateString()} at ${endDate.toLocaleTimeString()}`,
                canInvest: false
            }
        }

        // Check if live (支持 'live' 和 'fundraising' 两种状态)
        if (asset.sales_status === 'live' || asset.sales_status === 'fundraising') {
            // Show countdown if ending soon (within 7 days)
            if (endDate) {
                const daysLeft = Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
                if (daysLeft <= 7 && daysLeft > 0) {
                    return {
                        status: 'live',
                        message: `Ends in ${daysLeft} day${daysLeft !== 1 ? 's' : ''}`,
                        canInvest: true,
                        urgent: true
                    }
                }
            }
            return { status: 'live', message: 'Open for Investment', canInvest: true }
        }

        // Scheduled status
        if (asset.sales_status === 'scheduled') {
            return { status: 'scheduled', message: 'Coming Soon', canInvest: false }
        }

        return { status: 'unknown', message: 'Status Unknown', canInvest: false }
    }, [asset.sales_status, startDate, endDate, now])


    // Status indicator component
    const StatusIndicator = () => {
        if (saleStatus.status === 'live') {
            return (
                <div className={`flex items-center gap-2 ${saleStatus.urgent ? 'text-orange-600' : 'text-green-600'} mb-2`}>
                    {saleStatus.urgent ? <Clock className="h-4 w-4" /> : <CheckCircle2 className="h-4 w-4" />}
                    <span className="text-sm font-medium">{saleStatus.message}</span>
                </div>
            )
        }
        if (saleStatus.status === 'scheduled') {
            return (
                <div className="flex items-center gap-2 text-blue-600 mb-2">
                    <Clock className="h-4 w-4" />
                    <span className="text-sm font-medium">{saleStatus.message}</span>
                </div>
            )
        }
        return (
            <div className="flex items-center gap-2 text-red-600 mb-2">
                <XCircle className="h-4 w-4" />
                <span className="text-sm font-medium">{saleStatus.message}</span>
            </div>
        )
    }

    return (
        <Card className="sticky top-6 shadow-lg border-primary/10">
            <CardHeader className="bg-muted/30 pb-4">
                <StatusIndicator />
                <CardTitle>Invest in this Asset</CardTitle>
            </CardHeader>
            <CardContent className="space-y-6 pt-6">
                {/* Sale Ended Message */}
                {!saleStatus.canInvest && (
                    <div className="bg-gray-50 dark:bg-gray-900/30 p-4 rounded-lg space-y-3 text-sm border border-gray-200 dark:border-gray-700">
                        <div className="flex items-center gap-2 font-medium text-gray-700 dark:text-gray-300">
                            <XCircle className="h-4 w-4" />
                            {saleStatus.status === 'ended' ? 'Investment Period Ended' :
                                saleStatus.status === 'scheduled' ? 'Coming Soon' :
                                    saleStatus.status === 'paused' ? 'Investment Paused' : 'Not Available'}
                        </div>
                        <p className="text-muted-foreground">
                            {saleStatus.status === 'ended'
                                ? 'This investment opportunity has closed. Check back for future offerings.'
                                : saleStatus.status === 'scheduled'
                                    ? 'Investment will open soon. Check back at the scheduled time.'
                                    : 'Investment is not currently available for this asset.'}
                        </p>
                        <Button
                            className="w-full"
                            variant="outline"
                            onClick={() => router.push('/investor')}
                        >
                            Browse Other Assets
                        </Button>
                    </div>
                )}

                {/* KYC Required (only show if sale is open) */}
                {saleStatus.canInvest && !isKYCVerified && (
                    <div className="bg-amber-50 dark:bg-amber-900/20 p-4 rounded-lg space-y-3 text-sm border border-amber-200 dark:border-amber-900/30">
                        <div className="flex items-center gap-2 font-medium text-amber-800 dark:text-amber-200">
                            <AlertTriangle className="h-4 w-4" />
                            KYC Required
                        </div>
                        <p className="text-muted-foreground">
                            You must complete Identity Verification (KYC) before you can invest in Real World Assets.
                        </p>
                        <Button
                            className="w-full"
                            variant="outline"
                            onClick={() => router.push('/investor/profile?triggerKYC=true')}
                        >
                            Complete KYC
                        </Button>
                    </div>
                )}

                {/* Investment Form (only show if sale is open and KYC verified) */}
                {saleStatus.canInvest && isKYCVerified && (
                    <>
                        {/* End date warning if ending soon */}
                        {endDate && saleStatus.urgent && (
                            <div className="bg-orange-50 dark:bg-orange-900/20 p-3 rounded-lg text-sm border border-orange-200 dark:border-orange-900/30">
                                <div className="flex items-center gap-2 font-medium text-orange-700 dark:text-orange-300">
                                    <Clock className="h-4 w-4" />
                                    Ending Soon - Invest before {endDate.toLocaleDateString()}
                                </div>
                            </div>
                        )}

                        <div className="space-y-2">
                            <Label>Amount to Invest ({asset.payment_token || 'USDC'})</Label>
                            <div className="relative">
                                <span className="absolute left-3 top-2.5 text-muted-foreground">$</span>
                                <Input
                                    type="number"
                                    placeholder="1000"
                                    className="pl-6"
                                    value={amount}
                                    onChange={(e) => setAmount(e.target.value)}
                                />
                            </div>
                            <p className="text-xs text-muted-foreground">Min: ${asset.min_investment || 50}</p>
                        </div>

                        {/* Calculator */}
                        {investmentAmount > 0 && (
                            <div className="bg-blue-50 dark:bg-blue-900/20 p-4 rounded-lg space-y-2 text-sm border border-blue-100 dark:border-blue-900/30">
                                <div className="flex items-center gap-2 font-medium text-blue-700 dark:text-blue-300 mb-2">
                                    <Calculator className="h-4 w-4" />
                                    Estimated Returns
                                </div>
                                <div className="flex justify-between">
                                    <span>Annual Return:</span>
                                    <span className="font-medium text-green-600">+${annualReturn.toFixed(2)}</span>
                                </div>
                                <div className="flex justify-between">
                                    <span>Monthly Payout:</span>
                                    <span className="font-medium text-green-600">+${monthlyReturn.toFixed(2)}</span>
                                </div>
                            </div>
                        )}

                        <div className="bg-muted p-4 rounded-lg space-y-2 text-sm">
                            <div className="flex justify-between">
                                <span>Token Symbol:</span>
                                <span className="font-medium">{asset.tokenomics?.token_symbol || asset.symbol}</span>
                            </div>
                            <div className="flex justify-between">
                                <span>Ownership Share:</span>
                                <span className="font-medium">
                                    {investmentAmount > 0 && asset.tokenomics?.total_supply
                                        ? ((investmentAmount / parseFloat(asset.tokenomics.total_supply)) * 100).toFixed(6)
                                        : "0.000000"}%
                                </span>
                            </div>
                        </div>

                        <InvestmentModal
                            asset={asset}
                            userId={userId}
                            trigger={<Button className="w-full text-lg py-6 shadow-md hover:shadow-lg transition-all" size="lg">Invest Now</Button>}
                        />
                    </>
                )}

                <p className="text-xs text-center text-muted-foreground">
                    By clicking Invest, you agree to the Terms of Service.
                </p>
            </CardContent>
        </Card>
    )
}
