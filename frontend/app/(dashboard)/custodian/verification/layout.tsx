"use client"

import { useState, useEffect } from "react"
import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Loader2 } from "lucide-react"
import { toast } from "sonner"
import { getPendingCustodianAssets, Asset } from "@/lib/api"
import { useRouter, usePathname } from "next/navigation"

export default function VerificationLayout({
    children,
}: {
    children: React.ReactNode
}) {
    const [assets, setAssets] = useState<Asset[]>([])
    const [loading, setLoading] = useState(true)
    const router = useRouter()
    const pathname = usePathname()

    useEffect(() => {
        fetchPendingAssets()
    }, [])

    const fetchPendingAssets = async () => {
        try {
            const data = await getPendingCustodianAssets()
            setAssets(data)
        } catch (error) {
            console.error("Failed to fetch pending assets:", error)
            toast.error("Failed to load pending assets")
        } finally {
            setLoading(false)
        }
    }

    if (loading) {
        return (
            <div className="flex items-center justify-center h-full p-8">
                <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
            </div>
        )
    }

    return (
        <div className="flex h-[calc(100vh-4rem)]"> {/* Adjust height for navbar if needed */}
            {/* Left Sidebar - Asset Queue */}
            <div className="w-80 border-r bg-muted/40 p-4 overflow-y-auto">
                <h2 className="text-lg font-semibold mb-4">Pending Verification ({assets.length})</h2>
                {assets.length === 0 ? (
                    <div className="text-sm text-muted-foreground text-center py-8">
                        No assets to verify
                    </div>
                ) : (
                    <div className="space-y-2">
                        {assets.map((asset) => {
                            const isActive = pathname?.includes(`/custodian/verification/${asset.id}`)
                            return (
                                <Card
                                    key={asset.id}
                                    className={`cursor-pointer transition-all ${isActive
                                        ? "border-primary shadow-md"
                                        : "hover:border-muted-foreground/50"
                                        }`}
                                    onClick={() => router.push(`/custodian/verification/${asset.id}`)}
                                >
                                    <CardHeader className="p-4">
                                        <CardTitle className="text-sm">{asset.name}</CardTitle>
                                        <CardDescription className="text-xs">
                                            ID: {asset.id} • {asset.symbol}
                                        </CardDescription>
                                    </CardHeader>
                                </Card>
                            )
                        })}
                    </div>
                )}
            </div>

            {/* Main Content */}
            <div className="flex-1 overflow-y-auto">
                {children}
            </div>
        </div>
    )
}
