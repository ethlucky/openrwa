"use client"

import { useEffect, useState } from "react"
import { useParams, useRouter } from "next/navigation"
import { AssetVendor, getVendors } from "@/lib/api"
import { VendorList } from "@/components/expenses/VendorList"
import { Button } from "@/components/ui/button"
import { ArrowLeft } from "lucide-react"
import Link from "next/link"

export default function VendorManagementPage() {
    const params = useParams()
    const router = useRouter()
    const assetId = parseInt(params.id as string)
    const [vendors, setVendors] = useState<AssetVendor[]>([])
    const [loading, setLoading] = useState(true)

    const fetchVendors = async () => {
        try {
            const data = await getVendors(assetId)
            setVendors(data)
        } catch (error) {
            console.error("Failed to fetch vendors", error)
        } finally {
            setLoading(false)
        }
    }

    useEffect(() => {
        if (assetId) {
            fetchVendors()
        }
    }, [assetId])

    if (loading) {
        return <div className="p-8">Loading...</div>
    }

    return (
        <div className="space-y-6 p-8">
            <div className="flex items-center gap-4">
                <Button variant="ghost" size="sm" asChild>
                    <Link href={`/issuer/expenses/${assetId}`}>
                        <ArrowLeft className="mr-2 h-4 w-4" /> Back to Expenses
                    </Link>
                </Button>
                <h1 className="text-2xl font-bold tracking-tight">Vendor Management</h1>
            </div>

            <VendorList assetId={assetId} vendors={vendors} onRefresh={fetchVendors} />
        </div>
    )
}
