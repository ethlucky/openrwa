"use client"

import { EnrichedAsset } from "@/lib/asset-helper"
import { Separator } from "@/components/ui/separator"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"

interface FinancialsBreakdownProps {
    asset: EnrichedAsset
}

export function FinancialsBreakdown({ asset }: FinancialsBreakdownProps) {
    const costs = [
        { label: "Purchase Price", value: asset.purchase_price },
        { label: "Renovation Reserve", value: asset.renovation_reserve },
        { label: "Operating Reserve", value: asset.operating_reserve },
        { label: "Listing & Admin Fee", value: asset.admin_fee },
    ]

    const totalRaise = costs.reduce((acc, curr) => acc + curr.value, 0)

    return (
        <div className="space-y-8">
            <h3 className="text-xl font-semibold">Financial Breakdown</h3>

            {/* Total Raise Breakdown */}
            <div className="space-y-4">
                <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">Total Raise Allocation</h4>
                <div className="bg-muted/30 rounded-xl p-6 border">
                    <div className="space-y-3">
                        {costs.map((cost, i) => (
                            <div key={i} className="flex justify-between items-center text-sm">
                                <span>{cost.label}</span>
                                <span className="font-medium">${cost.value.toLocaleString()}</span>
                            </div>
                        ))}
                        <Separator className="my-2" />
                        <div className="flex justify-between items-center font-bold text-lg">
                            <span>Total Raise</span>
                            <span>${totalRaise.toLocaleString()}</span>
                        </div>
                    </div>

                    {/* Visual Bar */}
                    <div className="flex h-4 w-full rounded-full overflow-hidden mt-6">
                        <div className="h-full bg-blue-500" style={{ width: `${(asset.purchase_price / totalRaise) * 100}%` }} title="Purchase Price" />
                        <div className="h-full bg-orange-500" style={{ width: `${(asset.renovation_reserve / totalRaise) * 100}%` }} title="Renovation" />
                        <div className="h-full bg-green-500" style={{ width: `${(asset.operating_reserve / totalRaise) * 100}%` }} title="Reserves" />
                        <div className="h-full bg-purple-500" style={{ width: `${(asset.admin_fee / totalRaise) * 100}%` }} title="Fees" />
                    </div>
                    <div className="flex gap-4 mt-2 text-xs text-muted-foreground justify-center">
                        <div className="flex items-center gap-1"><div className="w-2 h-2 rounded-full bg-blue-500" /> Purchase</div>
                        <div className="flex items-center gap-1"><div className="w-2 h-2 rounded-full bg-orange-500" /> Renovation</div>
                        <div className="flex items-center gap-1"><div className="w-2 h-2 rounded-full bg-green-500" /> Reserves</div>
                        <div className="flex items-center gap-1"><div className="w-2 h-2 rounded-full bg-purple-500" /> Fees</div>
                    </div>
                </div>
            </div>

            {/* Pro Forma */}
            <div className="space-y-4">
                <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">Pro Forma (Annual)</h4>
                <div className="border rounded-xl overflow-hidden">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Item</TableHead>
                                <TableHead className="text-right">Amount</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            <TableRow>
                                <TableCell className="font-medium">Gross Rental Income</TableCell>
                                <TableCell className="text-right text-green-600">+${asset.annual_rent.toLocaleString()}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell>Operating Expenses (Tax, Insurance, Mgmt)</TableCell>
                                <TableCell className="text-right text-red-600">-${asset.annual_expenses.toLocaleString()}</TableCell>
                            </TableRow>
                            <TableRow className="bg-muted/50 font-bold">
                                <TableCell>Net Operating Income (NOI)</TableCell>
                                <TableCell className="text-right">${asset.noi.toLocaleString()}</TableCell>
                            </TableRow>
                        </TableBody>
                    </Table>
                </div>
            </div>

            {/* Tokenomics */}
            <div className="space-y-4">
                <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">Tokenomics</h4>
                <div className="border rounded-xl overflow-hidden">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Parameter</TableHead>
                                <TableHead className="text-right">Value</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            <TableRow>
                                <TableCell className="font-medium">Token Name</TableCell>
                                <TableCell className="text-right">{asset.tokenomics?.token_name || asset.name}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">Token Symbol</TableCell>
                                <TableCell className="text-right">{asset.tokenomics?.token_symbol || asset.symbol}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">Decimals</TableCell>
                                <TableCell className="text-right">{asset.tokenomics?.decimals || 18}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">Total Supply</TableCell>
                                <TableCell className="text-right">{asset.tokenomics?.total_supply ? parseInt(asset.tokenomics.total_supply).toLocaleString() : '0'}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">Hard Cap</TableCell>
                                <TableCell className="text-right">${asset.tokenomics?.hard_cap ? parseFloat(asset.tokenomics.hard_cap).toLocaleString() : '0'}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">Soft Cap</TableCell>
                                <TableCell className="text-right">${asset.tokenomics?.soft_cap ? parseFloat(asset.tokenomics.soft_cap).toLocaleString() : '0'}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">Token Price</TableCell>
                                <TableCell className="text-right">${asset.tokenomics?.token_price ? parseFloat(asset.tokenomics.token_price).toLocaleString() : '0'}</TableCell>
                            </TableRow>
                            <TableRow>
                                <TableCell className="font-medium">NAV</TableCell>
                                <TableCell className="text-right">${asset.tokenomics?.nav ? parseFloat(asset.tokenomics.nav).toLocaleString() : '0'}</TableCell>
                            </TableRow>
                        </TableBody>
                    </Table>
                </div>
            </div>
        </div>
    )
}
