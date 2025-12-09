"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { Loader2, CheckCircle2 } from "lucide-react"
import { getPendingCustodianAssets } from "@/lib/api"

export default function CustodianVerificationPage() {
    const router = useRouter()
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        const checkAssets = async () => {
            try {
                const assets = await getPendingCustodianAssets()
                if (assets.length > 0) {
                    router.replace(`/custodian/verification/${assets[0].id}`)
                } else {
                    setLoading(false)
                }
            } catch (error) {
                console.error("Failed to check assets:", error)
                setLoading(false)
            }
        }
        checkAssets()
    }, [router])

    if (loading) {
        return (
            <div className="flex items-center justify-center h-full p-8">
                <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
            </div>
        )
    }

    return (
        <div className="flex flex-col items-center justify-center h-full text-muted-foreground">
            <CheckCircle2 className="h-16 w-16 mb-4 opacity-50" />
            <p className="text-lg font-medium">All assets verified</p>
            <p className="text-sm mt-1">No pending verifications at this time</p>
        </div>
    )
}
