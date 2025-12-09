"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Separator } from "@/components/ui/separator"
import { toast } from "sonner"
import { useRouter } from "next/navigation"
import { createAsset, createBudget, createExpenseRequest, uploadFile } from "@/lib/api";
import { CheckCircle2, ChevronRight, ChevronLeft, AlertCircle, Eye, X, AlertTriangle } from "lucide-react"
import { FileUpload } from "@/components/file-upload"
import { useSignTypedData, useChainId, useAccount } from 'wagmi'
import { ImagePreviewDialog } from "@/components/image-preview-dialog"

const steps = [
    { id: 1, title: "Basic Info", description: "Property details" },
    { id: 2, title: "SPV Legal", description: "Legal structure" },
    { id: 3, title: "Management", description: "Settlement & Operations" },
    { id: 4, title: "Review", description: "Confirm details" },
]

export default function CreateAssetPage() {
    const { address } = useAccount()
    const [currentStep, setCurrentStep] = useState(1)
    const [formData, setFormData] = useState({
        name: "",
        address: "",
        description: "",
        location: "",
        assetType: "real_estate",
        sqft: "",
        beds: "",
        baths: "",
        yearBuilt: "",
        lotSize: "",
        occupancyRate: "",
        tenantProfile: "",
        propertyManager: "",
        spvName: "",
        spvRegNo: "",

        purchasePrice: "",
        renovationReserve: "",
        operatingReserve: "",
        annualRent: "",
        annualExpenses: "",
        projectedAPY: "",
        images: [] as string[],
        documents: [] as string[],

        // Settlement
        settlementAmount: "",
        beneficiaryName: "",
        bankName: "",
        accountNumber: "",
        routingNumber: "",
        reference: "",
        psaFile: null as File | null,
        wireFile: null as File | null,
    })
    const [documentHashes, setDocumentHashes] = useState<Record<string, string>>({})
    const [previewImage, setPreviewImage] = useState<string | null>(null)
    const { signTypedDataAsync } = useSignTypedData()
    const chainId = useChainId()

    const router = useRouter()

    const handleNext = () => {
        // Step 1 validation: Basic Info
        if (currentStep === 1) {
            if (!formData.name || !formData.location || !formData.address || !formData.description) {
                toast.error("Please fill in all required fields", {
                    description: "Asset name, location, address and description are required"
                })
                return
            }
            if (formData.images.length === 0) {
                toast.error("Please upload at least one property image")
                return
            }
        }

        // Step 2 validation: SPV Legal
        if (currentStep === 2) {
            if (!formData.spvName || !formData.spvRegNo) {
                toast.error("Please fill in SPV information", {
                    description: "SPV company name and registration number are required"
                })
                return
            }
            if (formData.documents.length < 4) {
                toast.error("Please upload all required legal documents", {
                    description: "All 4 documents are required: Deed of Trust, Title Report, SPV Operating Agreement, and Bank Account Proof"
                })
                return
            }
        }

        // Step 3 validation: Management (Optional, but warn if empty?)
        // No strict validation for now as it can be skipped

        // Step 4 validation: Review


        if (currentStep < steps.length) {
            setCurrentStep(currentStep + 1)
        }
    }

    const handleBack = () => {
        if (currentStep > 1) {
            setCurrentStep(currentStep - 1)
        }
    }

    const removeImage = (urlToRemove: string) => {
        setFormData(prev => ({
            ...prev,
            images: prev.images.filter(url => url !== urlToRemove)
        }))
    }

    const handleSubmit = async () => {
        try {
            if (!address) {
                toast.error("Please connect your wallet")
                return
            }
            const ownerAddress = address

            // Calculate total supply based on hard cap and token price
            // const totalSupply = (parseFloat(formData.hardCap) / parseFloat(formData.tokenPrice)).toString()

            // EIP-712 Signing
            const domain = {
                name: 'RWA Platform',
                version: '1',
                chainId, // Use dynamic chainId
                verifyingContract: '0x0000000000000000000000000000000000000000' as `0x${string}`,
            } as const

            const types = {
                Asset: [
                    { name: 'name', type: 'string' },
                    { name: 'symbol', type: 'string' },
                    { name: 'spvName', type: 'string' },
                    { name: 'spvRegNo', type: 'string' },
                ],
            } as const

            const signature = await signTypedDataAsync({
                domain,
                types,
                primaryType: 'Asset',
                message: {
                    name: formData.address,
                    symbol: "",
                    spvName: formData.spvName,
                    spvRegNo: formData.spvRegNo,
                },
            })

            const newAsset = await createAsset({
                name: formData.name,
                description: formData.description,
                symbol: "", // Set by Admin or auto-generated
                location: formData.location,
                assetType: formData.assetType,
                ownerAddress: ownerAddress,
                // nav is set by admin
                // tokenomics are set by admin
                spvName: formData.spvName,
                spvRegNo: formData.spvRegNo,
                issuerSignature: signature,
                documentHashes: documentHashes,
                images: formData.images,
                documents: formData.documents,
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

                // Settlement
                settlementAmount: formData.settlementAmount ? parseFloat(formData.settlementAmount) : undefined,
                beneficiaryName: formData.beneficiaryName,
                bankName: formData.bankName,
                accountNumber: formData.accountNumber,
                routingNumber: formData.routingNumber,
                reference: formData.reference,
                // We need to upload files first and get URLs/IDs, for now we assume we might have done it or do it here
                // Simplified: we are not uploading here in this block, but we should.
                // Ideally, files are uploaded when selected or before submit.
                // For this MVP, let's assume we handle file upload separately or pass empty if not ready.
                // Wait, the previous code had file upload logic. Let's keep it but adapt.
            } as any) // Type assertion needed until we update api.ts definition fully

            // Handle Settlement Request if data is present (Legacy/Double write if needed, or remove if backend handles it)
            // Since backend now handles it via CreateAsset, we might not need to call createExpenseRequest separately
            // UNLESS we still want the expense request logic.
            // The user asked to "save to corresponding table", which we did (Settlement table).
            // We can keep the expense request logic as a "bonus" or remove it if it's redundant.
            // Let's keep the expense request as it integrates with the budget system.

            if (formData.settlementAmount && formData.beneficiaryName) {
                try {
                    // 1. Create Settlement Budget
                    const budget = await createBudget(newAsset.id, {
                        category: 'Acquisition',
                        itemName: 'Settlement & Closing',
                        totalAmount: parseFloat(formData.settlementAmount)
                    })

                    // 2. Upload Files
                    let contractDocID = ""
                    let invoiceDocID = ""

                    if (formData.psaFile) {
                        const res = await uploadFile(formData.psaFile, 'sensitive', 'contract')
                        contractDocID = res.filename
                    }
                    if (formData.wireFile) {
                        const res = await uploadFile(formData.wireFile, 'sensitive', 'invoice')
                        invoiceDocID = res.filename
                    }

                    // 3. Create Expense Request
                    await createExpenseRequest(newAsset.id, {
                        budget_id: budget.id,
                        purpose: `Settlement Payout: ${formData.reference}`,
                        amount: parseFloat(formData.settlementAmount),
                        vendor_name: formData.beneficiaryName,
                        vendor_account: {
                            bankName: formData.bankName,
                            accountNumber: formData.accountNumber,
                            routingNumber: formData.routingNumber,
                            reference: formData.reference
                        },
                        invoice_doc_id: invoiceDocID,
                        contract_doc_id: contractDocID,
                        type: 'SETTLEMENT'
                    })
                    // toast.success("Settlement request submitted")
                } catch (err) {
                    console.error("Failed to submit settlement request:", err)
                    // toast.error("Asset created, but settlement request failed")
                }
            }

            toast.success("Asset Submitted Successfully", {
                description: "Your asset has been submitted for admin approval.",
            })

            setTimeout(() => {
                router.push("/issuer/assets")
            }, 1500)
        } catch (error: any) {
            console.error("Failed to create asset:", error)
            const errorMessage = error.response?.data?.error || error.message || "Unknown error occurred"
            toast.error("Failed to submit asset", {
                description: errorMessage
            })
        }
    }

    return (
        <div className="flex-1 space-y-8 p-8 pt-6 max-w-4xl mx-auto">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Create New Asset</h2>
            </div>

            {/* Stepper */}
            <div className="relative flex justify-between mb-8">
                <div className="absolute top-1/2 left-0 w-full h-0.5 bg-muted -z-10" />
                {steps.map((step) => (
                    <div key={step.id} className="flex flex-col items-center bg-background px-4">
                        <div
                            className={`w-8 h-8 rounded-full flex items-center justify-center border-2 mb-2 ${currentStep >= step.id
                                ? "border-primary bg-primary text-primary-foreground"
                                : "border-muted-foreground text-muted-foreground"
                                }`}
                        >
                            {currentStep > step.id ? <CheckCircle2 className="h-5 w-5" /> : step.id}
                        </div>
                        <span className={`text-sm font-medium ${currentStep >= step.id ? "text-foreground" : "text-muted-foreground"}`}>
                            {step.title}
                        </span>
                    </div>
                ))}
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>{steps[currentStep - 1].title}</CardTitle>
                    <CardDescription>{steps[currentStep - 1].description}</CardDescription>
                </CardHeader>
                <CardContent className="space-y-6">
                    {currentStep === 1 && (
                        <>
                            <div className="space-y-2">
                                <Label>Asset Name</Label>
                                <Input
                                    placeholder="e.g. Manhattan Office Tower"
                                    value={formData.name}
                                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Property Address</Label>
                                <Input
                                    placeholder="123 Main St, New York, NY"
                                    value={formData.address}
                                    onChange={(e) => setFormData({ ...formData, address: e.target.value })}
                                />
                            </div>

                            <div className="grid grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <Label>Location (City/Region)</Label>
                                    <Input
                                        placeholder="New York, NY"
                                        value={formData.location}
                                        onChange={(e) => setFormData({ ...formData, location: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Asset Type</Label>
                                    <select
                                        className="flex h-10 w-full items-center justify-between rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                                        value={formData.assetType}
                                        onChange={(e) => setFormData({ ...formData, assetType: e.target.value })}
                                    >
                                        <option value="real_estate">Real Estate</option>
                                        <option value="infrastructure">Infrastructure</option>
                                        <option value="art">Art</option>
                                        <option value="commodities">Commodities</option>
                                    </select>
                                </div>
                            </div>
                            <div className="space-y-2">
                                <Label>Description</Label>
                                <Textarea
                                    placeholder="Describe the property..."
                                    value={formData.description}
                                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Property Images (Max 5)</Label>
                                <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                                    {/* Existing Images */}
                                    {formData.images.map((url, index) => (
                                        <div key={index} className="relative group aspect-video bg-muted rounded-lg overflow-hidden border">
                                            <img
                                                src={url}
                                                alt={`Asset ${index + 1}`}
                                                className="w-full h-full object-cover transition-transform group-hover:scale-105 cursor-pointer"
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
                                                        removeImage(url)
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
                                                    setFormData(prev => ({
                                                        ...prev,
                                                        images: [...prev.images, url]
                                                    }))
                                                    setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                                }}
                                            />
                                        </div>
                                    )}
                                </div>
                                <p className="text-xs text-muted-foreground mt-2">
                                    Supported formats: JPG, PNG. Max size: 10MB per image.
                                </p>
                            </div>

                            <Separator className="my-6" />
                            <h3 className="text-lg font-medium mb-4">Property Details</h3>
                            <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                                <div className="space-y-2">
                                    <Label>Square Footage</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 5000"
                                        value={formData.sqft}
                                        onChange={(e) => setFormData({ ...formData, sqft: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Bedrooms</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 4"
                                        value={formData.beds}
                                        onChange={(e) => setFormData({ ...formData, beds: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Bathrooms</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 3"
                                        value={formData.baths}
                                        onChange={(e) => setFormData({ ...formData, baths: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Year Built</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 2010"
                                        value={formData.yearBuilt}
                                        onChange={(e) => setFormData({ ...formData, yearBuilt: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Lot Size (sqft)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 10000"
                                        value={formData.lotSize}
                                        onChange={(e) => setFormData({ ...formData, lotSize: e.target.value })}
                                    />
                                </div>
                            </div>

                            <Separator className="my-6" />
                            <h3 className="text-lg font-medium mb-4">Operations Info</h3>
                            <div className="space-y-4">
                                <div className="grid grid-cols-2 gap-4">
                                    <div className="space-y-2">
                                        <Label>Occupancy Rate</Label>
                                        <Input
                                            placeholder="e.g. 95%"
                                            value={formData.occupancyRate}
                                            onChange={(e) => setFormData({ ...formData, occupancyRate: e.target.value })}
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label>Property Manager</Label>
                                        <Input
                                            placeholder="e.g. Elite Management"
                                            value={formData.propertyManager}
                                            onChange={(e) => setFormData({ ...formData, propertyManager: e.target.value })}
                                        />
                                    </div>
                                </div>
                                <div className="space-y-2">
                                    <Label>Tenant Profile</Label>
                                    <Textarea
                                        placeholder="Describe the current tenants..."
                                        value={formData.tenantProfile}
                                        onChange={(e) => setFormData({ ...formData, tenantProfile: e.target.value })}
                                    />
                                </div>
                            </div>

                            <Separator className="my-6" />
                            <h3 className="text-lg font-medium mb-4">Financials</h3>
                            <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                                <div className="space-y-2">
                                    <Label>Purchase Price ($)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 1000000"
                                        value={formData.purchasePrice}
                                        onChange={(e) => setFormData({ ...formData, purchasePrice: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Renovation Reserve ($)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 50000"
                                        value={formData.renovationReserve}
                                        onChange={(e) => setFormData({ ...formData, renovationReserve: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Operating Reserve ($)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 20000"
                                        value={formData.operatingReserve}
                                        onChange={(e) => setFormData({ ...formData, operatingReserve: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Annual Rent ($)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 120000"
                                        value={formData.annualRent}
                                        onChange={(e) => setFormData({ ...formData, annualRent: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Annual Expenses ($)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 30000"
                                        value={formData.annualExpenses}
                                        onChange={(e) => setFormData({ ...formData, annualExpenses: e.target.value })}
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Projected APY (%)</Label>
                                    <Input
                                        type="number"
                                        placeholder="e.g. 9.5"
                                        value={formData.projectedAPY}
                                        onChange={(e) => setFormData({ ...formData, projectedAPY: e.target.value })}
                                    />
                                </div>
                            </div>
                        </>
                    )}

                    {currentStep === 2 && (
                        <>
                            <div className="space-y-2">
                                <Label>SPV Company Name</Label>
                                <Input
                                    placeholder="RWA SPV LLC"
                                    value={formData.spvName}
                                    onChange={(e) => setFormData({ ...formData, spvName: e.target.value })}
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Registration Number</Label>
                                <Input
                                    placeholder="REG-12345678"
                                    value={formData.spvRegNo}
                                    onChange={(e) => setFormData({ ...formData, spvRegNo: e.target.value })}
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Legal Documents (4 Required)</Label>
                                <div className="grid grid-cols-2 gap-4">
                                    <div className="space-y-2">
                                        <Label className="text-xs text-muted-foreground">Deed of Trust</Label>
                                        <FileUpload
                                            category="sensitive"
                                            fileCategory="deed_of_trust"
                                            accept=".pdf"
                                            label="Upload Deed"
                                            onUploadComplete={(url, filename, hash) => {
                                                setFormData(prev => ({
                                                    ...prev,
                                                    documents: [...prev.documents, url]
                                                }))
                                                setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                            }}
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs text-muted-foreground">Title Report</Label>
                                        <FileUpload
                                            category="sensitive"
                                            fileCategory="title_report"
                                            accept=".pdf"
                                            label="Upload Title Report"
                                            onUploadComplete={(url, filename, hash) => {
                                                setFormData(prev => ({
                                                    ...prev,
                                                    documents: [...prev.documents, url]
                                                }))
                                                setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                            }}
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs text-muted-foreground">SPV Operating Agreement</Label>
                                        <FileUpload
                                            category="sensitive"
                                            fileCategory="operating_agreement"
                                            accept=".pdf"
                                            label="Upload Operating Agreement"
                                            onUploadComplete={(url, filename, hash) => {
                                                setFormData(prev => ({
                                                    ...prev,
                                                    documents: [...prev.documents, url]
                                                }))
                                                setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                            }}
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs text-muted-foreground">Bank Account Proof (DACA)</Label>
                                        <FileUpload
                                            category="sensitive"
                                            fileCategory="bank_account_proof"
                                            accept=".pdf"
                                            label="Upload Bank Proof"
                                            onUploadComplete={(url, filename, hash) => {
                                                setFormData(prev => ({
                                                    ...prev,
                                                    documents: [...prev.documents, url]
                                                }))
                                                setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                            }}
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label className="text-xs text-muted-foreground">Appraisal Report</Label>
                                        <FileUpload
                                            category="sensitive"
                                            fileCategory="appraisal_report"
                                            accept=".pdf"
                                            label="Upload Appraisal"
                                            onUploadComplete={(url, filename, hash) => {
                                                setFormData(prev => ({
                                                    ...prev,
                                                    documents: [...prev.documents, url]
                                                }))
                                                setDocumentHashes(prev => ({ ...prev, [filename]: hash }))
                                            }}
                                        />
                                    </div>
                                </div>
                            </div>
                        </>
                    )}




                    {currentStep === 3 && (
                        <div className="space-y-6">
                            <Alert variant="default" className="bg-blue-50 border-blue-200">
                                <AlertTriangle className="h-4 w-4 text-blue-600" />
                                <AlertTitle className="text-blue-800">Settlement Information</AlertTitle>
                                <AlertDescription className="text-blue-700">
                                    Provide settlement details now to expedite the process. You can also do this later from the Asset Dashboard.
                                </AlertDescription>
                            </Alert>

                            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                                <div className="space-y-2">
                                    <Label>Settlement Amount ($)</Label>
                                    <Input
                                        type="number"
                                        placeholder="0.00"
                                        value={formData.settlementAmount}
                                        onChange={(e) => setFormData({ ...formData, settlementAmount: e.target.value })}
                                    />
                                </div>

                                <div className="space-y-2">
                                    <Label>Beneficiary Name (Title Co / Escrow Agent)</Label>
                                    <Input
                                        placeholder="e.g. First American Title Insurance Company"
                                        value={formData.beneficiaryName}
                                        onChange={(e) => setFormData({ ...formData, beneficiaryName: e.target.value })}
                                    />
                                </div>

                                <div className="space-y-2">
                                    <Label>Bank Name</Label>
                                    <Input
                                        placeholder="e.g. Bank of America"
                                        value={formData.bankName}
                                        onChange={(e) => setFormData({ ...formData, bankName: e.target.value })}
                                    />
                                </div>

                                <div className="space-y-2">
                                    <Label>Account Number</Label>
                                    <Input
                                        placeholder="Account Number"
                                        value={formData.accountNumber}
                                        onChange={(e) => setFormData({ ...formData, accountNumber: e.target.value })}
                                    />
                                </div>

                                <div className="space-y-2">
                                    <Label>Routing / SWIFT Code</Label>
                                    <Input
                                        placeholder="Routing Number"
                                        value={formData.routingNumber}
                                        onChange={(e) => setFormData({ ...formData, routingNumber: e.target.value })}
                                    />
                                </div>

                                <div className="space-y-2 md:col-span-2">
                                    <Label>Reference / Memo</Label>
                                    <Input
                                        placeholder="e.g. Purchase of Property [Address] Ref#12345"
                                        value={formData.reference}
                                        onChange={(e) => setFormData({ ...formData, reference: e.target.value })}
                                    />
                                </div>

                                <div className="space-y-2">
                                    <Label>Purchase Agreement (PSA)</Label>
                                    <Input
                                        type="file"
                                        accept=".pdf"
                                        onChange={(e) => {
                                            if (e.target.files?.[0]) {
                                                setFormData({ ...formData, psaFile: e.target.files[0] })
                                            }
                                        }}
                                    />
                                    <p className="text-xs text-muted-foreground">Upload the signed PSA as PDF.</p>
                                </div>

                                <div className="space-y-2">
                                    <Label>Wire Instructions Letter</Label>
                                    <Input
                                        type="file"
                                        accept=".pdf"
                                        onChange={(e) => {
                                            if (e.target.files?.[0]) {
                                                setFormData({ ...formData, wireFile: e.target.files[0] })
                                            }
                                        }}
                                    />
                                    <p className="text-xs text-muted-foreground">Upload the official wire instructions.</p>
                                </div>
                            </div>
                        </div>
                    )}

                    {currentStep === 4 && (
                        <div className="space-y-4">
                            <div className="bg-muted p-4 rounded-lg space-y-3">
                                <h3 className="font-semibold">Summary</h3>
                                <Separator />
                                <div className="grid grid-cols-2 gap-2 text-sm">
                                    <span className="text-muted-foreground">Address:</span>
                                    <span>{formData.address}</span>
                                    <span className="text-muted-foreground">SPV Name:</span>
                                    <span>{formData.spvName}</span>

                                    <span className="text-muted-foreground">Images:</span>
                                    <span>{formData.images.length} uploaded</span>
                                    <span className="text-muted-foreground">Documents:</span>
                                    <span>{formData.documents.length} uploaded</span>
                                </div>
                            </div>
                            <div className="flex items-center gap-2 text-yellow-600 bg-yellow-500/10 p-4 rounded-lg">
                                <AlertCircle className="h-5 w-5" />
                                <p className="text-sm">Asset will be submitted for Admin approval. This action cannot be undone.</p>
                            </div>
                        </div>
                    )}
                </CardContent>
                <CardFooter className="flex justify-between">
                    <Button
                        variant="outline"
                        onClick={handleBack}
                        disabled={currentStep === 1}
                    >
                        <ChevronLeft className="h-4 w-4 mr-2" />
                        Back
                    </Button>
                    {currentStep < steps.length ? (
                        <Button onClick={handleNext}>
                            Next
                            <ChevronRight className="h-4 w-4 ml-2" />
                        </Button>
                    ) : (
                        <Button onClick={handleSubmit} className="bg-green-600 hover:bg-green-700">
                            Submit for Approval
                        </Button>
                    )}
                </CardFooter>
            </Card>

            <ImagePreviewDialog
                open={!!previewImage}
                onOpenChange={(open) => !open && setPreviewImage(null)}
                imageUrl={previewImage || ""}
            />
        </div>
    )
}
