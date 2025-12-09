"use client"

import { useEffect, useState } from "react"
import { useParams } from "next/navigation"
import { Loader2 } from "lucide-react"
import { getAssetById, getUserProfile, type Asset } from "@/lib/api"
import { toast } from "sonner"
import { enrichAssetData, EnrichedAsset } from "@/lib/asset-helper"
import { useAccount } from "wagmi"

// Components
import { PropertyHeader } from "@/components/property/property-header"
import { FinancialHighlights } from "@/components/property/financial-highlights"
import { PropertySpecs } from "@/components/property/property-specs"
import { LegalTrust } from "@/components/property/legal-trust"
import { FinancialsBreakdown } from "@/components/property/financials-breakdown"
import { ActivityFeed } from "@/components/property/activity-feed"
import { InvestmentActionCard } from "@/components/property/investment-action-card"
import { EscrowProgress } from "@/components/property/escrow-progress"
import { Separator } from "@/components/ui/separator"

export default function PropertyDetailPage() {
    const params = useParams()
    const [asset, setAsset] = useState<EnrichedAsset | null>(null)
    const [loading, setLoading] = useState(true)
    const { address } = useAccount()
    const [kycStatus, setKycStatus] = useState<string | undefined>(undefined)
    const [userId, setUserId] = useState<number>(1) // Default to 1, update if found

    useEffect(() => {
        if (params?.id) {
            loadAsset()
        }
    }, [params?.id])

    useEffect(() => {
        if (address) {
            getUserProfile(address).then(user => {
                setKycStatus(user.kyc_status)
                setUserId(user.id)
            }).catch(err => {
                console.error("Failed to fetch user profile:", err)
            })
        }
    }, [address])

    const loadAsset = async () => {
        if (!params?.id) return

        try {
            const id = Array.isArray(params.id) ? params.id[0] : params.id
            const data = await getAssetById(parseInt(id))

            // For Activity Feed, we still mock it as backend doesn't support it yet
            // But for other fields, we use the real data if available, or fallback to defaults
            const enriched: EnrichedAsset = {
                ...data,
                // Ensure defaults for optional fields if backend returns 0/null
                projected_apy: data.projected_apy || 0,
                distribution_freq: data.distribution_freq || "Monthly",
                sqft: data.sqft || 0,
                beds: data.beds || 0,
                baths: data.baths || 0,
                year_built: data.year_built || 0,
                lot_size: data.lot_size || 0,
                occupancy_rate: data.occupancy_rate || "N/A",
                tenant_profile: data.tenant_profile || "N/A",
                property_manager: data.property_manager || "N/A",
                purchase_price: data.purchase_price || 0,
                renovation_reserve: data.renovation_reserve || 0,
                operating_reserve: data.operating_reserve || 0,
                admin_fee: data.admin_fee || 0,
                annual_rent: data.annual_rent || 0,
                annual_expenses: data.annual_expenses || 0,
                noi: (data.annual_rent || 0) - (data.annual_expenses || 0),

                // Keep mocking activity for now
                holders_count: 42,
                recent_transactions: [
                    { user: "0x12...34", amount: 500, time: "2 mins ago", type: 'mint' },
                    { user: "0xab...cd", amount: 1000, time: "15 mins ago", type: 'mint' },
                ]
            }
            setAsset(enriched)
        } catch (error) {
            console.error("Failed to load asset:", error)
            toast.error("Failed to load asset details")
        } finally {
            setLoading(false)
        }
    }

    if (loading) {
        return (
            <div className="flex items-center justify-center h-full">
                <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
            </div>
        )
    }

    if (!asset) {
        return (
            <div className="flex items-center justify-center h-full">
                <p className="text-muted-foreground">Asset not found</p>
            </div>
        )
    }

    return (
        <div className="flex flex-col h-full overflow-y-auto bg-background">
            <div className="container max-w-7xl mx-auto p-6 space-y-8">

                {/* 1. Header & Visuals */}
                <PropertyHeader asset={asset} />

                {/* Escrow Fundraising Progress */}
                <EscrowProgress assetId={asset.id} />

                <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
                    {/* Left Column - Details */}
                    <div className="lg:col-span-2 space-y-10">

                        {/* 2. Financial Highlights */}
                        <section>
                            <FinancialHighlights asset={asset} />
                        </section>

                        <Separator />

                        {/* 3. Property Specs */}
                        <section>
                            <PropertySpecs asset={asset} />
                        </section>

                        <Separator />

                        {/* 4. Legal & Trust */}
                        <section>
                            <LegalTrust asset={asset} />
                        </section>

                        <Separator />

                        {/* 5. Financials Breakdown */}
                        <section>
                            <FinancialsBreakdown asset={asset} />
                        </section>

                        <Separator />

                        {/* 6. Activity Feed */}
                        <section>
                            <ActivityFeed asset={asset} />
                        </section>
                    </div>

                    {/* Right Column - Sticky Action Bar */}
                    <div className="lg:col-span-1">
                        <InvestmentActionCard asset={asset} userId={userId} kycStatus={kycStatus} />
                    </div>
                </div>
            </div>
        </div>
    )
}
