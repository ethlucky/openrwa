"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from "@/components/ui/dialog"
import { Progress } from "@/components/ui/progress"
import { Shield, Upload, Camera, CheckCircle2, Loader2, AlertTriangle } from "lucide-react"
import { verifyKYC } from "@/lib/api"
import { toast } from "sonner"

interface KYCModalProps {
    address: string
    onSuccess: () => void
    defaultOpen?: boolean
}

export function KYCModal({ address, onSuccess, defaultOpen = false }: KYCModalProps) {
    const [open, setOpen] = useState(defaultOpen)
    const [step, setStep] = useState<"intro" | "upload" | "scan" | "processing" | "success">("intro")
    const [progress, setProgress] = useState(0)
    const [loading, setLoading] = useState(false)

    // Sync open state with defaultOpen prop
    useEffect(() => {
        if (defaultOpen) setOpen(true)
    }, [defaultOpen])

    const startVerification = () => {
        setStep("upload")
        setProgress(10)
    }

    const handleUpload = () => {
        setLoading(true)
        // Simulate upload delay
        setTimeout(() => {
            setLoading(false)
            setStep("scan")
            setProgress(40)
        }, 1500)
    }

    const handleScan = () => {
        setLoading(true)
        // Simulate scan delay
        setTimeout(() => {
            setLoading(false)
            setStep("processing")
            setProgress(70)
            processVerification()
        }, 2000)
    }

    const processVerification = async () => {
        try {
            // Simulate processing delay
            await new Promise(resolve => setTimeout(resolve, 2000))
            setProgress(90)

            // Call backend API
            await verifyKYC(address, 840) // 840 = USA (mock)

            setProgress(100)
            setStep("success")
            toast.success("Identity verified successfully")
            onSuccess()
        } catch (error) {
            console.error(error)
            toast.error("Verification failed. Please try again.")
            setStep("intro")
            setProgress(0)
        }
    }

    const reset = () => {
        setOpen(false)
        setTimeout(() => {
            setStep("intro")
            setProgress(0)
        }, 500)
    }

    return (
        <Dialog open={open} onOpenChange={(val) => {
            if (!val) reset()
            setOpen(val)
        }}>
            <DialogTrigger asChild>
                <Button>Start KYC Process</Button>
            </DialogTrigger>
            <DialogContent className="sm:max-w-[425px]">
                <DialogHeader>
                    <DialogTitle className="flex items-center gap-2">
                        <Shield className="h-5 w-5 text-primary" />
                        Identity Verification
                    </DialogTitle>
                    <DialogDescription>
                        Complete the following steps to verify your identity and unlock trading.
                    </DialogDescription>
                </DialogHeader>

                <div className="py-6">
                    {step !== "intro" && step !== "success" && (
                        <div className="mb-6 space-y-2">
                            <div className="flex justify-between text-xs text-muted-foreground">
                                <span>Verification Progress</span>
                                <span>{progress}%</span>
                            </div>
                            <Progress value={progress} className="h-2" />
                        </div>
                    )}

                    {step === "intro" && (
                        <div className="space-y-4 text-center">
                            <div className="mx-auto w-16 h-16 bg-primary/10 rounded-full flex items-center justify-center">
                                <Shield className="h-8 w-8 text-primary" />
                            </div>
                            <div className="space-y-2">
                                <h3 className="font-medium">Ready to verify?</h3>
                                <p className="text-sm text-muted-foreground">
                                    You will need a valid government ID and a device with a camera.
                                </p>
                            </div>
                            <div className="bg-yellow-500/10 border border-yellow-500/20 rounded-lg p-3 text-sm text-yellow-600 flex items-start gap-2 text-left">
                                <AlertTriangle className="h-4 w-4 mt-0.5 shrink-0" />
                                <span>This is a simulation. No real documents are stored.</span>
                            </div>
                        </div>
                    )}

                    {step === "upload" && (
                        <div className="space-y-4 text-center">
                            <div className="mx-auto w-16 h-16 bg-blue-500/10 rounded-full flex items-center justify-center">
                                <Upload className="h-8 w-8 text-blue-500" />
                            </div>
                            <div className="space-y-2">
                                <h3 className="font-medium">Upload ID Document</h3>
                                <p className="text-sm text-muted-foreground">
                                    Please upload a clear photo of your passport or driver's license.
                                </p>
                            </div>
                            <Button variant="outline" className="w-full h-24 border-dashed" onClick={handleUpload} disabled={loading}>
                                {loading ? <Loader2 className="h-6 w-6 animate-spin" /> : "Click to Upload (Simulated)"}
                            </Button>
                        </div>
                    )}

                    {step === "scan" && (
                        <div className="space-y-4 text-center">
                            <div className="mx-auto w-16 h-16 bg-purple-500/10 rounded-full flex items-center justify-center">
                                <Camera className="h-8 w-8 text-purple-500" />
                            </div>
                            <div className="space-y-2">
                                <h3 className="font-medium">Face Verification</h3>
                                <p className="text-sm text-muted-foreground">
                                    Position your face in the frame to verify you are a real person.
                                </p>
                            </div>
                            <div className="aspect-video bg-black/5 rounded-lg flex items-center justify-center border">
                                {loading ? (
                                    <div className="text-center space-y-2">
                                        <Loader2 className="h-8 w-8 animate-spin mx-auto text-muted-foreground" />
                                        <p className="text-xs text-muted-foreground">Scanning...</p>
                                    </div>
                                ) : (
                                    <Button onClick={handleScan}>Start Scan (Simulated)</Button>
                                )}
                            </div>
                        </div>
                    )}

                    {step === "processing" && (
                        <div className="space-y-4 text-center py-8">
                            <Loader2 className="h-12 w-12 animate-spin mx-auto text-primary" />
                            <div className="space-y-1">
                                <h3 className="font-medium">Verifying Information</h3>
                                <p className="text-sm text-muted-foreground">
                                    Please wait while we securely verify your identity...
                                </p>
                            </div>
                        </div>
                    )}

                    {step === "success" && (
                        <div className="space-y-4 text-center py-4">
                            <div className="mx-auto w-16 h-16 bg-green-500/10 rounded-full flex items-center justify-center">
                                <CheckCircle2 className="h-8 w-8 text-green-500" />
                            </div>
                            <div className="space-y-2">
                                <h3 className="font-medium text-green-600">Verification Successful</h3>
                                <p className="text-sm text-muted-foreground">
                                    Your identity has been verified. You can now access all investment features.
                                </p>
                            </div>
                        </div>
                    )}
                </div>

                <DialogFooter>
                    {step === "intro" && (
                        <Button onClick={startVerification} className="w-full">Continue</Button>
                    )}
                    {step === "success" && (
                        <Button onClick={() => setOpen(false)} className="w-full">Done</Button>
                    )}
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}
