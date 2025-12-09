"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import { Upload, History, RefreshCw } from "lucide-react"

const history = [
    { id: 1, date: "2023-10-01", balance: "$5,000,000.00", document: "Stmt_Oct23.pdf", status: "verified", tx: "0x123...abc" },
    { id: 2, date: "2023-09-01", balance: "$4,850,000.00", document: "Stmt_Sep23.pdf", status: "verified", tx: "0x456...def" },
    { id: 3, date: "2023-08-01", balance: "$4,200,000.00", document: "Stmt_Aug23.pdf", status: "verified", tx: "0x789...ghi" },
]

export default function ProofOfReservePage() {
    const [balance, setBalance] = useState("")
    const [date, setDate] = useState("")

    const handleUpdate = () => {
        console.log("Updating PoR", { balance, date })
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Proof of Reserve</h2>
                <Dialog>
                    <DialogTrigger asChild>
                        <Button>
                            <RefreshCw className="mr-2 h-4 w-4" />
                            Update Reserves
                        </Button>
                    </DialogTrigger>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>Update Reserve Data</DialogTitle>
                            <DialogDescription>
                                Upload the latest bank statement and push the balance to the Oracle.
                            </DialogDescription>
                        </DialogHeader>
                        <div className="grid gap-4 py-4">
                            <div className="grid grid-cols-4 items-center gap-4">
                                <Label htmlFor="date" className="text-right">
                                    Snapshot Date
                                </Label>
                                <Input
                                    id="date"
                                    type="date"
                                    value={date}
                                    onChange={(e) => setDate(e.target.value)}
                                    className="col-span-3"
                                />
                            </div>
                            <div className="grid grid-cols-4 items-center gap-4">
                                <Label htmlFor="balance" className="text-right">
                                    Bank Balance
                                </Label>
                                <Input
                                    id="balance"
                                    placeholder="5000000.00"
                                    value={balance}
                                    onChange={(e) => setBalance(e.target.value)}
                                    className="col-span-3"
                                />
                            </div>
                            <div className="grid grid-cols-4 items-center gap-4">
                                <Label className="text-right">Statement</Label>
                                <div className="col-span-3 border-2 border-dashed rounded-md p-4 flex flex-col items-center justify-center text-xs text-muted-foreground cursor-pointer hover:bg-muted">
                                    <Upload className="h-4 w-4 mb-1" />
                                    Upload PDF (Bank Stamped)
                                </div>
                            </div>
                        </div>
                        <DialogFooter>
                            <Button onClick={handleUpdate} className="w-full">
                                Push to Oracle
                            </Button>
                        </DialogFooter>
                    </DialogContent>
                </Dialog>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        <History className="h-5 w-5" />
                        Reserve History
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Date</TableHead>
                                <TableHead>Bank Balance (USD)</TableHead>
                                <TableHead>Document</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead className="text-right">Tx Hash</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {history.map((item) => (
                                <TableRow key={item.id}>
                                    <TableCell>{item.date}</TableCell>
                                    <TableCell className="font-mono font-medium">{item.balance}</TableCell>
                                    <TableCell className="text-blue-600 underline cursor-pointer">{item.document}</TableCell>
                                    <TableCell>
                                        <Badge variant="outline" className="text-green-600 border-green-600 bg-green-50">
                                            {item.status}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-right font-mono text-xs text-muted-foreground">
                                        {item.tx}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </div>
    )
}
