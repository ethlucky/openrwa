"use client"

import { EnrichedAsset } from "@/lib/asset-helper"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { ScrollArea } from "@/components/ui/scroll-area"
import { Activity, Users } from "lucide-react"

interface ActivityFeedProps {
    asset: EnrichedAsset
}

export function ActivityFeed({ asset }: ActivityFeedProps) {
    return (
        <div className="space-y-6">
            <h3 className="text-xl font-semibold flex items-center gap-2">
                <Activity className="h-5 w-5" />
                On-Chain Activity
            </h3>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                {/* Holders Stat */}
                <div className="md:col-span-1 bg-muted/30 rounded-xl p-6 border flex flex-col items-center justify-center text-center">
                    <div className="p-3 bg-primary/10 rounded-full mb-3">
                        <Users className="h-6 w-6 text-primary" />
                    </div>
                    <p className="text-3xl font-bold">{asset.holders_count}</p>
                    <p className="text-sm text-muted-foreground">Current Holders</p>
                </div>

                {/* Recent Transactions */}
                <div className="md:col-span-2 border rounded-xl overflow-hidden">
                    <div className="bg-muted/50 px-4 py-3 border-b">
                        <h4 className="font-medium text-sm">Recent Transactions</h4>
                    </div>
                    <ScrollArea className="h-[200px]">
                        <div className="divide-y">
                            {asset.recent_transactions.map((tx, i) => (
                                <div key={i} className="flex items-center justify-between p-4 hover:bg-muted/30 transition-colors">
                                    <div className="flex items-center gap-3">
                                        <Avatar className="h-8 w-8">
                                            <AvatarImage src={`https://avatar.vercel.sh/${tx.user}`} />
                                            <AvatarFallback>U</AvatarFallback>
                                        </Avatar>
                                        <div>
                                            <p className="text-sm font-medium">
                                                User <span className="font-mono text-muted-foreground">{tx.user}</span>
                                            </p>
                                            <p className="text-xs text-muted-foreground">minted {tx.amount} Tokens</p>
                                        </div>
                                    </div>
                                    <span className="text-xs text-muted-foreground">{tx.time}</span>
                                </div>
                            ))}
                        </div>
                    </ScrollArea>
                </div>
            </div>
        </div>
    )
}
