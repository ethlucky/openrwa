"use client"

import { useRouter, useSearchParams } from "next/navigation"
import { useEffect, useState, Suspense } from "react"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Separator } from "@/components/ui/separator"
import { CheckCircle2, XCircle, FileText, Coins, ExternalLink, Loader2, Clock, ShieldAlert, Save } from "lucide-react"
import { toast } from "sonner"
import { getPendingAssets, getAssets, getPresignedURL, Asset, adminPreliminaryReview, adminApprove, adminDeploy, getAsset, updateAsset, updateTokenomics, API_BASE_URL, getBudgets, getExpenseRequests, getVendors, ExpenseBudget, ExpenseRequest, AssetVendor } from "@/lib/api"
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from "@/components/ui/alert-dialog"
import { ImagePreviewDialog } from "@/components/image-preview-dialog"

function ReviewCenterContent() {
    // const router = useRouter()
    const searchParams = useSearchParams()
    const assetIdParam = searchParams.get('id')

    const [assets, setAssets] = useState<Asset[]>([])
    const [selectedAsset, setSelectedAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [adminNotes, setAdminNotes] = useState("")
    const [processingStatus, setProcessingStatus] = useState(false)
    const [deployModalOpen, setDeployModalOpen] = useState(false)
    const [previewImage, setPreviewImage] = useState<string | null>(null)
    const [activeTab, setActiveTab] = useState<"preliminary" | "final">("preliminary")

    // Expense Data
    const [budgets, setBudgets] = useState<ExpenseBudget[]>([])
    const [expenseRequests, setExpenseRequests] = useState<ExpenseRequest[]>([])
    const [vendors, setVendors] = useState<AssetVendor[]>([])

    // Tokenomics State
    const [tokenomics, setTokenomics] = useState({
        tokenName: "",
        tokenSymbol: "",
        hardCap: "",
        softCap: "",
        tokenPrice: "",
        nav: "",
        decimals: "18",
        totalSupply: ""
    })

    useEffect(() => {
        const init = async () => {
            setLoading(true)
            try {
                if (assetIdParam) {
                    // If ID is provided, fetch that specific asset
                    const asset = await getAsset(assetIdParam)
                    setAssets([asset]) // Put it in the list so it's selected
                    setSelectedAsset(asset)
                    setTokenomics({
                        tokenName: asset.tokenomics?.token_name || "",
                        tokenSymbol: asset.tokenomics?.token_symbol || "",
                        hardCap: asset.tokenomics?.hard_cap || "",
                        softCap: asset.tokenomics?.soft_cap || "",
                        tokenPrice: asset.tokenomics?.token_price || "",
                        nav: asset.tokenomics?.nav || "",
                        decimals: asset.tokenomics?.decimals ? asset.tokenomics.decimals.toString() : "18",
                        totalSupply: asset.tokenomics?.total_supply || ""
                    })
                } else {
                    // Load all assets
                    const data = await getAssets()
                    setAssets(data)
                    if (data.length > 0) {
                        setSelectedAsset(data[0])
                        setTokenomics({
                            tokenName: data[0].tokenomics?.token_name || "",
                            tokenSymbol: data[0].tokenomics?.token_symbol || "",
                            hardCap: data[0].tokenomics?.hard_cap || "",
                            softCap: data[0].tokenomics?.soft_cap || "",
                            tokenPrice: data[0].tokenomics?.token_price || "",
                            nav: data[0].tokenomics?.nav || "",
                            decimals: data[0].tokenomics?.decimals ? data[0].tokenomics.decimals.toString() : "18",
                            totalSupply: data[0].tokenomics?.total_supply || ""
                        })
                    }
                }
            } catch (error) {
                console.error("Failed to load assets:", error)
                toast.error("Failed to load assets")
            } finally {
                setLoading(false)
            }
        }
        init()
    }, [assetIdParam])

    useEffect(() => {
        const fetchExpenseData = async () => {
            if (!selectedAsset) return
            try {
                const [budgetsData, requestsData, vendorsData] = await Promise.all([
                    getBudgets(selectedAsset.id),
                    getExpenseRequests(selectedAsset.id),
                    getVendors(selectedAsset.id)
                ])
                setBudgets(budgetsData)
                setExpenseRequests(requestsData)
                setVendors(vendorsData)
            } catch (error) {
                console.error("Failed to fetch expense data:", error)
            }
        }
        fetchExpenseData()
    }, [selectedAsset])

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

    const handlePreliminaryReview = async (approved: boolean) => {
        if (!selectedAsset) return

        if (!approved && !adminNotes.trim()) {
            toast.error("Rejection requires notes", {
                description: "Please explain why the asset is being rejected."
            })
            return
        }

        setProcessingStatus(true)
        try {
            await adminPreliminaryReview(selectedAsset.id, approved, adminNotes)

            toast.success(approved ? "Asset Passed to Custodian" : "Asset Rejected", {
                description: approved
                    ? "Custodian has been notified for verification."
                    : "Asset returned to issuer for changes."
            })

            // Refresh list
            if (assetIdParam) {
                // If viewing specific asset, reload it to show new status
                const updated = await getAsset(assetIdParam)
                setSelectedAsset(updated)
            } else {
                // Remove from pending queue
                const remaining = assets.filter(a => a.id !== selectedAsset.id)
                setAssets(remaining)
                setSelectedAsset(remaining.length > 0 ? remaining[0] : null)
            }
        } catch (error) {
            console.error("Review failed:", error)
            toast.error("Failed to submit review")
        } finally {
            setProcessingStatus(false)
        }
    }

    const handleSaveTokenomics = async () => {
        if (!selectedAsset) return
        setProcessingStatus(true)
        try {
            // Calculate total supply
            let totalSupply = tokenomics.totalSupply
            if (tokenomics.hardCap && tokenomics.tokenPrice && parseFloat(tokenomics.tokenPrice) > 0) {
                totalSupply = (parseFloat(tokenomics.hardCap) / parseFloat(tokenomics.tokenPrice)).toString()
            }

            await updateTokenomics(selectedAsset.id, {
                token_name: tokenomics.tokenName,
                token_symbol: tokenomics.tokenSymbol,
                hard_cap: tokenomics.hardCap,
                soft_cap: tokenomics.softCap,
                token_price: tokenomics.tokenPrice,
                nav: tokenomics.nav,
                total_supply: totalSupply,
                decimals: parseInt(tokenomics.decimals),
            })

            toast.success("Tokenomics saved successfully")

            // Refresh asset
            const updated = await getAsset(selectedAsset.id.toString())
            setSelectedAsset(updated)
        } catch (error) {
            console.error("Failed to save tokenomics:", error)
            toast.error("Failed to save tokenomics")
        } finally {
            setProcessingStatus(false)
        }
    }

    const handleApprove = async () => {
        if (!selectedAsset) return

        setProcessingStatus(true)
        try {
            await adminApprove(selectedAsset.id)

            toast.success("Asset Approved", {
                description: "Documents uploaded to Arweave. Ready for deployment."
            })

            // Refresh
            const updated = await getAsset(selectedAsset.id.toString())
            setSelectedAsset(updated)
        } catch (error) {
            console.error("Approve failed:", error)
            toast.error("Failed to approve asset")
        } finally {
            setProcessingStatus(false)
        }
    }

    const validateTokenomics = () => {
        if (!tokenomics.tokenName || !tokenomics.tokenSymbol || !tokenomics.hardCap || !tokenomics.tokenPrice || !tokenomics.nav) {
            toast.error("Tokenomics Configuration Missing", {
                description: "Please configure all tokenomics fields before deploying."
            })
            // Switch to tokenomics tab
            const tabsElement = document.querySelector('[data-value="tokenomics"]') as HTMLElement
            if (tabsElement) {
                tabsElement.click()
            }
            return false
        }
        return true
    }

    const handleDeployClick = () => {
        if (validateTokenomics()) {
            setDeployModalOpen(true)
        }
    }

    const handleDeploy = async () => {
        if (!selectedAsset) return

        setProcessingStatus(true)
        try {
            const result = await adminDeploy(selectedAsset.id)

            toast.success("Asset Deployed Successfully", {
                description: result.token_address
                    ? `Deployed to ${result.token_address.substring(0, 10)}...`
                    : "Asset is now live on the blockchain."
            })
            setDeployModalOpen(false)

            // Refresh to get updated asset with token_address
            const updated = await getAsset(selectedAsset.id.toString())
            setSelectedAsset(updated)
        } catch (error) {
            console.error("Deploy failed:", error)
            toast.error("Failed to deploy asset")
        } finally {
            setProcessingStatus(false)
        }
    }

    if (loading) {
        return <div className="flex items-center justify-center h-full"><Loader2 className="h-8 w-8 animate-spin" /></div>
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6 h-[calc(100vh-4rem)] overflow-hidden flex flex-col">
            <div className="flex items-center justify-between space-y-2 shrink-0">
                <h2 className="text-3xl font-bold tracking-tight">Approvals & Review</h2>
            </div>

            <div className="flex h-full overflow-hidden pt-4 gap-6">
                {/* Asset List Sidebar */}
                <div className="w-80 shrink-0 border-r pr-6 overflow-y-auto h-full pb-20">
                    <div className="space-y-4">
                        <h3 className="font-semibold text-lg">All Assets</h3>
                        {assets.length === 0 ? (
                            <p className="text-sm text-muted-foreground">No assets in queue.</p>
                        ) : (
                            assets.map((asset) => (
                                <Card
                                    key={asset.id}
                                    className={`cursor-pointer transition-colors hover:bg-muted/50 ${selectedAsset?.id === asset.id ? 'border-primary bg-muted/50' : ''}`}
                                    onClick={() => {
                                        setSelectedAsset(asset)
                                        setTokenomics({
                                            tokenName: asset.tokenomics?.token_name || "",
                                            tokenSymbol: asset.tokenomics?.token_symbol || "",
                                            hardCap: asset.tokenomics?.hard_cap || "",
                                            softCap: asset.tokenomics?.soft_cap || "",
                                            tokenPrice: asset.tokenomics?.token_price || "",
                                            nav: asset.tokenomics?.nav || "",
                                            decimals: asset.tokenomics?.decimals ? asset.tokenomics.decimals.toString() : "18",
                                            totalSupply: asset.tokenomics?.total_supply || ""
                                        })
                                    }}
                                >
                                    <CardContent className="p-4">
                                        <div className="flex justify-between items-start mb-2">
                                            <Badge variant={
                                                asset.status === 'pending_admin' ? 'outline' :
                                                    asset.status === 'pending_custodian' ? 'secondary' :
                                                        asset.status === 'verified' ? 'default' : 'secondary'
                                            }>
                                                {asset.status.replace('_', ' ')}
                                            </Badge>
                                            <span className="text-xs text-muted-foreground">#{asset.id}</span>
                                        </div>
                                        <h4 className="font-medium truncate">{asset.name}</h4>
                                        <p className="text-xs text-muted-foreground mt-1 truncate">{asset.symbol}</p>
                                    </CardContent>
                                </Card>
                            ))
                        )}
                    </div>
                </div>

                {/* Main Review Area */}
                <div className="flex-1 h-full overflow-y-auto pb-20">
                    {selectedAsset ? (
                        <div className="space-y-6">
                            {/* Header */}
                            <div className="flex justify-between items-start">
                                <div>
                                    <h2 className="text-2xl font-bold">{selectedAsset.name}</h2>
                                    <p className="text-muted-foreground">
                                        {selectedAsset.symbol} • {selectedAsset.spv_name}
                                        {selectedAsset.location && ` • ${selectedAsset.location}`}
                                        {selectedAsset.asset_type && ` • ${selectedAsset.asset_type.replace('_', ' ')}`}
                                    </p>
                                </div>
                                <div className="text-right">
                                    <div className="text-2xl font-bold">${parseFloat(selectedAsset.tokenomics?.nav || '0').toLocaleString()}</div>
                                    <p className="text-sm text-muted-foreground">NAV</p>
                                </div>
                            </div>

                            <Separator />

                            <Tabs defaultValue="property" className="w-full">
                                <TabsList className="grid w-full grid-cols-7">
                                    <TabsTrigger value="property">Property</TabsTrigger>
                                    <TabsTrigger value="documents">Documents</TabsTrigger>
                                    <TabsTrigger value="operations">Operations</TabsTrigger>
                                    <TabsTrigger value="legal">Legal</TabsTrigger>
                                    <TabsTrigger value="financials">Financials</TabsTrigger>
                                    <TabsTrigger value="tokenomics">Tokenomics</TabsTrigger>
                                    <TabsTrigger value="settlement">Settlement & Payouts</TabsTrigger>
                                </TabsList>


                                <TabsContent value="documents" className="space-y-4 mt-4">
                                    <div className="grid grid-cols-1 gap-4">
                                        <Card>
                                            <CardHeader><CardTitle className="text-base">Document Review</CardTitle></CardHeader>
                                            <CardContent className="space-y-6">
                                                {/* Helper function to render document list */}
                                                {(() => {
                                                    const docs = selectedAsset.documents || []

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
                                                                        const hash = selectedAsset.document_hashes
                                                                            ? selectedAsset.document_hashes[filename]
                                                                            : null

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
                                                                                    <Button
                                                                                        variant="ghost"
                                                                                        size="icon"
                                                                                        className="h-8 w-8"
                                                                                        onClick={() => handleDocumentClick(docUrl)}
                                                                                    >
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

                                <TabsContent value="property" className="space-y-4 mt-4">
                                    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{selectedAsset.sqft?.toLocaleString() || 'N/A'}</div><p className="text-xs text-muted-foreground">Sqft</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{selectedAsset.beds || 'N/A'}</div><p className="text-xs text-muted-foreground">Beds</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{selectedAsset.baths || 'N/A'}</div><p className="text-xs text-muted-foreground">Baths</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{selectedAsset.year_built || 'N/A'}</div><p className="text-xs text-muted-foreground">Year Built</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">{selectedAsset.lot_size?.toLocaleString() || 'N/A'}</div><p className="text-xs text-muted-foreground">Lot Size (sqft)</p></CardContent></Card>
                                    </div>
                                    <Card>
                                        <CardHeader><CardTitle className="text-base">Description</CardTitle></CardHeader>
                                        <CardContent>
                                            <p className="text-sm text-muted-foreground whitespace-pre-wrap">{selectedAsset.description}</p>
                                        </CardContent>
                                    </Card>

                                    {selectedAsset.images && selectedAsset.images.length > 0 && (
                                        <Card>
                                            <CardHeader><CardTitle className="text-base">Property Images</CardTitle></CardHeader>
                                            <CardContent>
                                                <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                                                    {selectedAsset.images.map((img, i) => {
                                                        const imageUrl = img.startsWith('http') ? img : `${API_BASE_URL}${img.startsWith('/') ? '' : '/'}${img}`
                                                        return (
                                                            <div key={i} className="group relative aspect-video bg-muted rounded-lg overflow-hidden border cursor-pointer" onClick={() => setPreviewImage(imageUrl)}>
                                                                {/* eslint-disable-next-line @next/next/no-img-element */}
                                                                <img src={imageUrl} alt="Asset" className="object-cover w-full h-full transition-transform group-hover:scale-105" />
                                                                <div className="absolute inset-0 bg-black/0 group-hover:bg-black/20 transition-colors flex items-center justify-center opacity-0 group-hover:opacity-100">
                                                                    <ExternalLink className="text-white h-6 w-6 drop-shadow-md" />
                                                                </div>
                                                            </div>
                                                        )
                                                    })}
                                                </div>
                                            </CardContent>
                                        </Card>
                                    )}
                                </TabsContent>

                                <TabsContent value="operations" className="space-y-4 mt-4">
                                    <div className="grid grid-cols-2 gap-4">
                                        <Card>
                                            <CardHeader><CardTitle className="text-base">Occupancy</CardTitle></CardHeader>
                                            <CardContent>
                                                <div className="text-2xl font-bold">{selectedAsset.occupancy_rate || 'N/A'}</div>
                                                <p className="text-xs text-muted-foreground">Occupancy Rate</p>
                                            </CardContent>
                                        </Card>
                                        <Card>
                                            <CardHeader><CardTitle className="text-base">Management</CardTitle></CardHeader>
                                            <CardContent>
                                                <div className="text-lg font-medium">{selectedAsset.property_manager || 'N/A'}</div>
                                                <p className="text-xs text-muted-foreground">Property Manager</p>
                                            </CardContent>
                                        </Card>
                                    </div>
                                    <Card>
                                        <CardHeader><CardTitle className="text-base">Tenant Profile</CardTitle></CardHeader>
                                        <CardContent>
                                            <p className="text-sm text-muted-foreground whitespace-pre-wrap">{selectedAsset.tenant_profile || 'No tenant profile provided.'}</p>
                                        </CardContent>
                                    </Card>
                                </TabsContent>

                                <TabsContent value="legal" className="space-y-4 mt-4">
                                    <div className="grid grid-cols-2 gap-4">
                                        <Card>
                                            <CardHeader><CardTitle className="text-base">SPV Details</CardTitle></CardHeader>
                                            <CardContent className="space-y-2">
                                                <div><Label>Name</Label><div className="font-medium">{selectedAsset.spv_name}</div></div>
                                                <div><Label>Reg No</Label><div className="font-medium">{selectedAsset.spv_reg_no}</div></div>
                                            </CardContent>
                                        </Card>

                                        {(selectedAsset.status === 'verified' || selectedAsset.status === 'approved' || selectedAsset.status === 'deployed') && (
                                            <Card className="border-purple-200 bg-purple-50/50 dark:bg-purple-950/20 dark:border-purple-900">
                                                <CardHeader>
                                                    <CardTitle className="flex items-center gap-2 text-base">
                                                        <ShieldAlert className="h-4 w-4 text-purple-600" />
                                                        Custodian Attestation
                                                    </CardTitle>
                                                </CardHeader>
                                                <CardContent className="space-y-3">
                                                    <div className="text-sm">
                                                        <span className="font-semibold">Verified At:</span> {selectedAsset.verified_at ? new Date(selectedAsset.verified_at).toLocaleString() : 'N/A'}
                                                    </div>
                                                    {selectedAsset.custodian_notes && (
                                                        <div className="text-sm bg-background/50 p-2 rounded">
                                                            <span className="font-semibold block mb-1">Notes:</span>
                                                            {selectedAsset.custodian_notes}
                                                        </div>
                                                    )}
                                                    {selectedAsset.attestation_url && (
                                                        <Button variant="outline" size="sm" className="w-full" onClick={() => handleDocumentClick(selectedAsset.attestation_url!)}>
                                                            <FileText className="h-4 w-4 mr-2" />
                                                            View Attestation PDF
                                                        </Button>
                                                    )}
                                                </CardContent>
                                            </Card>
                                        )}
                                    </div>
                                </TabsContent>

                                <TabsContent value="financials" className="space-y-4 mt-4">
                                    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold text-green-600">{selectedAsset.projected_apy ? `${selectedAsset.projected_apy}%` : 'N/A'}</div><p className="text-xs text-muted-foreground">Projected APY</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${selectedAsset.purchase_price?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Purchase Price</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${selectedAsset.renovation_reserve?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Renovation Reserve</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${selectedAsset.operating_reserve?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Operating Reserve</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${selectedAsset.annual_rent?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Annual Rent</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${selectedAsset.annual_expenses?.toLocaleString() || '0'}</div><p className="text-xs text-muted-foreground">Annual Expenses</p></CardContent></Card>
                                        <Card><CardContent className="pt-6"><div className="text-xl font-bold">${(selectedAsset.annual_rent && selectedAsset.annual_expenses ? (selectedAsset.annual_rent - selectedAsset.annual_expenses) : 0).toLocaleString()}</div><p className="text-xs text-muted-foreground">NOI</p></CardContent></Card>
                                    </div>
                                </TabsContent>

                                <TabsContent value="tokenomics" className="space-y-4 mt-4">
                                    <Card>
                                        <CardHeader>
                                            <CardTitle className="text-base">Tokenomics Configuration</CardTitle>
                                            <CardDescription>Set the financial parameters for this asset</CardDescription>
                                        </CardHeader>
                                        <CardContent className="space-y-4">
                                            <div className="grid grid-cols-2 gap-4">
                                                <div className="space-y-2">
                                                    <Label>Token Symbol</Label>
                                                    <Input
                                                        value={tokenomics.tokenSymbol}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, tokenSymbol: e.target.value })}
                                                        placeholder="e.g. MIA-APT-01"
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>Token Name</Label>
                                                    <Input
                                                        value={tokenomics.tokenName}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, tokenName: e.target.value })}
                                                        placeholder="e.g. Miami Luxury Apt Unit 101"
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>Hard Cap ($)</Label>
                                                    <Input
                                                        type="number"
                                                        value={tokenomics.hardCap}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, hardCap: e.target.value })}
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>Soft Cap ($)</Label>
                                                    <Input
                                                        type="number"
                                                        value={tokenomics.softCap}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, softCap: e.target.value })}
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>Token Price ($)</Label>
                                                    <Input
                                                        type="number"
                                                        step="0.01"
                                                        value={tokenomics.tokenPrice}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, tokenPrice: e.target.value })}
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>NAV ($)</Label>
                                                    <Input
                                                        type="number"
                                                        step="0.01"
                                                        value={tokenomics.nav}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, nav: e.target.value })}
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>Decimals</Label>
                                                    <Input
                                                        type="number"
                                                        value={tokenomics.decimals}
                                                        onChange={(e) => setTokenomics({ ...tokenomics, decimals: e.target.value })}
                                                        placeholder="18"
                                                    />
                                                </div>
                                                <div className="space-y-2">
                                                    <Label>Total Supply</Label>
                                                    <Input
                                                        type="number"
                                                        value={tokenomics.hardCap && tokenomics.tokenPrice && parseFloat(tokenomics.tokenPrice) > 0
                                                            ? Math.floor(parseFloat(tokenomics.hardCap) / parseFloat(tokenomics.tokenPrice)).toString()
                                                            : tokenomics.totalSupply}
                                                        disabled
                                                        className="bg-muted"
                                                    />
                                                </div>
                                            </div>
                                            <div className="pt-4 border-t">
                                                <div className="flex justify-end items-center">
                                                    <Button onClick={handleSaveTokenomics} disabled={processingStatus}>
                                                        {processingStatus ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : <Save className="h-4 w-4 mr-2" />}
                                                        Save Tokenomics
                                                    </Button>
                                                </div>
                                            </div>
                                        </CardContent>
                                    </Card>
                                </TabsContent>

                                <TabsContent value="settlement" className="space-y-6 mt-4">
                                    <div className="space-y-4">
                                        <h3 className="text-lg font-medium">Budgets</h3>
                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                            {budgets.length === 0 ? (
                                                <p className="text-sm text-muted-foreground col-span-2">No budgets defined.</p>
                                            ) : (
                                                budgets.map(budget => {
                                                    const used = expenseRequests
                                                        .filter(r => r.budget_id === budget.id && r.status !== 'REJECTED')
                                                        .reduce((sum, r) => sum + r.amount, 0)
                                                    const remaining = budget.total_amount - used
                                                    const percentUsed = (used / budget.total_amount) * 100

                                                    return (
                                                        <Card key={budget.id}>
                                                            <CardHeader className="pb-2">
                                                                <div className="flex justify-between items-start">
                                                                    <CardTitle className="text-base font-medium">{budget.item_name}</CardTitle>
                                                                </div>
                                                            </CardHeader>
                                                            <CardContent>
                                                                <div className="space-y-2">
                                                                    <div className="flex justify-between text-sm">
                                                                        <span className="text-muted-foreground">Total Budget:</span>
                                                                        <span className="font-medium">${budget.total_amount.toLocaleString()}</span>
                                                                    </div>
                                                                    <div className="flex justify-between text-sm">
                                                                        <span className="text-muted-foreground">Used:</span>
                                                                        <span className="font-medium">${used.toLocaleString()}</span>
                                                                    </div>
                                                                    <div className="flex justify-between text-sm">
                                                                        <span className="text-muted-foreground">Remaining:</span>
                                                                        <span className="font-medium text-green-600">${remaining.toLocaleString()}</span>
                                                                    </div>
                                                                    <div className="h-2 w-full bg-secondary rounded-full overflow-hidden mt-2">
                                                                        <div
                                                                            className="h-full bg-primary transition-all"
                                                                            style={{ width: `${Math.min(percentUsed, 100)}%` }}
                                                                        />
                                                                    </div>
                                                                </div>
                                                            </CardContent>
                                                        </Card>
                                                    )
                                                })
                                            )}
                                        </div>
                                    </div>

                                    <Separator />

                                    <div className="space-y-4">
                                        <h3 className="text-lg font-medium">Vendors</h3>
                                        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                                            {vendors.length === 0 ? (
                                                <p className="text-sm text-muted-foreground col-span-3">No vendors added.</p>
                                            ) : (
                                                vendors.map(vendor => (
                                                    <Card key={vendor.id}>
                                                        <CardContent className="pt-6">
                                                            <div className="font-medium">{vendor.name}</div>
                                                            <div className="text-xs text-muted-foreground mt-2">
                                                                {vendor.bank_name} ••••{vendor.account_number.slice(-4)}
                                                            </div>
                                                        </CardContent>
                                                    </Card>
                                                ))
                                            )}
                                        </div>
                                    </div>

                                    <Separator />

                                    <div className="space-y-4">
                                        <h3 className="text-lg font-medium">Expense Requests History</h3>
                                        <div className="space-y-2">
                                            {expenseRequests.length === 0 ? (
                                                <p className="text-sm text-muted-foreground">No expense requests.</p>
                                            ) : (
                                                expenseRequests.map(req => (
                                                    <div key={req.id} className="flex items-center justify-between p-4 border rounded-lg bg-card">
                                                        <div>
                                                            <div className="flex items-center gap-2">
                                                                <p className="font-medium">{req.purpose}</p>
                                                                <Badge variant={
                                                                    req.status === 'APPROVED' ? 'default' :
                                                                        req.status === 'REJECTED' ? 'destructive' :
                                                                            'secondary'
                                                                }>
                                                                    {req.status}
                                                                </Badge>
                                                            </div>
                                                            <p className="text-sm text-muted-foreground mt-1">
                                                                {req.vendor_name} • {new Date(req.created_at).toLocaleDateString()}
                                                            </p>
                                                        </div>
                                                        <div className="text-right">
                                                            <div className="font-bold">${req.amount.toLocaleString()}</div>
                                                        </div>
                                                    </div>
                                                ))
                                            )}
                                        </div>
                                    </div>
                                </TabsContent>
                            </Tabs>

                            {/* Custodian Attestation (Prominent for Verified Assets) */}
                            {(selectedAsset.status === 'verified' || selectedAsset.status === 'approved' || selectedAsset.status === 'deployed') && (
                                <Card className="border-purple-200 bg-purple-50/50 dark:bg-purple-950/20 dark:border-purple-900">
                                    <CardHeader>
                                        <CardTitle className="flex items-center gap-2 text-base">
                                            <ShieldAlert className="h-4 w-4 text-purple-600" />
                                            Custodian Attestation
                                        </CardTitle>
                                    </CardHeader>
                                    <CardContent className="space-y-3">
                                        <div className="text-sm">
                                            <span className="font-semibold">Verified At:</span> {selectedAsset.verified_at ? new Date(selectedAsset.verified_at).toLocaleString() : 'N/A'}
                                        </div>
                                        {selectedAsset.custodian_notes && (
                                            <div className="text-sm bg-background/50 p-2 rounded">
                                                <span className="font-semibold block mb-1">Notes:</span>
                                                {selectedAsset.custodian_notes}
                                            </div>
                                        )}
                                        {selectedAsset.attestation_url && (
                                            <Button variant="outline" size="sm" className="w-full" onClick={() => handleDocumentClick(selectedAsset.attestation_url!)}>
                                                <FileText className="h-4 w-4 mr-2" />
                                                View Attestation PDF
                                            </Button>
                                        )}
                                    </CardContent>
                                </Card>
                            )}

                            {/* Action Area */}
                            <Card className="border-t-4 border-t-primary">
                                <CardHeader>
                                    <CardTitle>Review Decision</CardTitle>
                                    <CardDescription>
                                        Current Status: <Badge variant="outline" className="ml-2">{selectedAsset.status}</Badge>
                                    </CardDescription>
                                </CardHeader>
                                <CardContent className="space-y-4">
                                    {(selectedAsset.status === 'pending_admin' || selectedAsset.status === 'pending') && (
                                        <div className="space-y-2">
                                            <Label htmlFor="admin-notes">Admin Notes</Label>
                                            <Textarea
                                                id="admin-notes"
                                                placeholder="Enter notes..."
                                                value={adminNotes}
                                                onChange={(e) => setAdminNotes(e.target.value)}
                                            />
                                        </div>
                                    )}
                                </CardContent>
                                <CardFooter className="flex flex-col gap-3 pt-2">
                                    {(selectedAsset.status === "pending_admin" || selectedAsset.status === "pending") ? (
                                        <div className="grid grid-cols-2 gap-3 w-full">
                                            <Button
                                                variant="destructive"
                                                onClick={() => handlePreliminaryReview(false)}
                                                disabled={processingStatus}
                                            >
                                                {processingStatus ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <XCircle className="h-4 w-4 mr-2" />}
                                                Reject (Format/Spam)
                                            </Button>
                                            <Button
                                                className="bg-blue-600 hover:bg-blue-700"
                                                onClick={() => handlePreliminaryReview(true)}
                                                disabled={processingStatus}
                                            >
                                                {processingStatus ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <CheckCircle2 className="h-4 w-4 mr-2" />}
                                                Pass to Custodian
                                            </Button>
                                        </div>
                                    ) :
                                        selectedAsset.status === "pending_custodian" ? (
                                            <div className="w-full bg-blue-50 dark:bg-blue-900/20 p-4 rounded-lg flex items-center justify-center gap-2 text-blue-700 dark:text-blue-300">
                                                <Clock className="h-5 w-5" />
                                                <span className="font-medium">Waiting for Custodian Verification</span>
                                            </div>
                                        ) :
                                            selectedAsset.status === "verified" ? (
                                                <Button
                                                    className="w-full bg-purple-600 hover:bg-purple-700"
                                                    onClick={handleApprove}
                                                    disabled={processingStatus}
                                                >
                                                    {processingStatus ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <CheckCircle2 className="h-4 w-4 mr-2" />}
                                                    Approve (Upload Docs to Arweave)
                                                </Button>
                                            ) :
                                                selectedAsset.status === "approved" ? (
                                                    <AlertDialog open={deployModalOpen} onOpenChange={setDeployModalOpen}>
                                                        <Button
                                                            className="w-full bg-green-600 hover:bg-green-700"
                                                            disabled={processingStatus}
                                                            onClick={handleDeployClick}
                                                        >
                                                            {processingStatus ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <Coins className="h-4 w-4 mr-2" />}
                                                            Deploy to Blockchain
                                                        </Button>
                                                        <AlertDialogContent>
                                                            <AlertDialogHeader>
                                                                <AlertDialogTitle>Deploy Asset to Blockchain?</AlertDialogTitle>
                                                                <AlertDialogDescription asChild>
                                                                    <div className="space-y-2">
                                                                        <p>This will execute the following steps:</p>
                                                                        <ul className="list-disc list-inside text-sm space-y-1 pl-2">
                                                                            <li>Deploy token contract</li>
                                                                            <li>Setup compliance module</li>
                                                                            <li>Anchor documents on-chain</li>
                                                                            <li>Assign admin roles</li>
                                                                        </ul>
                                                                        <p className="font-semibold mt-4">This action cannot be undone.</p>
                                                                    </div>
                                                                </AlertDialogDescription>
                                                            </AlertDialogHeader>
                                                            <AlertDialogFooter>
                                                                <AlertDialogCancel disabled={processingStatus}>Cancel</AlertDialogCancel>
                                                                <AlertDialogAction
                                                                    onClick={handleDeploy}
                                                                    disabled={processingStatus}
                                                                    className="bg-green-600 hover:bg-green-700"
                                                                >
                                                                    {processingStatus ? (
                                                                        <>
                                                                            <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                                                                            Deploying...
                                                                        </>
                                                                    ) : (
                                                                        "Confirm Deploy"
                                                                    )}
                                                                </AlertDialogAction>
                                                            </AlertDialogFooter>
                                                        </AlertDialogContent>
                                                    </AlertDialog>
                                                ) :
                                                    selectedAsset.status === "deployed" ? (
                                                        <div className="w-full space-y-2">
                                                            <div className="w-full bg-green-50 dark:bg-green-900/20 p-4 rounded-lg flex items-center justify-center gap-2 text-green-700 dark:text-green-300">
                                                                <CheckCircle2 className="h-5 w-5" />
                                                                <span className="font-medium">Asset Deployed On-Chain</span>
                                                            </div>
                                                            {selectedAsset.token_address && (
                                                                <div className="flex items-center gap-2 p-3 bg-muted rounded-lg">
                                                                    <span className="text-sm text-muted-foreground">Contract:</span>
                                                                    <code className="text-xs font-mono bg-background px-2 py-1 rounded flex-1">
                                                                        {selectedAsset.token_address}
                                                                    </code>
                                                                    <Button
                                                                        size="sm"
                                                                        variant="ghost"
                                                                        onClick={() => navigator.clipboard.writeText(selectedAsset.token_address!)}
                                                                    >
                                                                        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2" /><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2" /></svg>
                                                                    </Button>
                                                                </div>
                                                            )}
                                                        </div>
                                                    ) :
                                                        selectedAsset.status === "rejected" ? (
                                                            <div className="w-full bg-red-50 dark:bg-red-900/20 p-4 rounded-lg flex items-center justify-center gap-2 text-red-700 dark:text-red-300">
                                                                <XCircle className="h-5 w-5" />
                                                                <span className="font-medium">Asset Rejected</span>
                                                            </div>
                                                        ) : null
                                    }
                                </CardFooter>
                            </Card>
                        </div>
                    ) : (
                        <div className="flex flex-col items-center justify-center h-full text-muted-foreground">
                            <CheckCircle2 className="h-16 w-16 mb-4 opacity-50" />
                            <p className="text-lg font-medium">Select an asset to review</p>
                        </div>
                    )}
                </div>
            </div>

            <ImagePreviewDialog
                open={!!previewImage}
                onOpenChange={(open) => !open && setPreviewImage(null)}
                imageUrl={previewImage || ""}
            />
        </div >
    )
}

export default function ReviewCenterPage() {
    return (
        <Suspense fallback={<div className="flex items-center justify-center h-full"><Loader2 className="h-8 w-8 animate-spin" /></div>}>
            <ReviewCenterContent />
        </Suspense>
    )
}
