"use client"

import { Badge } from "@/components/ui/badge"
import { Progress } from "@/components/ui/progress"
import { MapPin, Clock } from "lucide-react"
import { EnrichedAsset } from "@/lib/asset-helper"

interface PropertyHeaderProps {
    asset: EnrichedAsset
}

export function PropertyHeader({ asset }: PropertyHeaderProps) {
    // Calculate fundraising metrics from real data
    const hardCap = asset.tokenomics?.hard_cap ? parseFloat(asset.tokenomics.hard_cap) : 0

    // TODO: Get actual raised amount from blockchain or backend investment records
    // For now, showing 0 as we don't have investment tracking yet
    const raised = 0
    const progress = hardCap > 0 ? Math.min((raised / hardCap) * 100, 100) : 0

    // Calculate days remaining
    const getDaysRemaining = () => {
        if (!asset.end_date) return null
        const endDate = new Date(asset.end_date)
        const now = new Date()
        const diffTime = endDate.getTime() - now.getTime()
        const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))

        if (diffDays < 0) return "Ended"
        if (diffDays === 0) return "Ends today"
        if (diffDays === 1) return "Ends in 1 day"
        return `Ends in ${diffDays} days`
    }

    const daysRemaining = getDaysRemaining()

    return (
        <div className="space-y-6">
            {/* Visuals - Simple Grid for MVP */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 h-[400px]">
                <div className="md:col-span-2 h-full relative rounded-xl overflow-hidden group">
                    <img
                        src={asset.images[0] || "https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?w=1200&auto=format&fit=crop&q=80"}
                        alt="Main"
                        className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                    />
                    <Badge className="absolute top-4 left-4 text-lg py-1 px-3 bg-black/50 backdrop-blur-md border-none text-white">
                        Commercial
                    </Badge>
                </div>
                <div className="grid grid-rows-2 gap-4 h-full">
                    <div className="rounded-xl overflow-hidden relative group">
                        <img
                            src={asset.images[1] || asset.images[0] || "https://images.unsplash.com/photo-1512917774080-9991f1c4c750?w=800&auto=format&fit=crop&q=60"}
                            alt="Sub 1"
                            className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                        />
                    </div>
                    <div className="rounded-xl overflow-hidden relative group">
                        <img
                            src={asset.images[2] || asset.images[0] || "https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?w=800&auto=format&fit=crop&q=60"}
                            alt="Sub 2"
                            className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                        />
                        <div className="absolute inset-0 bg-black/20 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
                            <span className="text-white font-medium">View Gallery</span>
                        </div>
                    </div>
                </div>
            </div>

            {/* Info & Status */}
            <div className="space-y-4">
                <div className="flex justify-between items-start">
                    <div>
                        <h1 className="text-3xl font-bold tracking-tight">{asset.name}</h1>
                        <div className="flex items-center text-muted-foreground mt-2">
                            <MapPin className="h-4 w-4 mr-1" />
                            {asset.spv_name ? `SPV: ${asset.spv_name}` : "Location info not available"}
                        </div>
                    </div>
                    <Badge variant={asset.sales_status === 'fundraising' ? 'default' : 'secondary'} className="text-base px-4 py-1">
                        {asset.sales_status === 'fundraising' ? 'Fundraising' : asset.sales_status?.toUpperCase()}
                    </Badge>
                </div>
            </div>
        </div>
    )
}
