"use client"

import { useEffect, useState } from "react"
import { useParams } from "next/navigation"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { FileText, ExternalLink, Building2, Coins, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { getAsset, Asset, getPresignedURL } from "@/lib/api"

import { ImagePreviewDialog } from "@/components/image-preview-dialog"

export default function CustodyAssetDetailPage() {
    const params = useParams()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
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
                                <div className="grid gap-1">
                                    <Label className="text-sm font-medium text-muted-foreground">Name</Label>
                                    <div className="font-medium">{asset.spv_name}</div>
                                </div>
                                <div className="grid gap-1">
                                    <Label className="text-sm font-medium text-muted-foreground">Reg No</Label>
                                    <div className="font-medium">{asset.spv_reg_no}</div>
                                </div>
                            </CardContent>
                        </Card>
                    </div>
                </TabsContent>
            </Tabs>

            <ImagePreviewDialog
                open={!!previewImage}
                onOpenChange={(open) => !open && setPreviewImage(null)}
                imageUrl={previewImage || ""}
            />
        </div>
    )
}
