"use client"

import { EnrichedAsset } from "@/lib/asset-helper"
import { Home, Bath, BedDouble, Ruler, Users, Building2, CalendarRange } from "lucide-react"

interface PropertySpecsProps {
    asset: EnrichedAsset
}

export function PropertySpecs({ asset }: PropertySpecsProps) {
    return (
        <div className="space-y-6">
            <h3 className="text-xl font-semibold">Property Specifications</h3>

            {/* Physical Specs */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                <div className="p-4 bg-muted/30 rounded-lg border flex flex-col gap-2">
                    <Ruler className="h-5 w-5 text-muted-foreground" />
                    <div>
                        <p className="text-sm text-muted-foreground">Area</p>
                        <p className="font-semibold">{asset.sqft.toLocaleString()} sqft</p>
                    </div>
                </div>
                <div className="p-4 bg-muted/30 rounded-lg border flex flex-col gap-2">
                    <BedDouble className="h-5 w-5 text-muted-foreground" />
                    <div>
                        <p className="text-sm text-muted-foreground">Bedrooms</p>
                        <p className="font-semibold">{asset.beds}</p>
                    </div>
                </div>
                <div className="p-4 bg-muted/30 rounded-lg border flex flex-col gap-2">
                    <Bath className="h-5 w-5 text-muted-foreground" />
                    <div>
                        <p className="text-sm text-muted-foreground">Bathrooms</p>
                        <p className="font-semibold">{asset.baths}</p>
                    </div>
                </div>
                <div className="p-4 bg-muted/30 rounded-lg border flex flex-col gap-2">
                    <CalendarRange className="h-5 w-5 text-muted-foreground" />
                    <div>
                        <p className="text-sm text-muted-foreground">Year Built</p>
                        <p className="font-semibold">{asset.year_built}</p>
                    </div>
                </div>
            </div>

            {/* Operational Specs */}
            <div className="bg-muted/30 rounded-xl p-6 border space-y-4">
                <h4 className="font-medium flex items-center gap-2">
                    <Building2 className="h-4 w-4" />
                    Operational Status
                </h4>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <div className="space-y-1">
                        <p className="text-sm text-muted-foreground">Occupancy Rate</p>
                        <p className="font-medium text-green-600 flex items-center gap-2">
                            <Users className="h-4 w-4" />
                            {asset.occupancy_rate}
                        </p>
                    </div>
                    <div className="space-y-1">
                        <p className="text-sm text-muted-foreground">Property Manager</p>
                        <p className="font-medium">{asset.property_manager}</p>
                    </div>
                    <div className="space-y-1 md:col-span-2">
                        <p className="text-sm text-muted-foreground">Tenant Profile</p>
                        <p className="font-medium">{asset.tenant_profile}</p>
                    </div>
                </div>
            </div>
        </div>
    )
}
