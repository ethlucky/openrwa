import { Asset } from "@/lib/api"

export interface EnrichedAsset extends Asset {
    // Financials
    projected_apy: number
    distribution_freq: string
    annual_rent: number
    annual_expenses: number
    noi: number

    // Specs
    sqft: number
    beds: number
    baths: number
    year_built: number
    lot_size: number
    occupancy_rate: string
    tenant_profile: string
    property_manager: string

    // Breakdown
    purchase_price: number
    renovation_reserve: number
    operating_reserve: number
    admin_fee: number

    // Activity
    holders_count: number
    recent_transactions: {
        user: string
        amount: number
        time: string
        type: 'mint'
    }[]
}

export function enrichAssetData(asset: Asset): EnrichedAsset {
    // Deterministic mock data based on asset ID
    const seed = asset.id

    return {
        ...asset,
        projected_apy: 12.5,
        distribution_freq: "Daily Accrual, Monthly Payout",
        annual_rent: 120000,
        annual_expenses: 35000,
        noi: 85000,

        sqft: 2500,
        beds: 4,
        baths: 3,
        year_built: 2018,
        lot_size: 5000,
        occupancy_rate: "100% Tenanted",
        tenant_profile: "Family of 4, Credit Score 750+, Lease ends Dec 2026",
        property_manager: "Elite Property Management LLC",

        purchase_price: 850000,
        renovation_reserve: 50000,
        operating_reserve: 25000,
        admin_fee: 75000, // Includes listing, legal, etc.

        holders_count: 42,
        recent_transactions: [
            { user: "0x12...34", amount: 500, time: "2 mins ago", type: 'mint' },
            { user: "0xab...cd", amount: 1000, time: "15 mins ago", type: 'mint' },
            { user: "0x56...78", amount: 250, time: "1 hour ago", type: 'mint' },
            { user: "0x90...ef", amount: 5000, time: "3 hours ago", type: 'mint' },
        ]
    }
}
