"use client"

import { useEffect, useState } from "react"
import { useParams, useRouter } from "next/navigation"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Separator } from "@/components/ui/separator"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { FileText, ShieldCheck, ExternalLink, CheckCircle2, Building2, Coins, AlertCircle, XCircle, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { getAsset, Asset, custodianVerify, custodianReject, uploadFile, getPresignedURL } from "@/lib/api"

import { ImagePreviewDialog } from "@/components/image-preview-dialog"
import { FileUpload } from "@/components/ui/file-upload"

export default function VerificationDetailPage() {
    const params = useParams()
    const router = useRouter()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [processing, setProcessing] = useState(false)

    // Verification State
    const [isVerified, setIsVerified] = useState(false)
    const [attestationFile, setAttestationFile] = useState<File | null>(null)
    const [attestationURL, setAttestationURL] = useState("")
    const [attestationHash, setAttestationHash] = useState("")
    const [isUploading, setIsUploading] = useState(false)
    const [custodianNotes, setCustodianNotes] = useState("")
    const [previewImage, setPreviewImage] = useState<string | null>(null)

    useEffect(() => {
        const fetchAsset = async () => {
            if (!params.id) return
            try {
                const data = await getAsset(params.id as string)
                setAsset(data)
            } catch (error) {
                console.error("Failed to fetch asset:", error)
                toast.error("Failed to load asset details")
            } finally {
                setLoading(false)
            }
        }
        fetchAsset()
    }, [params.id])

    const handleDocumentClick = async (docUrl: string) => {
        try {
            const url = new URL(docUrl)
            const pathParts = url.pathname.split('/').filter(Boolean)
            if (pathParts.length < 2) {
                window.open(docUrl, '_blank')
                return
            }

            const bucket = pathParts[0]

            if (bucket === 'sensitive') {
                const presignedUrl = await getPresignedURL(docUrl)
                window.open(presignedUrl, '_blank')
            } else {
                window.open(docUrl, '_blank')
            }
        } catch (error) {
            console.error("Failed to get presigned URL:", error)
            window.open(docUrl, '_blank')
        }
    }

    const handleAttestationUpload = async (file: File | null) => {
        if (file) {
            setAttestationFile(file)
            setIsUploading(true)
            try {
                const result = await uploadFile(file, 'sensitive', 'attestation')
                setAttestationURL(result.url)
                setAttestationHash(result.sha256_hash)
                toast.success("Attestation document uploaded")
            } catch (error) {
                console.error("Upload failed:", error)
                toast.error("Failed to upload attestation document")
                setAttestationFile(null)
            } finally {
                setIsUploading(false)
            }
        } else {
            setAttestationFile(null)
        }
    }

    const handleVerify = async () => {
        if (!asset) return

        if (!isVerified) {
            toast.error("Please certify physical verification")
            return
        }
        if (!attestationURL || !attestationHash) {
            toast.error("Please upload the signed Attestation document")
            return
        }

        setProcessing(true)
        try {
            await custodianVerify(asset.id, attestationURL, attestationHash, custodianNotes)

            toast.success("Asset Verified Successfully", {
                description: "Attestation uploaded and asset forwarded to Admin for deployment.",
            })

            router.push("/custodian/verification")
        } catch (error) {
            console.error("Verification failed:", error)
            toast.error("Failed to verify asset")
        } finally {
            setProcessing(false)
        }
    }

    const handleReject = async () => {
        if (!asset) return

        if (!custodianNotes.trim()) {
            toast.error("Rejection requires notes", {
                description: "Please explain the legal flaws or missing documents."
            })
            return
        }

        setProcessing(true)
        try {
            await custodianReject(asset.id, custodianNotes)

            toast.success("Asset Rejected", {
                description: "Issuer has been notified to correct legal flaws.",
            })

            router.push("/custodian/verification")
        } catch (error) {
            console.error("Rejection failed:", error)
            toast.error("Failed to reject asset")
        } finally {
            setProcessing(false)
        }
    }

    if (loading) {
        return <div className="flex items-center justify-center h-full p-8"><Loader2 className="h-8 w-8 animate-spin" /></div>
    }

    if (!asset) {
        return <div className="flex items-center justify-center h-full p-8">Asset not found</div>
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">{asset.name}</h2>
                    <p className="text-muted-foreground">
                        {asset.symbol} • {asset.spv_name}
                        {asset.location && ` • ${asset.location}`}
                        {asset.asset_type && ` • ${asset.asset_type.replace('_', ' ')}`}
                    </p>
                </div>
                <div className="text-right">
                    <div className="text-2xl font-bold">${parseFloat(asset.tokenomics?.nav || '0').toLocaleString()}</div>
                    <p className="text-sm text-muted-foreground">NAV</p>
                </div>
            </div>

            <Tabs defaultValue="property" className="space-y-4">
                <TabsList className="grid w-full grid-cols-6">
                    <TabsTrigger value="property">Property</TabsTrigger>
                    <TabsTrigger value="documents">Documents</TabsTrigger>
                    <TabsTrigger value="operations">Operations</TabsTrigger>
                    <TabsTrigger value="legal">Legal</TabsTrigger>
                    <TabsTrigger value="financials">Financials</TabsTrigger>
                    <TabsTrigger value="tokenomics">Tokenomics</TabsTrigger>
                </TabsList>

                <TabsContent value="documents" className="space-y-4">
                    <div className="grid grid-cols-1 gap-4">
                        <Card>
                            <CardHeader>
                                <CardTitle className="flex items-center gap-2">
                                    <FileText className="h-5 w-5" />
                                    Document Review
                                </CardTitle>
                                <CardDescription>Legal and supporting documents.</CardDescription>
                            </CardHeader>
                            <CardContent className="space-y-6">
                                {(() => {
                                    const docs = asset.documents || []

                                    // Categorize documents
                                    const legalDocs = docs.filter(d =>
                                        d.includes('deed_of_trust') ||
                                        d.includes('title_report') ||
                                        d.includes('operating_agreement')
                                    )

                                    const financialDocs = docs.filter(d =>
                                        d.includes('bank_account_proof')
                                    )

                                    const otherDocs = docs.filter(d =>
                                        !legalDocs.includes(d) && !financialDocs.includes(d)
                                    )

                                    const renderDocSection = (title: string, documents: string[], iconColor: string) => {
                                        if (documents.length === 0) return null
                                        return (
                                            <div className="space-y-3">
                                                <h4 className="text-sm font-medium text-muted-foreground uppercase tracking-wider">{title}</h4>
                                                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                    {documents.map((docUrl, index) => {
                                                        const filename = docUrl.split('/').pop() || `Document ${index + 1}`
                                                        const hash = asset.document_hashes ? asset.document_hashes[filename] : null

                                                        // Clean up display name
                                                        let displayName = filename
                                                        if (filename.includes('deed_of_trust')) displayName = 'Deed of Trust'
                                                        else if (filename.includes('title_report')) displayName = 'Title Report'
                                                        else if (filename.includes('operating_agreement')) displayName = 'Operating Agreement'
                                                        else if (filename.includes('bank_account_proof')) displayName = 'Bank Account Proof'

                                                        return (
                                                            <div key={index} className="border rounded-lg p-3 space-y-2 bg-card hover:bg-accent/50 transition-colors">
                                                                <div className="flex items-center justify-between">
                                                                    <div className="flex items-center gap-3 overflow-hidden">
                                                                        <div className={`p-2 rounded-full bg-${iconColor}-100 dark:bg-${iconColor}-900/20`}>
                                                                            <FileText className={`h-4 w-4 text-${iconColor}-600 dark:text-${iconColor}-400`} />
                                                                        </div>
                                                                        <div className="min-w-0">
                                                                            <p className="text-sm font-medium truncate">{displayName}</p>
                                                                            <p className="text-xs text-muted-foreground truncate" title={filename}>{filename}</p>
                                                                        </div>
                                                                    </div>
                                                                    <Button variant="ghost" size="icon" className="h-8 w-8" onClick={() => handleDocumentClick(docUrl)}>
                                                                        <ExternalLink className="h-4 w-4" />
                                                                    </Button>
                                                                </div>
                                                                {hash && (
                                                                    <div className="bg-muted/50 p-1.5 rounded text-[10px] font-mono break-all text-muted-foreground">
                                                                        SHA256: {hash.substring(0, 20)}...
                                                                    </div>
                                                                )}
                                                            </div>
                                                        )
                                                    })}
                                                </div>
                                            </div>
                                        )
                                    }

                                    if (docs.length === 0) {
                                        return <p className="text-sm text-muted-foreground">No documents uploaded.</p>
                                    }

                                    return (
                                        <div className="space-y-6">
                                            {renderDocSection("Legal Documents", legalDocs, "blue")}
                                            {legalDocs.length > 0 && <Separator />}

                                            {renderDocSection("Financial Documents", financialDocs, "green")}
                                            {financialDocs.length > 0 && <Separator />}

                                            {renderDocSection("Other Documents", otherDocs, "gray")}
                                        </div>
                                    )
                                })()}
                            </CardContent>
                        </Card>
                    </div>
                </TabsContent>

                <TabsContent value="property" className="space-y-4">
                    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{asset.sqft?.toLocaleString() || 'N/A'}</div><p className="text-xs text-muted-foreground">Sqft</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{asset.beds || 'N/A'}</div><p className="text-xs text-muted-foreground">Beds</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{asset.baths || 'N/A'}</div><p className="text-xs text-muted-foreground">Baths</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{asset.year_built || 'N/A'}</div><p className="text-xs text-muted-foreground">Year Built</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{asset.lot_size?.toLocaleString() || 'N/A'}</div><p className="text-xs text-muted-foreground">Lot Size (sqft)</p></CardContent></Card>
                    </div>
                    <Card>
                        <CardHeader><CardTitle className="text-base">Description</CardTitle></CardHeader>
                        <CardContent>
                            <p className="text-sm text-muted-foreground whitespace-pre-wrap">{asset.description}</p>
                        </CardContent>
                    </Card>

                    {asset.images && asset.images.length > 0 && (
                        <Card>
                            <CardHeader>
                                <CardTitle className="flex items-center gap-2">
                                    <FileText className="h-5 w-5" />
                                    Property Images
                                </CardTitle>
                                <CardDescription>Property photos and visual assets.</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                                    {asset.images.map((imgUrl, index) => (
                                        <div key={index} className="group relative aspect-video bg-muted rounded-lg overflow-hidden border cursor-pointer" onClick={() => setPreviewImage(imgUrl)}>
                                            {/* eslint-disable-next-line @next/next/no-img-element */}
                                            <img
                                                src={imgUrl}
                                                alt={`Asset image ${index + 1}`}
                                                className="object-cover w-full h-full transition-transform group-hover:scale-105"
                                            />
                                            <div className="absolute inset-0 bg-black/0 group-hover:bg-black/20 transition-colors flex items-center justify-center opacity-0 group-hover:opacity-100">
                                                <ExternalLink className="text-white h-6 w-6 drop-shadow-md" />
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            </CardContent>
                        </Card>
                    )}
                </TabsContent>

                <TabsContent value="operations" className="space-y-4">
                    <div className="grid grid-cols-2 gap-4">
                        <Card>
                            <CardHeader><CardTitle className="text-base">Occupancy</CardTitle></CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">{asset.occupancy_rate || 'N/A'}</div>
                                <p className="text-xs text-muted-foreground">Occupancy Rate</p>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader><CardTitle className="text-base">Management</CardTitle></CardHeader>
                            <CardContent>
                                <div className="text-lg font-medium">{asset.property_manager || 'N/A'}</div>
                                <p className="text-xs text-muted-foreground">Property Manager</p>
                            </CardContent>
                        </Card>
                    </div>
                    <Card>
                        <CardHeader><CardTitle className="text-base">Tenant Profile</CardTitle></CardHeader>
                        <CardContent>
                            <p className="text-sm text-muted-foreground whitespace-pre-wrap">{asset.tenant_profile || 'No tenant profile provided.'}</p>
                        </CardContent>
                    </Card>
                </TabsContent>

                <TabsContent value="tokenomics" className="space-y-4">
                    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">Total Supply</CardTitle>
                                <Coins className="h-4 w-4 text-muted-foreground" />
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">{asset.tokenomics?.total_supply ? parseInt(asset.tokenomics.total_supply).toLocaleString() : '0'}</div>
                                <p className="text-xs text-muted-foreground">Tokens</p>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">NAV</CardTitle>
                                <span className="text-muted-foreground font-bold">$</span>
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">${asset.tokenomics?.nav ? parseFloat(asset.tokenomics.nav).toLocaleString() : '0'}</div>
                                <p className="text-xs text-muted-foreground">Net Asset Value</p>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">Token Price</CardTitle>
                                <span className="text-muted-foreground font-bold">$</span>
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">${asset.tokenomics?.token_price ? parseFloat(asset.tokenomics.token_price).toLocaleString() : '0'}</div>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">Hard Cap</CardTitle>
                                <span className="text-muted-foreground font-bold">$</span>
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">${asset.tokenomics?.hard_cap ? parseFloat(asset.tokenomics.hard_cap).toLocaleString() : '0'}</div>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">Token Symbol</CardTitle>
                                <Coins className="h-4 w-4 text-muted-foreground" />
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">{asset.tokenomics?.token_symbol || '-'}</div>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">Decimals</CardTitle>
                                <Coins className="h-4 w-4 text-muted-foreground" />
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">{asset.tokenomics?.decimals || 18}</div>
                            </CardContent>
                        </Card>
                    </div>
                    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
                        <Card className="col-span-2">
                            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                                <CardTitle className="text-sm font-medium">Token Name</CardTitle>
                                <Coins className="h-4 w-4 text-muted-foreground" />
                            </CardHeader>
                            <CardContent>
                                <div className="text-2xl font-bold">{asset.tokenomics?.token_name || '-'}</div>
                            </CardContent>
                        </Card>
                    </div>
                </TabsContent>

                <TabsContent value="financials" className="space-y-4">
                    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold text-green-600">{asset.projected_apy ? `${asset.projected_apy}%` : 'N/A'}</div><p className="text-xs text-muted-foreground">Projected APY</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${asset.purchase_price?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Purchase Price</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${asset.renovation_reserve?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Renovation Reserve</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${asset.operating_reserve?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Operating Reserve</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${asset.annual_rent?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Annual Rent</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${asset.annual_expenses?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Annual Expenses</p></CardContent></Card>
                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${(asset.annual_rent && asset.annual_expenses ? (asset.annual_rent - asset.annual_expenses) : 0).toLocaleString()}</div><p className="text-xs text-muted-foreground">NOI</p></CardContent></Card>
                    </div>
                </TabsContent>

                <TabsContent value="legal" className="space-y-4">
                    <div className="grid grid-cols-2 gap-4">
                        <Card>
                            <CardHeader><CardTitle className="text-base">SPV Details</CardTitle></CardHeader>
                            <CardContent className="space-y-2">
                                <div><Label>Name</Label><div className="font-medium">{asset.spv_name}</div></div>
                                <div><Label>Reg No</Label><div className="font-medium">{asset.spv_reg_no}</div></div>
                            </CardContent>
                        </Card>
                    </div>
                </TabsContent>


            </Tabs>

            <Separator className="my-6" />

            <div className="grid gap-6 md:grid-cols-2">
                <Card className="border-blue-200 bg-blue-50/50 dark:bg-blue-950/20 dark:border-blue-900 col-span-2 md:col-span-1">
                    <CardHeader>
                        <CardTitle>Custodian Verification</CardTitle>
                        <CardDescription>Verify physical assets against on-chain records.</CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-6">
                        <div className="flex items-start space-x-3 space-y-0">
                            <Checkbox
                                id="verify"
                                checked={isVerified}
                                onCheckedChange={(checked) => setIsVerified(checked as boolean)}
                            />
                            <div className="grid gap-1.5 leading-none">
                                <label
                                    htmlFor="verify"
                                    className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70"
                                >
                                    I certify that I have verified the physical assets
                                </label>
                                <p className="text-sm text-muted-foreground">
                                    By checking this box, you confirm that the physical documents match the digital record.
                                </p>
                            </div>
                        </div>

                        <div className="space-y-2">
                            <Label>Upload Custodian Attestation</Label>
                            <div className="flex items-center gap-2">
                                <FileUpload
                                    value={attestationFile}
                                    onChange={handleAttestationUpload}
                                    accept=".pdf"
                                    label="Click to upload attestation PDF"
                                />
                            </div>
                            {isUploading && (
                                <p className="text-xs text-blue-600 flex items-center mt-1">
                                    <Loader2 className="h-3 w-3 mr-1 animate-spin" />
                                    Uploading...
                                </p>
                            )}
                        </div>

                        <div className="space-y-2">
                            <Label htmlFor="notes">Verification Notes / Rejection Reason</Label>
                            <Textarea
                                id="notes"
                                placeholder="Enter notes here. Required if rejecting."
                                value={custodianNotes}
                                onChange={(e) => setCustodianNotes(e.target.value)}
                            />
                        </div>

                        <div className="flex gap-3 pt-2">
                            <Button
                                variant="destructive"
                                className="flex-1"
                                onClick={handleReject}
                                disabled={processing}
                            >
                                {processing ? <Loader2 className="h-4 w-4 animate-spin" /> : <XCircle className="mr-2 h-4 w-4" />}
                                Reject (Legal Flaws)
                            </Button>
                            <Button
                                className="flex-1"
                                onClick={handleVerify}
                                disabled={processing || !isVerified}
                            >
                                {processing ? <Loader2 className="h-4 w-4 animate-spin" /> : <ShieldCheck className="mr-2 h-4 w-4" />}
                                Sign & Verify
                            </Button>
                        </div>
                    </CardContent>
                </Card>

                <Card className="col-span-2 md:col-span-1">
                    <CardHeader>
                        <CardTitle>Verification Status</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <div className="flex flex-col gap-4">
                            <div className="flex items-center justify-between p-3 border rounded-lg">
                                <div className="flex items-center gap-3">
                                    <CheckCircle2 className="h-5 w-5 text-green-500" />
                                    <span className="font-medium">Issuer Signature</span>
                                </div>
                                <Badge variant="outline" className="font-mono text-xs">Verified</Badge>
                            </div>
                            <div className="flex items-center justify-between p-3 border rounded-lg">
                                <div className="flex items-center gap-3">
                                    <CheckCircle2 className="h-5 w-5 text-green-500" />
                                    <span className="font-medium">Document Hashes</span>
                                </div>
                                <Badge variant="outline" className="font-mono text-xs">Match On-Chain</Badge>
                            </div>
                            <div className="flex items-center justify-between p-3 border rounded-lg bg-muted/30">
                                <div className="flex items-center gap-3">
                                    <AlertCircle className="h-5 w-5 text-yellow-500" />
                                    <span className="font-medium">Custodian Signature</span>
                                </div>
                                <Badge variant="secondary">Pending</Badge>
                            </div>
                        </div>
                    </CardContent>
                </Card>
            </div>

            <ImagePreviewDialog
                open={!!previewImage}
                onOpenChange={(open) => !open && setPreviewImage(null)}
                imageUrl={previewImage || ""}
            />
        </div>
    )
}
