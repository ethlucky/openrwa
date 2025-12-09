"use client"

import { useState } from "react"
import { Plus, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Progress } from "@/components/ui/progress"
import { createBudget, deleteBudget, ExpenseBudget, ExpenseRequest } from "@/lib/api"
import { toast } from "sonner"
import { cn } from "@/lib/utils"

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

interface BudgetListProps {
    assetId: number
    budgets: ExpenseBudget[]
    requests: ExpenseRequest[]
    selectedBudget: number | null
    onSelectBudget: (id: number | null) => void
    onRefresh: () => void
}

export function BudgetList({ assetId, budgets, requests, selectedBudget, onSelectBudget, onRefresh }: BudgetListProps) {
    const [open, setOpen] = useState(false)
    const [loading, setLoading] = useState(false)
    const [budgetToDelete, setBudgetToDelete] = useState<number | null>(null)
    const [formData, setFormData] = useState({
        category: "",
        itemName: "",
        totalAmount: ""
    })

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setLoading(true)
        try {
            await createBudget(assetId, {
                category: formData.category,
                itemName: formData.itemName,
                totalAmount: parseFloat(formData.totalAmount)
            })
            toast.success("Budget item created")
            setOpen(false)
            setFormData({ category: "", itemName: "", totalAmount: "" })
            onRefresh()
        } catch (error) {
            toast.error("Failed to create budget")
        } finally {
            setLoading(false)
        }
    }

    const handleDelete = async (id?: number) => {
        const targetId = id || budgetToDelete
        if (!targetId) return
        try {
            await deleteBudget(assetId, targetId)
            toast.success("Budget item deleted")
            onRefresh()
        } catch (err: any) {
            console.error(err)
            toast.error("Failed to delete.")
        } finally {
            setBudgetToDelete(null)
        }
    }

    const totalBudget = budgets.reduce((sum, b) => sum + b.total_amount, 0)
    // Calculate total spent from requests that belong to these budgets and are not rejected
    const totalSpent = requests
        .filter(r => budgets.some(b => b.id === r.budget_id) && r.status !== 'REJECTED')
        .reduce((sum, r) => sum + r.amount, 0)
    const totalRemaining = totalBudget - totalSpent
    const progress = totalBudget > 0 ? (totalSpent / totalBudget) * 100 : 0

    return (
        <div className="space-y-6">
            <div className="flex items-center justify-between">
                <div>
                    <h3 className="text-lg font-medium">Renovation Budget</h3>
                    <p className="text-sm text-muted-foreground">Total Budget: ${totalBudget.toLocaleString()}</p>
                </div>
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTrigger asChild>
                        <Button><Plus className="mr-2 h-4 w-4" /> Add Budget Item</Button>
                    </DialogTrigger>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>Add Budget Item</DialogTitle>
                        </DialogHeader>
                        <form onSubmit={handleSubmit} className="space-y-4">
                            <div className="space-y-2">
                                <Label>Category</Label>
                                <Input
                                    placeholder="e.g. Kitchen, Flooring"
                                    value={formData.category}
                                    onChange={e => setFormData({ ...formData, category: e.target.value })}
                                    required
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Item Name</Label>
                                <Input
                                    placeholder="e.g. Kitchen Renovation Phase 1"
                                    value={formData.itemName}
                                    onChange={e => setFormData({ ...formData, itemName: e.target.value })}
                                    required
                                />
                            </div>
                            <div className="space-y-2">
                                <Label>Amount ($)</Label>
                                <Input
                                    type="number"
                                    placeholder="0.00"
                                    value={formData.totalAmount}
                                    onChange={e => setFormData({ ...formData, totalAmount: e.target.value })}
                                    required
                                />
                            </div>
                            <Button type="submit" className="w-full" disabled={loading}>
                                {loading ? "Creating..." : "Create Budget Item"}
                            </Button>
                        </form>
                    </DialogContent>
                </Dialog>
            </div>

            <Card>
                <CardHeader className="pb-2">
                    <CardTitle className="text-sm font-medium">Overall Progress</CardTitle>
                </CardHeader>
                <CardContent>
                    <Progress value={progress} className="h-2" />
                    <div className="mt-2 flex justify-between text-xs text-muted-foreground">
                        <span>Spent: ${totalSpent.toLocaleString()}</span>
                        <span>Remaining: ${totalRemaining.toLocaleString()}</span>
                    </div>
                </CardContent>
            </Card>

            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                {budgets.map(budget => {
                    const usedAmount = requests
                        .filter(r => r.budget_id === budget.id && r.status !== 'REJECTED')
                        .reduce((sum, r) => sum + r.amount, 0)
                    const remaining = budget.total_amount - usedAmount

                    return (
                        <div
                            key={budget.id}
                            onClick={() => onSelectBudget && onSelectBudget(selectedBudget === budget.id ? null : budget.id)}
                            className={cn(
                                "relative p-4 border rounded-lg transition-all cursor-pointer hover:shadow-md",
                                selectedBudget === budget.id
                                    ? "border-blue-500 ring-1 ring-blue-500 bg-blue-50/10"
                                    : "bg-card hover:border-blue-200"
                            )}
                        >
                            <div className="flex justify-between items-start mb-2">
                                <div>
                                    <div className="font-medium">{budget.item_name}</div>
                                    <div className="text-sm text-muted-foreground">{budget.category}</div>
                                </div>
                                {/* Only show delete if no requests associated (regardless of status, to be safe, or maybe just non-rejected? 
                                The requirement was 'no associated expense requests', implying ANY request prevents deletion) */}
                                {requests.filter(r => r.budget_id === budget.id).length === 0 && (
                                    <AlertDialog>
                                        <AlertDialogTrigger asChild>
                                            <Button
                                                variant="ghost"
                                                size="icon"
                                                className="h-6 w-6 text-red-500 hover:text-red-700 hover:bg-red-100 -mr-2 -mt-2"
                                                onClick={(e) => e.stopPropagation()}
                                            >
                                                <Trash2 className="h-3 w-3" />
                                            </Button>
                                        </AlertDialogTrigger>
                                        <AlertDialogContent onClick={(e) => e.stopPropagation()}>
                                            <AlertDialogHeader>
                                                <AlertDialogTitle>Are you sure?</AlertDialogTitle>
                                                <AlertDialogDescription>
                                                    This action cannot be undone. This will permanently delete the budget item
                                                    "{budget.item_name}".
                                                </AlertDialogDescription>
                                            </AlertDialogHeader>
                                            <AlertDialogFooter>
                                                <AlertDialogCancel>Cancel</AlertDialogCancel>
                                                <AlertDialogAction
                                                    onClick={(e) => {
                                                        e.stopPropagation()
                                                        handleDelete(budget.id)
                                                    }}
                                                    className="bg-red-600 hover:bg-red-700"
                                                >
                                                    Delete
                                                </AlertDialogAction>
                                            </AlertDialogFooter>
                                        </AlertDialogContent>
                                    </AlertDialog>
                                )}
                            </div>
                            <div className="space-y-1">
                                <div className="flex justify-between text-sm">
                                    <span className="text-muted-foreground">Total:</span>
                                    <span>${budget.total_amount.toLocaleString()}</span>
                                </div>
                                <div className="flex justify-between text-sm font-medium">
                                    <span className="text-muted-foreground">Remaining:</span>
                                    <span className={remaining < 0 ? "text-red-600" : "text-green-600"}>
                                        ${remaining.toLocaleString()}
                                    </span>
                                </div>
                                <Progress value={(usedAmount / budget.total_amount) * 100} className="h-1.5 mt-2" />
                            </div>
                        </div>
                    )
                })}
            </div>

            <AlertDialog open={!!budgetToDelete} onOpenChange={(open) => !open && setBudgetToDelete(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Are you sure?</AlertDialogTitle>
                        <AlertDialogDescription>
                            This action cannot be undone. This will permanently delete the budget item.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                        <AlertDialogAction onClick={handleDelete} className="bg-red-600 hover:bg-red-700">
                            Delete
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    )
}
