"use client"

import { Card, CardContent } from "@/components/ui/card"
import { EnrichedAsset } from "@/lib/asset-helper"
import { TrendingUp, DollarSign, PieChart, BarChart3 } from "lucide-react"

interface FinancialHighlightsProps {
    asset: EnrichedAsset
}

export function FinancialHighlights({ asset }: FinancialHighlightsProps) {
    const metrics = [
        {
            label: "Projected APY",
            value: `${asset.projected_apy}%`,
            subtext: "Rent + Appreciation",
            icon: TrendingUp,
            color: "text-green-600",
            bg: "bg-green-100 dark:bg-green-900/20"
        },
        {
            label: "Min Investment",
            value: `$${asset.min_investment || 50}`,
            subtext: "Low barrier entry",
            icon: DollarSign,
            color: "text-blue-600",
            bg: "bg-blue-100 dark:bg-blue-900/20"
        },
        {
            label: "Token Price",
            value: `$${asset.tokenomics?.token_price || 0}`,
            subtext: "Pegged to NAV",
            icon: PieChart,
            color: "text-purple-600",
            bg: "bg-purple-100 dark:bg-purple-900/20"
        },
        {
            label: "Distribution",
            value: "Monthly",
            subtext: "Daily Accrual",
            icon: BarChart3,
            color: "text-orange-600",
            bg: "bg-orange-100 dark:bg-orange-900/20"
        }
    ]

    return (
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            {metrics.map((metric, i) => (
                <Card key={i} className="border-none shadow-sm bg-muted/30 hover:bg-muted/50 transition-colors">
                    <CardContent className="p-4 flex flex-col gap-3">
                        <div className={`w-10 h-10 rounded-full flex items-center justify-center ${metric.bg} ${metric.color}`}>
                            <metric.icon className="h-5 w-5" />
                        </div>
                        <div>
                            <p className="text-sm text-muted-foreground">{metric.label}</p>
                            <p className={`text-2xl font-bold ${metric.color}`}>{metric.value}</p>
                            <p className="text-xs text-muted-foreground mt-1">{metric.subtext}</p>
                        </div>
                    </CardContent>
                </Card>
            ))}
        </div>
    )
}
