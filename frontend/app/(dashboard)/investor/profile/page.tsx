"use client"

import { useState, useEffect } from "react"
import { useSearchParams } from "next/navigation"
import { getUserProfile } from "@/lib/api"
import { useAccount } from "wagmi"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Separator } from "@/components/ui/separator"
import { Switch } from "@/components/ui/switch"
import { Label } from "@/components/ui/label"
import { Shield, CheckCircle2, AlertTriangle, FileText } from "lucide-react"
import { KYCModal } from "@/components/kyc/KYCModal"

export default function ProfilePage() {
    const searchParams = useSearchParams()
    const { address } = useAccount()
    const [user, setUser] = useState({
        kycStatus: "pending",
        accredited: false,
        email: "",
        wallet: ""
    })
    const [autoTriggerKYC, setAutoTriggerKYC] = useState(false)

    useEffect(() => {
        if (address) {
            getUserProfile(address).then(profile => {
                setUser({
                    kycStatus: profile.kyc_status,
                    accredited: false, // Mock for now
                    email: profile.email,
                    wallet: address
                })
            })
        }
    }, [address])

    useEffect(() => {
        if (searchParams?.get('triggerKYC') === 'true' && user.kycStatus !== 'verified') {
            setAutoTriggerKYC(true)
        }
    }, [searchParams, user.kycStatus])

    const handleKYCSuccess = () => {
        setUser(prev => ({ ...prev, kycStatus: "verified" }))
    }

    return (
        <div className="flex-1 space-y-8 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Profile & Settings</h2>
            </div>

            <div className="grid gap-4 md:grid-cols-2">
                {/* KYC Status */}
                <Card>
                    <CardHeader>
                        <CardTitle className="flex items-center gap-2">
                            <Shield className="h-5 w-5" />
                            Identity Verification (KYC)
                        </CardTitle>
                        <CardDescription>
                            Your identity verification status determines your trading limits.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        {user.kycStatus === "verified" ? (
                            <div className="flex items-center gap-2 p-4 bg-green-500/10 text-green-600 rounded-lg border border-green-500/20">
                                <CheckCircle2 className="h-5 w-5" />
                                <span className="font-medium">Identity Verified</span>
                            </div>
                        ) : (
                            <div className="flex items-center gap-2 p-4 bg-yellow-500/10 text-yellow-600 rounded-lg border border-yellow-500/20">
                                <AlertTriangle className="h-5 w-5" />
                                <span className="font-medium">Verification Required</span>
                            </div>
                        )}
                    </CardContent>
                    <CardFooter>
                        {user.kycStatus !== "verified" && (
                            <KYCModal
                                address={user.wallet}
                                onSuccess={handleKYCSuccess}
                                defaultOpen={autoTriggerKYC}
                            />
                        )}
                    </CardFooter>
                </Card>

                {/* Accreditation */}
                <Card>
                    <CardHeader>
                        <CardTitle className="flex items-center gap-2">
                            <FileText className="h-5 w-5" />
                            Accredited Investor Status
                        </CardTitle>
                        <CardDescription>
                            Required for accessing certain high-yield assets.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="flex items-center justify-between p-4 border rounded-lg">
                            <div>
                                <p className="font-medium">Current Status</p>
                                <Badge variant={user.accredited ? "default" : "secondary"} className="mt-1">
                                    {user.accredited ? "Accredited" : "Not Accredited"}
                                </Badge>
                            </div>
                            {!user.accredited && (
                                <Button variant="outline">Apply for Upgrade</Button>
                            )}
                        </div>
                    </CardContent>
                </Card>
            </div>

            <Separator />

            <div className="space-y-4">
                <h3 className="text-lg font-medium">Security Settings</h3>
                <Card>
                    <CardContent className="p-6 space-y-6">
                        <div className="flex items-center justify-between">
                            <div className="space-y-0.5">
                                <Label className="text-base">Two-factor Authentication</Label>
                                <p className="text-sm text-muted-foreground">
                                    Secure your account with Google Authenticator.
                                </p>
                            </div>
                            <Switch />
                        </div>
                        <Separator />
                        <div className="flex items-center justify-between">
                            <div className="space-y-0.5">
                                <Label className="text-base">Wallet Authorization</Label>
                                <p className="text-sm text-muted-foreground">
                                    Manage connected wallets and permissions.
                                </p>
                            </div>
                            <Button variant="outline">Manage Wallets</Button>
                        </div>
                    </CardContent>
                </Card>
            </div>
        </div>
    )
}
