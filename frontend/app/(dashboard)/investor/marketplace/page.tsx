"use client"

import { useEffect, useState } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { Checkbox } from "@/components/ui/checkbox"
import { PropertyCard } from "@/components/property-card"
import { Search, SlidersHorizontal, Loader2 } from "lucide-react"
import { getAssets, Asset, API_BASE_URL } from "@/lib/api"

export default function MarketplacePage() {
    const [assets, setAssets] = useState<Asset[]>([])
    const [loading, setLoading] = useState(true)
    const [statusFilter, setStatusFilter] = useState<string[]>([])

    useEffect(() => {
        loadAssets()
    }, [])

    const loadAssets = async () => {
        try {
            const data = await getAssets()
            // Filter for fundraising, scheduled, paused, or closed assets
            const visibleAssets = data.filter(a =>
                a.sales_status === 'fundraising' ||
                a.sales_status === 'scheduled' ||
                a.sales_status === 'closed' ||
                a.sales_status === 'paused'
            )
            setAssets(visibleAssets)
        } catch (error) {
            console.error("Failed to load assets", error)
        } finally {
            setLoading(false)
        }
    }

    // Filter assets based on selected status
    const filteredAssets = statusFilter.length === 0
        ? assets
        : assets.filter(a => {
            if (statusFilter.includes('fundraising') && a.sales_status === 'fundraising') return true
            if (statusFilter.includes('paused') && a.sales_status === 'paused') return true
            return false
        })

    const handleStatusFilterChange = (status: string, checked: boolean) => {
        if (checked) {
            setStatusFilter(prev => [...prev, status])
        } else {
            setStatusFilter(prev => prev.filter(s => s !== status))
        }
    }

    return (
        <div className="flex h-full flex-col">
            <div className="flex items-center justify-between border-b px-6 py-4">
                <h2 className="text-2xl font-bold tracking-tight">Marketplace</h2>
                <div className="flex items-center gap-2">
                    <div className="relative w-64">
                        <Search className="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
                        <Input placeholder="Search properties..." className="pl-8" />
                    </div>
                    <Button variant="outline" size="icon">
                        <SlidersHorizontal className="h-4 w-4" />
                    </Button>
                </div>
            </div>
            <div className="flex flex-1 overflow-hidden">
                {/* Sidebar Filters */}
                <aside className="w-64 border-r bg-background/50 p-6 hidden md:block overflow-y-auto">
                    <div className="space-y-6">
                        <div>
                            <h3 className="mb-4 text-sm font-medium">Asset Type</h3>
                            <div className="space-y-3">
                                {Array.from(new Set(assets.map(a => a.asset_type || 'Other'))).map(type => (
                                    <div key={type} className="flex items-center space-x-2">
                                        <Checkbox id={`type-${type}`} />
                                        <Label htmlFor={`type-${type}`}>{type}</Label>
                                    </div>
                                ))}
                                {assets.length === 0 && <p className="text-xs text-muted-foreground">No types available</p>}
                            </div>
                        </div>
                        <Separator />
                        <div>
                            <h3 className="mb-4 text-sm font-medium">Location</h3>
                            <div className="space-y-3">
                                {Array.from(new Set(assets.map(a => a.location || 'Unknown'))).map(loc => (
                                    <div key={loc} className="flex items-center space-x-2">
                                        <Checkbox id={`loc-${loc}`} />
                                        <Label htmlFor={`loc-${loc}`}>{loc}</Label>
                                    </div>
                                ))}
                                {assets.length === 0 && <p className="text-xs text-muted-foreground">No locations available</p>}
                            </div>
                        </div>
                        <Separator />
                        <div>
                            <h3 className="mb-4 text-sm font-medium">Status</h3>
                            <div className="space-y-3">
                                <div className="flex items-center space-x-2">
                                    <Checkbox
                                        id="status-fundraising"
                                        checked={statusFilter.includes('fundraising')}
                                        onCheckedChange={(checked) => handleStatusFilterChange('fundraising', checked as boolean)}
                                    />
                                    <Label htmlFor="status-fundraising">Fundraising</Label>
                                </div>
                                <div className="flex items-center space-x-2">
                                    <Checkbox
                                        id="status-paused"
                                        checked={statusFilter.includes('paused')}
                                        onCheckedChange={(checked) => handleStatusFilterChange('paused', checked as boolean)}
                                    />
                                    <Label htmlFor="status-paused">Paused</Label>
                                </div>
                            </div>
                        </div>
                    </div>
                </aside>

                {/* Main Grid */}
                <main className="flex-1 overflow-y-auto p-6">
                    {loading ? (
                        <div className="flex items-center justify-center h-full">
                            <Loader2 className="h-8 w-8 animate-spin" />
                        </div>
                    ) : filteredAssets.length === 0 ? (
                        <div className="flex flex-col items-center justify-center h-full text-muted-foreground">
                            <p>No active assets found.</p>
                        </div>
                    ) : (
                        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                            {filteredAssets.map((asset) => {
                                // Map Asset to PropertyCardProps
                                const imageUrl = asset.images && asset.images.length > 0
                                    ? (asset.images[0].startsWith('http') ? asset.images[0] : `${API_BASE_URL}${asset.images[0].startsWith('/') ? '' : '/'}${asset.images[0]}`)
                                    : "https://images.unsplash.com/photo-1560518883-ce09059eeffa?w=800&auto=format&fit=crop&q=60" // Fallback

                                const statusMap: Record<string, "fundraising" | "active" | "sold_out" | "scheduled" | "paused"> = {
                                    fundraising: "fundraising",
                                    scheduled: "scheduled",
                                    closed: "sold_out",
                                    paused: "paused"
                                }

                                return (
                                    <PropertyCard
                                        key={asset.id}
                                        property={{
                                            id: asset.id.toString(),
                                            title: asset.name,
                                            location: asset.location || "Unknown Location",
                                            type: asset.asset_type || "Real Estate",
                                            apy: asset.projected_apy || 0,
                                            minInvestment: parseFloat(asset.min_investment || "0"),
                                            totalRaised: 0, // TODO: Fetch from backend when available
                                            hardCap: parseFloat(asset.tokenomics?.hard_cap || "0"),
                                            image: imageUrl,
                                            status: statusMap[asset.sales_status || "fundraising"] || "fundraising"
                                        }}
                                    />
                                )
                            })}
                        </div>
                    )}
                </main>
            </div>
        </div>
    )
}

