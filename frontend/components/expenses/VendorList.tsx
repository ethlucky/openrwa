import { useState } from "react"
import { Plus, Trash2, Building2, Eye, EyeOff, Pencil } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { AssetVendor, createVendor, deleteVendor, updateVendor } from "@/lib/api"
import { toast } from "sonner"
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from "@/components/ui/alert-dialog"

interface VendorListProps {
    assetId: number
    vendors: AssetVendor[]
    onRefresh: () => void
}

export function VendorList({ assetId, vendors, onRefresh }: VendorListProps) {
    const [open, setOpen] = useState(false)
    const [loading, setLoading] = useState(false)
    const [editingVendor, setEditingVendor] = useState<AssetVendor | null>(null)
    const [formData, setFormData] = useState({
        name: "",
        bankName: "",
        accountNumber: "",
        routingNumber: ""
    })

    const handleOpen = (vendor?: AssetVendor) => {
        if (vendor) {
            setEditingVendor(vendor)
            setFormData({
                name: vendor.name,
                bankName: vendor.bank_name,
                accountNumber: vendor.account_number,
                routingNumber: vendor.routing_number
            })
        } else {
            setEditingVendor(null)
            setFormData({ name: "", bankName: "", accountNumber: "", routingNumber: "" })
        }
        setOpen(true)
    }

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setLoading(true)
        try {
            if (editingVendor) {
                await updateVendor(assetId, editingVendor.id, {
                    name: formData.name,
                    bank_name: formData.bankName,
                    account_number: formData.accountNumber,
                    routing_number: formData.routingNumber
                })
                toast.success("Vendor updated")
            } else {
                await createVendor(assetId, {
                    name: formData.name,
                    bank_name: formData.bankName,
                    account_number: formData.accountNumber,
                    routing_number: formData.routingNumber
                })
                toast.success("Vendor added")
            }
            setOpen(false)
            setFormData({ name: "", bankName: "", accountNumber: "", routingNumber: "" })
            setEditingVendor(null)
            onRefresh()
        } catch (error) {
            toast.error(editingVendor ? "Failed to update vendor" : "Failed to add vendor")
        } finally {
            setLoading(false)
        }
    }

    const handleDelete = async (id: number) => {
        try {
            await deleteVendor(assetId, id)
            toast.success("Vendor deleted")
            onRefresh()
        } catch (error) {
            toast.error("Failed to delete vendor")
        }
    }

    return (
        <div className="space-y-4">
            <div className="flex items-center justify-between">
                <h3 className="text-lg font-medium">Vendors & Bank Accounts</h3>
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTrigger asChild>
                        <Button variant="outline" size="sm" onClick={() => handleOpen()}><Plus className="mr-2 h-4 w-4" /> Add Vendor</Button>
                    </DialogTrigger>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>{editingVendor ? "Edit Vendor Account" : "Add Vendor Account"}</DialogTitle>
                        </DialogHeader>
                        <form onSubmit={handleSubmit} className="space-y-4">
                            <div className="space-y-2">
                                <Label>Vendor Name</Label>
                                <Input
                                    placeholder="e.g. ABC Construction"
                                    value={formData.name}
                                    onChange={e => setFormData({ ...formData, name: e.target.value })}
                                    required
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Bank Name</Label>
                                <Input
                                    placeholder="e.g. Chase Bank"
                                    value={formData.bankName}
                                    onChange={e => setFormData({ ...formData, bankName: e.target.value })}
                                    required
                                />
                            </div>
                            <div className="grid grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <Label>Account Number</Label>
                                    <Input
                                        value={formData.accountNumber}
                                        onChange={e => setFormData({ ...formData, accountNumber: e.target.value })}
                                        required
                                    />
                                </div>
                                <div className="space-y-2">
                                    <Label>Routing Number</Label>
                                    <Input
                                        value={formData.routingNumber}
                                        onChange={e => setFormData({ ...formData, routingNumber: e.target.value })}
                                        required
                                    />
                                </div>
                            </div>
                            <Button type="submit" className="w-full" disabled={loading}>
                                {loading ? "Saving..." : (editingVendor ? "Update Vendor" : "Add Vendor")}
                            </Button>
                        </form>
                    </DialogContent>
                </Dialog>
            </div>

            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                {vendors.map(vendor => (
                    <VendorCard key={vendor.id} vendor={vendor} onDelete={handleDelete} onEdit={() => handleOpen(vendor)} />
                ))}
                {vendors.length === 0 && (
                    <div className="col-span-full text-center py-8 text-muted-foreground border rounded-lg border-dashed">
                        No vendors added yet.
                    </div>
                )}
            </div>
        </div>
    )
}

function VendorCard({ vendor, onDelete, onEdit }: { vendor: AssetVendor, onDelete: (id: number) => void, onEdit: () => void }) {
    const [showAccount, setShowAccount] = useState(false)

    return (
        <Card className="relative">
            <CardHeader className="pb-2">
                <div className="flex justify-between items-start">
                    <div className="flex items-center space-x-2">
                        <Building2 className="h-4 w-4 text-muted-foreground" />
                        <CardTitle className="text-base font-medium">{vendor.name}</CardTitle>
                    </div>
                    <div className="flex items-center -mr-2 -mt-2">
                        <Button variant="ghost" size="icon" className="h-6 w-6 text-muted-foreground hover:text-primary" onClick={onEdit}>
                            <Pencil className="h-3 w-3" />
                        </Button>
                        <AlertDialog>
                            <AlertDialogTrigger asChild>
                                <Button variant="ghost" size="icon" className="h-6 w-6 text-muted-foreground hover:text-red-500">
                                    <Trash2 className="h-3 w-3" />
                                </Button>
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                                <AlertDialogHeader>
                                    <AlertDialogTitle>Delete Vendor?</AlertDialogTitle>
                                    <AlertDialogDescription>
                                        This will permanently delete {vendor.name} from your vendor list.
                                    </AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                                    <AlertDialogAction onClick={() => onDelete(vendor.id)} className="bg-red-600 hover:bg-red-700">
                                        Delete
                                    </AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                    </div>
                </div>
            </CardHeader>
            <CardContent>
                <div className="text-sm space-y-1 text-muted-foreground">
                    <div>Bank: <span className="text-foreground">{vendor.bank_name}</span></div>
                    <div className="flex justify-between items-center">
                        <div className="flex items-center gap-2">
                            <span>Acc: {showAccount ? vendor.account_number : `••••${vendor.account_number.slice(-4)}`}</span>
                            <button
                                type="button"
                                onClick={() => setShowAccount(!showAccount)}
                                className="text-muted-foreground hover:text-foreground transition-colors"
                            >
                                {showAccount ? <EyeOff className="h-3 w-3" /> : <Eye className="h-3 w-3" />}
                            </button>
                        </div>
                        <span>Routing: {vendor.routing_number}</span>
                    </div>
                </div>
            </CardContent>
        </Card>
    )
}
