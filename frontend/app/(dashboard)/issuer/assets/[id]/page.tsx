"use client"

import { useEffect, useState, Suspense } from "react"
import { useParams, useRouter } from "next/navigation"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Progress } from "@/components/ui/progress"
import {
    ArrowLeft, FileText, ExternalLink, Loader2, Building2, MapPin,
    Home, Ruler, Users, Wallet, FileCheck, DollarSign, Settings,
    Calendar, BedDouble, Bath, Square, TrendingUp, AlertCircle
} from "lucide-react"
import { toast } from "sonner"
import { getAsset, Asset, API_BASE_URL, getBudgets, getExpenseRequests, ExpenseBudget, ExpenseRequest } from "@/lib/api"
import { ImagePreviewDialog } from "@/components/image-preview-dialog"
import { SettlementForm } from "@/components/expenses/SettlementForm"
import { ExpenseReviewModal } from "@/components/expenses/ExpenseReviewModal"
import { EscrowManagement } from "@/components/escrow-management"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"

function AssetDetailContent() {
    const params = useParams()
    const router = useRouter()
    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [previewImage, setPreviewImage] = useState<string | null>(null)
    const [budgets, setBudgets] = useState<ExpenseBudget[]>([])
    const [requests, setRequests] = useState<ExpenseRequest[]>([])
    const [viewingRequest, setViewingRequest] = useState<ExpenseRequest | null>(null)

    const fetchData = async () => {
        if (!params.id) return
        try {
            const [assetData, budgetsData, requestsData] = await Promise.all([
                getAsset(params.id as string),
                getBudgets(parseInt(params.id as string)),
                getExpenseRequests(parseInt(params.id as string))
            ])
            setAsset(assetData)
            setBudgets(budgetsData)
            setRequests(requestsData)
        } catch (error) {
            console.error("Failed to load asset data:", error)
            toast.error("Failed to load asset details")
        } finally {
            setLoading(false)
        }
    }

    useEffect(() => {
        fetchData()
    }, [params.id])

    const handleDocumentClick = (docUrl: string) => {
        window.open(docUrl, '_blank')
    }

    if (loading) {
        return <div className="flex items-center justify-center h-full min-h-[60vh]"><Loader2 className="h-8 w-8 animate-spin" /></div>
    }

    if (!asset) {
        return <div className="flex flex-col items-center justify-center h-full min-h-[60vh] text-muted-foreground">
            <p>Asset not found</p>
            <Button variant="link" onClick={() => router.back()}>Go Back</Button>
        </div>
    }

    const getStatusColor = (status: string) => {
        switch (status) {
            case 'verified': return 'default'
            case 'pending_admin': return 'destructive'
            case 'pending_custodian': return 'secondary'
            default: return 'outline'
        }
    }

    return (
        <div className="flex-1 space-y-6 p-8 pt-6 max-w-[1600px] mx-auto">
            {/* Header Section */}
            <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                <div className="flex items-start gap-4">
                    <Button variant="outline" size="icon" className="h-9 w-9 mt-1" onClick={() => router.back()}>
                        <ArrowLeft className="h-4 w-4" />
                    </Button>
                    <div className="space-y-1">
                        <div className="flex items-center gap-3">
                            <h2 className="text-3xl font-bold tracking-tight">{asset.name}</h2>
                            <Badge variant={getStatusColor(asset.status) as any} className="capitalize">
                                {asset.status.replace('_', ' ')}
                            </Badge>
                        </div>
                        <div className="flex items-center gap-4 text-sm text-muted-foreground">
                            <div className="flex items-center gap-1">
                                <span className="font-mono bg-muted px-1.5 py-0.5 rounded text-xs font-semibold text-foreground">{asset.symbol}</span>
                            </div>
                            {asset.location && (
                                <div className="flex items-center gap-1">
                                    <MapPin className="h-3.5 w-3.5" />
                                    {asset.location}
                                </div>
                            )}
                            {asset.asset_type && (
                                <div className="flex items-center gap-1 capitalize">
                                    <Building2 className="h-3.5 w-3.5" />
                                    {asset.asset_type.replace('_', ' ')}
                                </div>
                            )}
                        </div>
                    </div>
                </div>
                <div className="flex gap-3">
                    {/* Action buttons can go here */}
                </div>
            </div>

            {/* Key Metrics Bar */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                <Card>
                    <CardContent className="p-4 flex flex-col gap-1">
                        <span className="text-xs font-medium text-muted-foreground uppercase">Token Price</span>
                        <div className="text-2xl font-bold">${asset.tokenomics?.token_price || '0'}</div>
                    </CardContent>
                </Card>
                <Card>
                    <CardContent className="p-4 flex flex-col gap-1">
                        <span className="text-xs font-medium text-muted-foreground uppercase">Total Supply</span>
                        <div className="text-2xl font-bold">{asset.tokenomics?.total_supply ? parseInt(asset.tokenomics.total_supply).toLocaleString() : '0'}</div>
                    </CardContent>
                </Card>
                <Card>
                    <CardContent className="p-4 flex flex-col gap-1">
                        <span className="text-xs font-medium text-muted-foreground uppercase">Projected APY</span>
                        <div className="text-2xl font-bold text-green-600">{asset.projected_apy || '0'}%</div>
                    </CardContent>
                </Card>
                <Card>
                    <CardContent className="p-4 flex flex-col gap-1">
                        <span className="text-xs font-medium text-muted-foreground uppercase">Min Investment</span>
                        <div className="text-2xl font-bold">${asset.min_investment ? parseInt(asset.min_investment).toLocaleString() : '0'}</div>
                    </CardContent>
                </Card>
            </div>

            <Tabs defaultValue="overview" className="w-full space-y-6">
                <TabsList className="w-full justify-start border-b rounded-none h-auto p-0 bg-transparent space-x-6">
                    <TabsTrigger value="overview" className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent px-4 py-3">Overview</TabsTrigger>
                    <TabsTrigger value="financials" className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent px-4 py-3">Financials</TabsTrigger>
                    <TabsTrigger value="tokenomics" className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent px-4 py-3">Tokenomics</TabsTrigger>
                    <TabsTrigger value="documents" className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent px-4 py-3">Documents & Legal</TabsTrigger>
                    <TabsTrigger value="management" className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent px-4 py-3">Management</TabsTrigger>
                </TabsList>

                {/* Overview Tab */}
                <TabsContent value="overview" className="space-y-6">
                    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                        {/* Main Content: Images & Description */}
                        <div className="lg:col-span-2 space-y-6">
                            {/* Image Gallery */}
                            {asset.images && asset.images.length > 0 ? (
                                <div className="grid grid-cols-4 gap-2 h-[300px] md:h-[400px]">
                                    <div className="col-span-3 row-span-2 relative rounded-lg overflow-hidden cursor-pointer group" onClick={() => setPreviewImage(asset.images[0])}>
                                        {/* eslint-disable-next-line @next/next/no-img-element */}
                                        <img
                                            src={asset.images[0].startsWith('http') ? asset.images[0] : `${API_BASE_URL}${asset.images[0].startsWith('/') ? '' : '/'}${asset.images[0]}`}
                                            alt="Main Asset Image"
                                            className="object-cover w-full h-full group-hover:scale-105 transition-transform duration-500"
                                        />
                                    </div>
                                    <div className="col-span-1 flex flex-col gap-2 h-full">
                                        {asset.images.slice(1, 3).map((img, i) => (
                                            <div key={i} className="flex-1 relative rounded-lg overflow-hidden cursor-pointer group" onClick={() => setPreviewImage(img)}>
                                                {/* eslint-disable-next-line @next/next/no-img-element */}
                                                <img
                                                    src={img.startsWith('http') ? img : `${API_BASE_URL}${img.startsWith('/') ? '' : '/'}${img}`}
                                                    alt={`Asset Image ${i + 1}`}
                                                    className="object-cover w-full h-full group-hover:scale-105 transition-transform duration-500"
                                                />
                                            </div>
                                        ))}
                                        {asset.images.length > 3 && (
                                            <div className="flex-1 relative rounded-lg overflow-hidden cursor-pointer group bg-muted flex items-center justify-center" onClick={() => setPreviewImage(asset.images[3])}>
                                                <span className="text-sm font-medium text-muted-foreground">+{asset.images.length - 3} more</span>
                                            </div>
                                        )}
                                    </div>
                                </div>
                            ) : (
                                <div className="h-[300px] bg-muted rounded-lg flex items-center justify-center text-muted-foreground">
                                    <div className="flex flex-col items-center gap-2">
                                        <Building2 className="h-10 w-10 opacity-20" />
                                        <span>No images available</span>
                                    </div>
                                </div>
                            )}

                            <Card>
                                <CardHeader>
                                    <CardTitle>About this Asset</CardTitle>
                                </CardHeader>
                                <CardContent>
                                    <p className="whitespace-pre-wrap text-muted-foreground leading-relaxed">
                                        {asset.description}
                                    </p>
                                </CardContent>
                            </Card>
                        </div>

                        {/* Sidebar: Property Specs & Quick Stats */}
                        <div className="space-y-6">
                            <Card>
                                <CardHeader>
                                    <CardTitle>Property Details</CardTitle>
                                </CardHeader>
                                <CardContent className="grid grid-cols-2 gap-4">
                                    <div className="flex flex-col gap-1 p-3 bg-muted/50 rounded-lg">
                                        <div className="flex items-center gap-2 text-muted-foreground text-xs font-medium uppercase">
                                            <Square className="h-3.5 w-3.5" /> Sqft
                                        </div>
                                        <div className="text-xl font-semibold">{asset.sqft?.toLocaleString() || '-'}</div>
                                    </div>
                                    <div className="flex flex-col gap-1 p-3 bg-muted/50 rounded-lg">
                                        <div className="flex items-center gap-2 text-muted-foreground text-xs font-medium uppercase">
                                            <BedDouble className="h-3.5 w-3.5" /> Beds
                                        </div>
                                        <div className="text-xl font-semibold">{asset.beds || '-'}</div>
                                    </div>
                                    <div className="flex flex-col gap-1 p-3 bg-muted/50 rounded-lg">
                                        <div className="flex items-center gap-2 text-muted-foreground text-xs font-medium uppercase">
                                            <Bath className="h-3.5 w-3.5" /> Baths
                                        </div>
                                        <div className="text-xl font-semibold">{asset.baths || '-'}</div>
                                    </div>
                                    <div className="flex flex-col gap-1 p-3 bg-muted/50 rounded-lg">
                                        <div className="flex items-center gap-2 text-muted-foreground text-xs font-medium uppercase">
                                            <Calendar className="h-3.5 w-3.5" /> Built
                                        </div>
                                        <div className="text-xl font-semibold">{asset.year_built || '-'}</div>
                                    </div>
                                    <div className="col-span-2 flex flex-col gap-1 p-3 bg-muted/50 rounded-lg">
                                        <div className="flex items-center gap-2 text-muted-foreground text-xs font-medium uppercase">
                                            <MapPin className="h-3.5 w-3.5" /> Lot Size
                                        </div>
                                        <div className="text-xl font-semibold">{asset.lot_size?.toLocaleString() || '-'} sqft</div>
                                    </div>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <CardTitle>Operations</CardTitle>
                                </CardHeader>
                                <CardContent className="space-y-4">
                                    <div className="flex justify-between items-center">
                                        <span className="text-sm text-muted-foreground">Occupancy Rate</span>
                                        <Badge variant="outline">{asset.occupancy_rate || 'N/A'}</Badge>
                                    </div>
                                    <Separator />
                                    <div>
                                        <span className="text-sm text-muted-foreground block mb-1">Property Manager</span>
                                        <span className="font-medium">{asset.property_manager || 'N/A'}</span>
                                    </div>
                                    <Separator />
                                    <div>
                                        <span className="text-sm text-muted-foreground block mb-1">Tenant Profile</span>
                                        <p className="text-sm line-clamp-3">{asset.tenant_profile || 'N/A'}</p>
                                    </div>
                                </CardContent>
                            </Card>
                        </div>
                    </div>
                </TabsContent>

                {/* Financials Tab */}
                <TabsContent value="financials" className="space-y-6">
                    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                        <Card className="md:col-span-2">
                            <CardHeader>
                                <CardTitle className="flex items-center gap-2"><Wallet className="h-5 w-5" /> Financial Overview</CardTitle>
                                <CardDescription>Key financial metrics and operating figures</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <div className="grid grid-cols-2 gap-8">
                                    <div className="space-y-6">
                                        <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">Capital Stack</h4>
                                        <div className="space-y-4">
                                            <div className="flex justify-between items-end">
                                                <span className="text-sm">Purchase Price</span>
                                                <span className="text-xl font-bold">${asset.purchase_price?.toLocaleString() || '0'}</span>
                                            </div>
                                            <Separator />
                                            <div className="flex justify-between items-end">
                                                <span className="text-sm">Renovation Reserve</span>
                                                <span className="text-xl font-bold">${asset.renovation_reserve?.toLocaleString() || '0'}</span>
                                            </div>
                                            <Separator />
                                            <div className="flex justify-between items-end">
                                                <span className="text-sm">Operating Reserve</span>
                                                <span className="text-xl font-bold">${asset.operating_reserve?.toLocaleString() || '0'}</span>
                                            </div>
                                        </div>
                                    </div>
                                    <div className="space-y-6">
                                        <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">Operating (Annual)</h4>
                                        <div className="space-y-4">
                                            <div className="flex justify-between items-end">
                                                <span className="text-sm">Gross Rent</span>
                                                <span className="text-xl font-bold text-green-600">+${asset.annual_rent?.toLocaleString() || '0'}</span>
                                            </div>
                                            <Separator />
                                            <div className="flex justify-between items-end">
                                                <span className="text-sm">Expenses</span>
                                                <span className="text-xl font-bold text-red-600">-${asset.annual_expenses?.toLocaleString() || '0'}</span>
                                            </div>
                                            <Separator />
                                            <div className="flex justify-between items-end bg-muted/30 p-2 rounded">
                                                <span className="text-sm font-medium">Net Operating Income</span>
                                                <span className="text-xl font-bold text-blue-600">${(asset.annual_rent && asset.annual_expenses ? (asset.annual_rent - asset.annual_expenses) : 0).toLocaleString()}</span>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>

                    </div>
                </TabsContent>

                {/* Tokenomics Tab */}
                <TabsContent value="tokenomics" className="space-y-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>Tokenomics</CardTitle>
                        </CardHeader>
                        <CardContent className="space-y-6">
                            <div>
                                <div className="flex justify-between text-sm mb-2">
                                    <span className="text-muted-foreground">Soft Cap</span>
                                    <span className="font-medium">${asset.tokenomics?.soft_cap ? parseFloat(asset.tokenomics.soft_cap).toLocaleString() : '0'}</span>
                                </div>
                                <div className="flex justify-between text-sm mb-2">
                                    <span className="text-muted-foreground">Hard Cap</span>
                                    <span className="font-medium">${asset.tokenomics?.hard_cap ? parseFloat(asset.tokenomics.hard_cap).toLocaleString() : '0'}</span>
                                </div>
                                <Progress value={0} className="h-2" />
                                <p className="text-xs text-muted-foreground mt-2 text-right">0% Funded</p>
                            </div>
                            <Separator />
                            <div className="grid grid-cols-2 gap-4">
                                <div>
                                    <div className="text-xs text-muted-foreground mb-1">Token Name</div>
                                    <div className="font-medium">{asset.tokenomics?.token_name || '-'}</div>
                                </div>
                                <div>
                                    <div className="text-xs text-muted-foreground mb-1">Symbol</div>
                                    <div className="font-medium">{asset.tokenomics?.token_symbol || '-'}</div>
                                </div>
                                <div>
                                    <div className="text-xs text-muted-foreground mb-1">Decimals</div>
                                    <div className="font-medium">{asset.tokenomics?.decimals || 18}</div>
                                </div>
                                <div>
                                    <div className="text-xs text-muted-foreground mb-1">NAV</div>
                                    <div className="font-medium">${asset.tokenomics?.nav ? parseFloat(asset.tokenomics.nav).toLocaleString() : '0'}</div>
                                </div>
                            </div>
                        </CardContent>
                    </Card>
                </TabsContent>


                {/* Documents & Legal Tab */}
                <TabsContent value="documents" className="space-y-6">
                    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                        <Card className="md:col-span-2">
                            <CardHeader>
                                <CardTitle className="flex items-center gap-2"><FileCheck className="h-5 w-5" /> Legal Documents</CardTitle>
                            </CardHeader>
                            <CardContent>
                                {asset.documents && asset.documents.length > 0 ? (
                                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                        {asset.documents.map((doc, i) => {
                                            const filename = doc.split('/').pop() || `Document ${i + 1}`
                                            return (
                                                <div key={i} className="flex items-center p-4 border rounded-lg hover:bg-muted/50 transition-colors cursor-pointer group" onClick={() => handleDocumentClick(doc)}>
                                                    <div className="h-10 w-10 rounded-full bg-blue-50 flex items-center justify-center text-blue-600 mr-4 group-hover:bg-blue-100">
                                                        <FileText className="h-5 w-5" />
                                                    </div>
                                                    <div className="flex-1 overflow-hidden">
                                                        <div className="font-medium truncate" title={filename}>{filename}</div>
                                                        <div className="text-xs text-muted-foreground flex items-center gap-1">
                                                            View Document <ExternalLink className="h-3 w-3" />
                                                        </div>
                                                    </div>
                                                </div>
                                            )
                                        })}
                                    </div>
                                ) : (
                                    <div className="text-center py-12 text-muted-foreground border-2 border-dashed rounded-lg">
                                        <FileText className="h-10 w-10 mx-auto mb-3 opacity-20" />
                                        <p>No documents uploaded for this asset.</p>
                                    </div>
                                )}
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>SPV Information</CardTitle>
                            </CardHeader>
                            <CardContent className="space-y-4">
                                <div>
                                    <div className="text-sm font-medium text-muted-foreground mb-1">SPV Name</div>
                                    <div className="text-lg font-medium">{asset.spv_name}</div>
                                </div>
                                <Separator />
                                <div>
                                    <div className="text-sm font-medium text-muted-foreground mb-1">Registration Number</div>
                                    <div className="font-mono bg-muted p-2 rounded text-sm">{asset.spv_reg_no}</div>
                                </div>
                                <div className="bg-blue-50 text-blue-800 p-3 rounded-md text-sm flex gap-2 mt-4">
                                    <AlertCircle className="h-4 w-4 flex-shrink-0 mt-0.5" />
                                    <p>Ensure all legal documents match the SPV details provided above.</p>
                                </div>
                            </CardContent>
                        </Card>
                    </div>
                </TabsContent>

                {/* Management Tab */}
                <TabsContent value="management" className="space-y-6">
                    <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                        {/* Escrow Management */}
                        <EscrowManagement assetId={parseInt(params.id as string)} assetName={asset.name} />
                    </div>
                </TabsContent>
            </Tabs>

            <ImagePreviewDialog
                open={!!previewImage}
                onOpenChange={(open) => !open && setPreviewImage(null)}
                imageUrl={previewImage || ""}
            />

            {
                viewingRequest && (
                    <ExpenseReviewModal
                        request={viewingRequest}
                        onClose={() => setViewingRequest(null)}
                        onActionComplete={() => setViewingRequest(null)}
                        readOnly
                    />
                )
            }
        </div >
    )
}

export default function AssetDetailPage() {
    return (
        <Suspense fallback={<div className="flex items-center justify-center h-full"><Loader2 className="h-8 w-8 animate-spin" /></div>}>
            <AssetDetailContent />
        </Suspense>
    )
}
