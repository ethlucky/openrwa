"use client"

import { useState, useEffect } from "react"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { ArrowLeft, Loader2, AlertCircle, Save, X, FileText, Eye, ExternalLink } from "lucide-react"
import { Asset, getAssetById, updateAsset, getPresignedURL } from "@/lib/api"
import { FileUpload } from "@/components/file-upload"
import { ImagePreviewDialog } from "@/components/image-preview-dialog"
import { toast } from "sonner"

export default function EditAssetPage() {
    const router = useRouter()
    const params = useParams()
    const assetId = params.id as string

    const [asset, setAsset] = useState<Asset | null>(null)
    const [loading, setLoading] = useState(true)
    const [submitting, setSubmitting] = useState(false)
    const [previewImage, setPreviewImage] = useState<string | null>(null)

    // Form state
    const [formData, setFormData] = useState({
        name: "",
        description: "",
        location: "",
        assetType: "real_estate",
        spv_name: "",
        spv_reg_no: "",
        images: [] as string[],
        documents: [] as string[],
        // Property Specs
        sqft: "",
        beds: "",
        baths: "",
        yearBuilt: "",
        lotSize: "",
        // Operations
        occupancyRate: "",
        tenantProfile: "",
        propertyManager: "",
        // Financials
        purchasePrice: "",
        renovationReserve: "",
        operatingReserve: "",
        annualRent: "",
        annualExpenses: "",
        projectedAPY: "",
        // Tokenomics
        total_supply: "",
        nav: "",
        hard_cap: "",
        soft_cap: "",
        token_price: "",
        decimals: 18,
        token_name: "",
        token_symbol: "",
    })

    const [documentHashes, setDocumentHashes] = useState<Record<string, string>>({})

    useEffect(() => {
        const fetchAsset = async () => {
            try {
                const data = await getAssetById(parseInt(assetId))
                setAsset(data)
                // Populate form with existing data
                setFormData({
                    name: data.name || "",
                    description: data.description || "",
                    location: data.location || "",
                    assetType: data.asset_type || "real_estate",
                    spv_name: data.spv_name || "",
                    spv_reg_no: data.spv_reg_no || "",
                    images: data.images || [],
                    documents: data.documents || [],
                    // Property Specs
                    sqft: data.sqft ? data.sqft.toString() : "",
                    beds: data.beds ? data.beds.toString() : "",
                    baths: data.baths ? data.baths.toString() : "",
                    yearBuilt: data.year_built ? data.year_built.toString() : "",
                    lotSize: data.lot_size ? data.lot_size.toString() : "",
                    // Operations
                    occupancyRate: data.occupancy_rate || "",
                    tenantProfile: data.tenant_profile || "",
                    propertyManager: data.property_manager || "",
                    // Financials
                    purchasePrice: data.purchase_price ? data.purchase_price.toString() : "",
                    renovationReserve: data.renovation_reserve ? data.renovation_reserve.toString() : "",
                    operatingReserve: data.operating_reserve ? data.operating_reserve.toString() : "",
                    annualRent: data.annual_rent ? data.annual_rent.toString() : "",
                    annualExpenses: data.annual_expenses ? data.annual_expenses.toString() : "",
                    projectedAPY: data.projected_apy ? data.projected_apy.toString() : "",
                    // Tokenomics
                    total_supply: data.tokenomics?.total_supply || "",
                    nav: data.tokenomics?.nav || "",
                    hard_cap: data.tokenomics?.hard_cap || "",
                    soft_cap: data.tokenomics?.soft_cap || "",
                    token_price: data.tokenomics?.token_price || "",
                    decimals: data.tokenomics?.decimals || 18,
                    token_name: data.tokenomics?.token_name || "",
                    token_symbol: data.tokenomics?.token_symbol || "",
                })
                // Parse existing document hashes if available
                if (data.document_hashes) {
                    try {
                        const hashes = typeof data.document_hashes === 'string'
                            ? JSON.parse(data.document_hashes)
                            : data.document_hashes
                        setDocumentHashes(hashes)
                    } catch (e) {
                        console.error("Failed to parse document hashes:", e)
                    }
                }
            } catch (error) {
                console.error("Failed to fetch asset:", error)
                toast.error("Failed to load asset details")
                router.push("/issuer/assets")
            } finally {
                setLoading(false)
            }
        }
        fetchAsset()
    }, [assetId, router])

    const handleInputChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
        const { name, value } = e.target
        setFormData(prev => ({ ...prev, [name]: value }))
    }

    const getFilenameFromUrl = (url: string) => {
        if (!url) return ""
        try {
            // Check if it has a filename query param
            if (url.includes('?filename=')) {
                return decodeURIComponent(url.split('?filename=')[1])
            }
            // Fallback to path parsing
            const urlObj = new URL(url, "http://dummy.com") // Handle relative URLs
            return urlObj.pathname.split('/').pop() || ""
        } catch (_) {
            return url.split('/').pop() || ""
        }
    }

    const removeFile = (url: string, type: 'images' | 'documents') => {
        setFormData(prev => ({
            ...prev,
            [type]: prev[type].filter(f => f !== url)
        }))
        // Remove hash for this file
        const filename = getFilenameFromUrl(url)
        if (filename) {
            setDocumentHashes(prev => {
                const newHashes = { ...prev }
                delete newHashes[filename]
                return newHashes
            })
        }
    }

    const handleViewDocument = async (url: string) => {
        try {
            // Strip query params for presigned URL check/generation
            const cleanUrl = url.split('?')[0]

            // Check if it's from sensitive bucket (needs presigned URL)
            if (cleanUrl.includes('/sensitive/')) {
                const presignedUrl = await getPresignedURL(cleanUrl)
                window.open(presignedUrl, '_blank')
            } else {
                window.open(url, '_blank')
            }
        } catch (error) {
            console.error("Failed to open document:", error)
            toast.error("Failed to open document")
        }
    }

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setSubmitting(true)
        try {
            // Create payload excluding tokenomics fields
            const {
                total_supply, nav, hard_cap, soft_cap, token_price,
                decimals, token_name, token_symbol,
                ...payload
            } = formData

            await updateAsset(parseInt(assetId), {
                ...payload,
                // Property Specs
                sqft: formData.sqft ? parseInt(formData.sqft) : undefined,
                beds: formData.beds ? parseInt(formData.beds) : undefined,
                baths: formData.baths ? parseInt(formData.baths) : undefined,
                yearBuilt: formData.yearBuilt ? parseInt(formData.yearBuilt) : undefined,
                lotSize: formData.lotSize ? parseInt(formData.lotSize) : undefined,
                // Operations
                occupancyRate: formData.occupancyRate,
                tenantProfile: formData.tenantProfile,
                propertyManager: formData.propertyManager,
                // Financials
                purchasePrice: formData.purchasePrice ? parseFloat(formData.purchasePrice) : undefined,
                renovationReserve: formData.renovationReserve ? parseFloat(formData.renovationReserve) : undefined,
                operatingReserve: formData.operatingReserve ? parseFloat(formData.operatingReserve) : undefined,
                annualRent: formData.annualRent ? parseFloat(formData.annualRent) : undefined,
                annualExpenses: formData.annualExpenses ? parseFloat(formData.annualExpenses) : undefined,
                projectedAPY: formData.projectedAPY ? parseFloat(formData.projectedAPY) : undefined,
                documentHashes
            })
            toast.success("Asset updated and resubmitted successfully")
            setTimeout(() => {
                router.push("/issuer/assets")
            }, 1000)
        } catch (error: any) {
            console.error("Failed to update asset:", error)
            toast.error("Failed to update asset")
        } finally {
            setSubmitting(false)
        }
    }

    if (loading) {
        return (
            <div className="flex-1 flex items-center justify-center p-8">
                <Loader2 className="h-8 w-8 animate-spin" />
            </div>
        )
    }

    if (!asset) {
        return null
    }

    return (
        <div className="flex-1 space-y-6 p-8 pt-6">
            <div className="flex items-center gap-4">
                <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => router.push("/issuer/assets")}
                >
                    <ArrowLeft className="h-4 w-4" />
                </Button>
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Edit & Resubmit Asset</h2>
                    <p className="text-muted-foreground">Make required changes and resubmit for review</p>
                </div>
            </div>

            {asset.admin_notes && (
                <Alert variant={asset.status === "rejected" ? "destructive" : "default"}>
                    <AlertCircle className="h-4 w-4" />
                    <AlertDescription>
                        <strong>
                            {asset.status === "rejected" ? "Rejection Reason:" : "Required Changes:"}
                        </strong>
                        <p className="mt-2 whitespace-pre-wrap">{asset.admin_notes}</p>
                    </AlertDescription>
                </Alert>
            )}

            <form onSubmit={handleSubmit}>
                <div className="grid gap-6">
                    {/* Basic Information */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Basic Information</CardTitle>
                            <CardDescription>Update the basic details of your asset</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <Label htmlFor="name">Asset Name</Label>
                                    <Input
                                        id="name"
                                        name="name"
                                        value={formData.name}
                                        onChange={handleInputChange}
                                        required
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="location">Location</Label>
                                    <Input
                                        id="location"
                                        name="location"
                                        value={formData.location}
                                        onChange={handleInputChange}
                                        placeholder="City, Country"
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="assetType">Asset Type</Label>
                                    <select
                                        id="assetType"
                                        name="assetType"
                                        className="flex h-10 w-full items-center justify-between rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                                        value={formData.assetType}
                                        onChange={(e) => setFormData(prev => ({ ...prev, assetType: e.target.value }))}
                                    >
                                        <option value="real_estate">Real Estate</option>
                                        <option value="infrastructure">Infrastructure</option>
                                        <option value="art">Art</option>
                                        <option value="commodities">Commodities</option>
                                    </select>
                                </div>

                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="description">Description</Label>
                                <Textarea
                                    id="description"
                                    name="description"
                                    value={formData.description}
                                    onChange={handleInputChange}
                                    rows={4}
                                    required
                                />
                            </div>

                            {/* Images Section */}
                            <div className="space-y-2">
                                <Label>Property Images (Max 5)</Label>
                                <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                                    {/* Existing Images */}
                                    {formData.images.map((url, index) => (
                                        <div key={index} className="relative group aspect-video bg-muted rounded-lg overflow-hidden border">
                                            <img
                                                src={url}
                                                alt={`Asset ${index + 1}`}
                                                className="w-full h-full object-cover transition-transform group-hover:scale-105"
                                                onClick={() => setPreviewImage(url)}
                                            />
                                            <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-2">
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon"
                                                    className="text-white hover:text-white hover:bg-white/20"
                                                    onClick={() => setPreviewImage(url)}
                                                >
                                                    <Eye className="h-5 w-5" />
                                                </Button>
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon"
                                                    className="text-white hover:text-red-400 hover:bg-white/20"
                                                    onClick={(e) => {
                                                        e.stopPropagation()
                                                        removeFile(url, 'images')
                                                    }}
                                                >
                                                    <X className="h-5 w-5" />
                                                </Button>
                                            </div>
                                        </div>
                                    ))}

                                    {/* Upload Button (if less than 5 images) */}
                                    {formData.images.length < 5 && (
                                        <div className="aspect-video">
                                            <FileUpload
                                                category="marketing"
                                                accept="image/*"
                                                label="Upload Image"
                                                multiple={true}
                                                onUploadComplete={(url, filename, hash) => {
                                                    if (formData.images.length >= 5) {
                                                        toast.error("Maximum 5 images allowed")
                                                        return
                                                    }
                                                    setFormData(prev => {
                                                        if (prev.images.length >= 5) return prev
                                                        return {
                                                            ...prev,
                                                            images: [...prev.images, url]
                                                        }
                                                    })
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                    toast.success("Image uploaded successfully")
                                                }}
                                            />
                                        </div>
                                    )}
                                </div>
                                <p className="text-xs text-muted-foreground mt-2">
                                    Supported formats: JPG, PNG. Max size: 10MB per image.
                                </p>
                            </div>
                        </CardContent>
                    </Card>

                    {/* Tokenomics Configuration */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Tokenomics Configuration</CardTitle>
                            <CardDescription>Define the token parameters for your asset</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div className="grid gap-2">
                                    <Label htmlFor="token_name">Token Name</Label>
                                    <Input
                                        id="token_name"
                                        value={formData.token_name}
                                        onChange={(e) => setFormData({ ...formData, token_name: e.target.value })}
                                        placeholder="e.g. Luxury Apartment Token"
                                        disabled
                                    />
                                </div>
                                <div className="grid gap-2">
                                    <Label htmlFor="token_symbol">Token Symbol</Label>
                                    <Input
                                        id="token_symbol"
                                        value={formData.token_symbol}
                                        onChange={(e) => setFormData({ ...formData, token_symbol: e.target.value })}
                                        placeholder="e.g. LAT"
                                        disabled
                                    />
                                </div>
                            </div>
                            <div className="grid grid-cols-2 gap-4">
                                <div className="grid gap-2">
                                    <Label htmlFor="total_supply">Total Supply</Label>
                                    <Input
                                        id="total_supply"
                                        type="number"
                                        value={formData.total_supply}
                                        onChange={(e) => setFormData({ ...formData, total_supply: e.target.value })}
                                        placeholder="1000000"
                                        disabled
                                    />
                                </div>
                                <div className="grid gap-2">
                                    <Label htmlFor="decimals">Decimals</Label>
                                    <Input
                                        id="decimals"
                                        type="number"
                                        value={formData.decimals}
                                        onChange={(e) => setFormData({ ...formData, decimals: parseInt(e.target.value) || 18 })}
                                        placeholder="18"
                                        disabled
                                    />
                                </div>
                            </div>
                            <div className="grid grid-cols-2 gap-4">
                                <div className="grid gap-2">
                                    <Label htmlFor="token_price">Token Price ($)</Label>
                                    <Input
                                        id="token_price"
                                        type="number"
                                        step="0.01"
                                        value={formData.token_price}
                                        onChange={(e) => setFormData({ ...formData, token_price: e.target.value })}
                                        placeholder="1.00"
                                        disabled
                                    />
                                </div>
                                <div className="grid gap-2">
                                    <Label htmlFor="nav">NAV ($)</Label>
                                    <Input
                                        id="nav"
                                        type="number"
                                        step="0.01"
                                        value={formData.nav}
                                        onChange={(e) => setFormData({ ...formData, nav: e.target.value })}
                                        placeholder="1.00"
                                        disabled
                                    />
                                </div>
                            </div>
                            <div className="grid grid-cols-2 gap-4">
                                <div className="grid gap-2">
                                    <Label htmlFor="hard_cap">Hard Cap ($)</Label>
                                    <Input
                                        id="hard_cap"
                                        type="number"
                                        step="0.01"
                                        value={formData.hard_cap}
                                        onChange={(e) => setFormData({ ...formData, hard_cap: e.target.value })}
                                        placeholder="1000000"
                                        disabled
                                    />
                                </div>
                                <div className="grid gap-2">
                                    <Label htmlFor="soft_cap">Soft Cap ($)</Label>
                                    <Input
                                        id="soft_cap"
                                        type="number"
                                        step="0.01"
                                        value={formData.soft_cap}
                                        onChange={(e) => setFormData({ ...formData, soft_cap: e.target.value })}
                                        placeholder="500000"
                                        disabled
                                    />
                                </div>
                            </div>
                        </CardContent>
                    </Card>
                    {/* Property Details */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Property Details</CardTitle>
                            <CardDescription>Physical attributes of the asset</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                                <div className="space-y-2">
                                    <Label htmlFor="sqft">Square Footage</Label>
                                    <Input
                                        id="sqft"
                                        name="sqft"
                                        type="number"
                                        value={formData.sqft}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="beds">Bedrooms</Label>
                                    <Input
                                        id="beds"
                                        name="beds"
                                        type="number"
                                        value={formData.beds}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="baths">Bathrooms</Label>
                                    <Input
                                        id="baths"
                                        name="baths"
                                        type="number"
                                        value={formData.baths}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="yearBuilt">Year Built</Label>
                                    <Input
                                        id="yearBuilt"
                                        name="yearBuilt"
                                        type="number"
                                        value={formData.yearBuilt}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="lotSize">Lot Size (sqft)</Label>
                                    <Input
                                        id="lotSize"
                                        name="lotSize"
                                        type="number"
                                        value={formData.lotSize}
                                        onChange={handleInputChange}
                                    />
                                </div>
                            </div>
                        </CardContent>
                    </Card>

                    {/* Operations Info */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Operations Info</CardTitle>
                            <CardDescription>Management and occupancy details</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <Label htmlFor="occupancyRate">Occupancy Rate</Label>
                                    <Input
                                        id="occupancyRate"
                                        name="occupancyRate"
                                        value={formData.occupancyRate}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="propertyManager">Property Manager</Label>
                                    <Input
                                        id="propertyManager"
                                        name="propertyManager"
                                        value={formData.propertyManager}
                                        onChange={handleInputChange}
                                    />
                                </div>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="tenantProfile">Tenant Profile</Label>
                                <Textarea
                                    id="tenantProfile"
                                    name="tenantProfile"
                                    value={formData.tenantProfile}
                                    onChange={handleInputChange}
                                    rows={3}
                                />
                            </div>
                        </CardContent>
                    </Card>

                    {/* Financial Details */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Financial Details</CardTitle>
                            <CardDescription>Update tokenomics and valuation</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <Label htmlFor="projectedAPY">Projected APY (%)</Label>
                                    <Input
                                        id="projectedAPY"
                                        name="projectedAPY"
                                        type="number"
                                        step="0.01"
                                        value={formData.projectedAPY}
                                        onChange={handleInputChange}
                                        placeholder="e.g. 12.5"
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="purchasePrice">Purchase Price</Label>
                                    <Input
                                        id="purchasePrice"
                                        name="purchasePrice"
                                        type="number"
                                        value={formData.purchasePrice}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="renovationReserve">Renovation Reserve</Label>
                                    <Input
                                        id="renovationReserve"
                                        name="renovationReserve"
                                        type="number"
                                        value={formData.renovationReserve}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="operatingReserve">Operating Reserve</Label>
                                    <Input
                                        id="operatingReserve"
                                        name="operatingReserve"
                                        type="number"
                                        value={formData.operatingReserve}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="annualRent">Annual Rent</Label>
                                    <Input
                                        id="annualRent"
                                        name="annualRent"
                                        type="number"
                                        value={formData.annualRent}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="annualExpenses">Annual Expenses</Label>
                                    <Input
                                        id="annualExpenses"
                                        name="annualExpenses"
                                        type="number"
                                        value={formData.annualExpenses}
                                        onChange={handleInputChange}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>NOI (Net Operating Income)</Label>
                                    <div className="flex h-10 w-full items-center rounded-md border border-input bg-muted px-3 py-2 text-sm text-muted-foreground">
                                        {formData.annualRent && formData.annualExpenses
                                            ? (parseFloat(formData.annualRent) - parseFloat(formData.annualExpenses)).toLocaleString()
                                            : "Calculated automatically"}
                                    </div>
                                </div>
                            </div>
                        </CardContent>
                    </Card>

                    {/* SPV Information */}
                    <Card>
                        <CardHeader>
                            <CardTitle>SPV Information</CardTitle>
                            <CardDescription>Special Purpose Vehicle details</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <Label htmlFor="spv_name">SPV Name</Label>
                                    <Input
                                        id="spv_name"
                                        name="spv_name"
                                        value={formData.spv_name}
                                        onChange={handleInputChange}
                                        required
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label htmlFor="spv_reg_no">Registration Number</Label>
                                    <Input
                                        id="spv_reg_no"
                                        name="spv_reg_no"
                                        value={formData.spv_reg_no}
                                        onChange={handleInputChange}
                                        required
                                    />
                                </div>
                            </div>
                        </CardContent>
                    </Card>

                    {/* Documents Section */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Legal Documents</CardTitle>
                            <CardDescription>Upload or replace legal documents</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="grid grid-cols-2 gap-6">
                                {/* Deed of Trust */}
                                <div className="space-y-2">
                                    <Label className="text-sm">Deed of Trust</Label>
                                    {(() => {
                                        const docUrl = formData.documents.find(doc => {
                                            const filename = getFilenameFromUrl(doc).toLowerCase()
                                            return filename.includes('deed') || filename.includes('deed_of_trust')
                                        })
                                        if (docUrl) {
                                            const filename = getFilenameFromUrl(docUrl)
                                            return (
                                                <div className="border rounded-lg p-3 bg-blue-50 dark:bg-blue-950/20">
                                                    <div className="flex items-start justify-between gap-2">
                                                        <div className="flex items-center gap-2 flex-1 min-w-0">
                                                            <FileText className="h-4 w-4 text-blue-500 flex-shrink-0" />
                                                            <div className="flex-1 min-w-0">
                                                                <p className="text-sm font-medium text-blue-700 dark:text-blue-300">Deed of Trust</p>
                                                                <p className="text-xs text-muted-foreground truncate" title={filename}>{filename}</p>
                                                            </div>
                                                        </div>
                                                        <div className="flex items-center gap-1 flex-shrink-0">
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => handleViewDocument(docUrl)}>
                                                                <ExternalLink className="h-3 w-3" />
                                                            </Button>
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => removeFile(docUrl, 'documents')}>
                                                                <X className="h-3 w-3" />
                                                            </Button>
                                                        </div>
                                                    </div>
                                                </div>
                                            )
                                        }
                                        return (
                                            <FileUpload
                                                category="sensitive"
                                                fileCategory="deed_of_trust"
                                                accept=".pdf"
                                                label="Upload Deed"
                                                onUploadComplete={(url, filename, hash) => {
                                                    const urlWithFilename = `${url}?filename=${encodeURIComponent(filename)}`
                                                    setFormData(prev => ({ ...prev, documents: [...prev.documents, urlWithFilename] }))
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                    toast.success("Document uploaded successfully")
                                                }}
                                            />
                                        )
                                    })()}
                                </div>

                                {/* Title Report */}
                                <div className="space-y-2">
                                    <Label className="text-sm">Title Report</Label>
                                    {(() => {
                                        const docUrl = formData.documents.find(doc => {
                                            const filename = getFilenameFromUrl(doc).toLowerCase()
                                            return filename.includes('title') || filename.includes('title_report')
                                        })
                                        if (docUrl) {
                                            const filename = getFilenameFromUrl(docUrl)
                                            return (
                                                <div className="border rounded-lg p-3 bg-green-50 dark:bg-green-950/20">
                                                    <div className="flex items-start justify-between gap-2">
                                                        <div className="flex items-center gap-2 flex-1 min-w-0">
                                                            <FileText className="h-4 w-4 text-green-500 flex-shrink-0" />
                                                            <div className="flex-1 min-w-0">
                                                                <p className="text-sm font-medium text-green-700 dark:text-green-300">Title Report</p>
                                                                <p className="text-xs text-muted-foreground truncate" title={filename}>{filename}</p>
                                                            </div>
                                                        </div>
                                                        <div className="flex items-center gap-1 flex-shrink-0">
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => handleViewDocument(docUrl)}>
                                                                <ExternalLink className="h-3 w-3" />
                                                            </Button>
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => removeFile(docUrl, 'documents')}>
                                                                <X className="h-3 w-3" />
                                                            </Button>
                                                        </div>
                                                    </div>
                                                </div>
                                            )
                                        }
                                        return (
                                            <FileUpload
                                                category="sensitive"
                                                fileCategory="title_report"
                                                accept=".pdf"
                                                label="Upload Title Report"
                                                onUploadComplete={(url, filename, hash) => {
                                                    setFormData(prev => ({ ...prev, documents: [...prev.documents, url] }))
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                    toast.success("Document uploaded successfully")
                                                }}
                                            />
                                        )
                                    })()}
                                </div>

                                {/* SPV Operating Agreement */}
                                <div className="space-y-2">
                                    <Label className="text-sm">SPV Operating Agreement</Label>
                                    {(() => {
                                        const docUrl = formData.documents.find(doc => {
                                            const filename = getFilenameFromUrl(doc).toLowerCase()
                                            return filename.includes('operating') || filename.includes('operating_agreement')
                                        })
                                        if (docUrl) {
                                            const filename = getFilenameFromUrl(docUrl)
                                            return (
                                                <div className="border rounded-lg p-3 bg-purple-50 dark:bg-purple-950/20">
                                                    <div className="flex items-start justify-between gap-2">
                                                        <div className="flex items-center gap-2 flex-1 min-w-0">
                                                            <FileText className="h-4 w-4 text-purple-500 flex-shrink-0" />
                                                            <div className="flex-1 min-w-0">
                                                                <p className="text-sm font-medium text-purple-700 dark:text-purple-300">SPV Operating Agreement</p>
                                                                <p className="text-xs text-muted-foreground truncate" title={filename}>{filename}</p>
                                                            </div>
                                                        </div>
                                                        <div className="flex items-center gap-1 flex-shrink-0">
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => handleViewDocument(docUrl)}>
                                                                <ExternalLink className="h-3 w-3" />
                                                            </Button>
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => removeFile(docUrl, 'documents')}>
                                                                <X className="h-3 w-3" />
                                                            </Button>
                                                        </div>
                                                    </div>
                                                </div>
                                            )
                                        }
                                        return (
                                            <FileUpload
                                                category="sensitive"
                                                fileCategory="operating_agreement"
                                                accept=".pdf"
                                                label="Upload Operating Agreement"
                                                onUploadComplete={(url, filename, hash) => {
                                                    const urlWithFilename = `${url}?filename=${encodeURIComponent(filename)}`
                                                    setFormData(prev => ({ ...prev, documents: [...prev.documents, urlWithFilename] }))
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                    toast.success("Document uploaded successfully")
                                                }}
                                            />
                                        )
                                    })()}
                                </div>

                                {/* Bank Account Proof */}
                                <div className="space-y-2">
                                    <Label className="text-sm">Bank Account Proof (DACA)</Label>
                                    {(() => {
                                        const docUrl = formData.documents.find(doc => {
                                            const filename = getFilenameFromUrl(doc).toLowerCase()
                                            return filename.includes('bank') || filename.includes('daca') || filename.includes('bank_account_proof')
                                        })
                                        if (docUrl) {
                                            const filename = getFilenameFromUrl(docUrl)
                                            return (
                                                <div className="border rounded-lg p-3 bg-orange-50 dark:bg-orange-950/20">
                                                    <div className="flex items-start justify-between gap-2">
                                                        <div className="flex items-center gap-2 flex-1 min-w-0">
                                                            <FileText className="h-4 w-4 text-orange-500 flex-shrink-0" />
                                                            <div className="flex-1 min-w-0">
                                                                <p className="text-sm font-medium text-orange-700 dark:text-orange-300">Bank Account Proof</p>
                                                                <p className="text-xs text-muted-foreground truncate" title={filename}>{filename}</p>
                                                            </div>
                                                        </div>
                                                        <div className="flex items-center gap-1 flex-shrink-0">
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => handleViewDocument(docUrl)}>
                                                                <ExternalLink className="h-3 w-3" />
                                                            </Button>
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => removeFile(docUrl, 'documents')}>
                                                                <X className="h-3 w-3" />
                                                            </Button>
                                                        </div>
                                                    </div>
                                                </div>
                                            )
                                        }
                                        return (
                                            <FileUpload
                                                category="sensitive"
                                                fileCategory="bank_account_proof"
                                                accept=".pdf"
                                                label="Upload Bank Proof"
                                                onUploadComplete={(url, filename, hash) => {
                                                    const urlWithFilename = `${url}?filename=${encodeURIComponent(filename)}`
                                                    setFormData(prev => ({ ...prev, documents: [...prev.documents, urlWithFilename] }))
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                    toast.success("Document uploaded successfully")
                                                }}
                                            />
                                        )
                                    })()}
                                </div>

                                {/* Appraisal Report */}
                                <div className="space-y-2">
                                    <Label className="text-sm">Appraisal Report</Label>
                                    {(() => {
                                        const docUrl = formData.documents.find(doc => {
                                            const filename = getFilenameFromUrl(doc).toLowerCase()
                                            return filename.includes('appraisal') || filename.includes('appraisal_report')
                                        })
                                        if (docUrl) {
                                            const filename = getFilenameFromUrl(docUrl)
                                            return (
                                                <div className="border rounded-lg p-3 bg-teal-50 dark:bg-teal-950/20">
                                                    <div className="flex items-start justify-between gap-2">
                                                        <div className="flex items-center gap-2 flex-1 min-w-0">
                                                            <FileText className="h-4 w-4 text-teal-500 flex-shrink-0" />
                                                            <div className="flex-1 min-w-0">
                                                                <p className="text-sm font-medium text-teal-700 dark:text-teal-300">Appraisal Report</p>
                                                                <p className="text-xs text-muted-foreground truncate" title={filename}>{filename}</p>
                                                            </div>
                                                        </div>
                                                        <div className="flex items-center gap-1 flex-shrink-0">
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => handleViewDocument(docUrl)}>
                                                                <ExternalLink className="h-3 w-3" />
                                                            </Button>
                                                            <Button type="button" variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={() => removeFile(docUrl, 'documents')}>
                                                                <X className="h-3 w-3" />
                                                            </Button>
                                                        </div>
                                                    </div>
                                                </div>
                                            )
                                        }
                                        return (
                                            <FileUpload
                                                category="sensitive"
                                                fileCategory="appraisal_report"
                                                accept=".pdf"
                                                label="Upload Appraisal"
                                                onUploadComplete={(url, filename, hash) => {
                                                    const urlWithFilename = `${url}?filename=${encodeURIComponent(filename)}`
                                                    setFormData(prev => ({ ...prev, documents: [...prev.documents, urlWithFilename] }))
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                    toast.success("Document uploaded successfully")
                                                }}
                                            />
                                        )
                                    })()}
                                </div>
                            </div>
                        </CardContent>
                    </Card>

                    {/* Action Buttons */}
                    <div className="flex gap-4 justify-center">
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => router.push("/issuer/assets")}
                        >
                            Cancel
                        </Button>
                        <Button type="submit" disabled={submitting}>
                            {submitting ? (
                                <>
                                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                                    Updating...
                                </>
                            ) : (
                                <>
                                    <Save className="mr-2 h-4 w-4" />
                                    Save & Resubmit
                                </>
                            )}
                        </Button>
                    </div>
                </div>
            </form>

            {/* Image Preview Dialog */}
            <ImagePreviewDialog
                open={!!previewImage}
                onOpenChange={(open) => !open && setPreviewImage(null)}
                imageUrl={previewImage || ""}
                imageName="Asset Image"
            />
        </div>
    )
}
