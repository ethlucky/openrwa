"use client"

import { EnrichedAsset } from "@/lib/asset-helper"
import { ShieldCheck, FileText, ExternalLink, Building } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"

interface LegalTrustProps {
    asset: EnrichedAsset
}

export function LegalTrust({ asset }: LegalTrustProps) {
    return (
        <div className="space-y-6">
            <h3 className="text-xl font-semibold flex items-center gap-2">
                <ShieldCheck className="h-6 w-6 text-blue-600" />
                Legal Structure & Trust
            </h3>

            {/* SPV Info */}
            <div className="bg-blue-50 dark:bg-blue-900/10 border border-blue-100 dark:border-blue-900/30 rounded-xl p-6">
                <div className="flex items-start gap-4">
                    <div className="p-3 bg-white dark:bg-blue-900/30 rounded-lg">
                        <Building className="h-6 w-6 text-blue-600" />
                    </div>
                    <div>
                        <h4 className="font-semibold text-lg">SPV Structure</h4>
                        <p className="text-sm text-muted-foreground mt-1">
                            This asset is held by a dedicated Special Purpose Vehicle (SPV), ensuring legal isolation and protection for token holders.
                        </p>
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
                            <div>
                                <p className="text-xs text-muted-foreground uppercase tracking-wider">Entity Name</p>
                                <p className="font-medium">{asset.spv_name}</p>
                            </div>
                            <div>
                                <p className="text-xs text-muted-foreground uppercase tracking-wider">Registration No.</p>
                                <p className="font-medium">{asset.spv_reg_no}</p>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            {/* Documents */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-4">
                    <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">Key Documents</h4>
                    <div className="space-y-2">
                        {asset.attestation_url && (
                            <Card className="flex items-center justify-between p-3 hover:bg-muted/50 transition-colors cursor-pointer group"
                                onClick={() => window.open(asset.attestation_url, '_blank')}>
                                <div className="flex items-center gap-3">
                                    <FileText className="h-4 w-4 text-muted-foreground group-hover:text-primary transition-colors" />
                                    <div>
                                        <p className="text-sm font-medium">Proof of Custody</p>
                                        <p className="text-xs text-muted-foreground">Trust • Arweave</p>
                                    </div>
                                </div>
                                <ExternalLink className="h-4 w-4 text-muted-foreground opacity-0 group-hover:opacity-100 transition-opacity" />
                            </Card>
                        )}
                    </div>
                </div>

                <div className="space-y-4">
                    <h4 className="font-medium text-sm text-muted-foreground uppercase tracking-wider">On-Chain Contracts</h4>
                    <div className="space-y-2">
                        {asset.token_address && (
                            <Card className="p-4 flex items-center justify-between">
                                <div>
                                    <p className="text-sm font-medium">Token Contract</p>
                                    <p className="text-xs text-muted-foreground font-mono mt-1">
                                        {asset.token_address?.slice(0, 6)}...{asset.token_address?.slice(-4)}
                                    </p>
                                </div>
                                <Button variant="outline" size="sm" className="gap-2" asChild>
                                    <a href={`https://etherscan.io/address/${asset.token_address}`} target="_blank" rel="noreferrer">
                                        Etherscan <ExternalLink className="h-3 w-3" />
                                    </a>
                                </Button>
                            </Card>
                        )}
                    </div>
                </div>
            </div>
        </div>
    )
}
