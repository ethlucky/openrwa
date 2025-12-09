"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { LayoutDashboard, ShoppingBag, PieChart, User, FileText, Shield, Wallet, Users, FileStack, DollarSign, ScrollText } from "lucide-react"

export function Sidebar() {
    const pathname = usePathname()
    // Pathname does not contain locale prefix with localePrefix: 'never'
    // e.g. /issuer -> issuer
    const segments = pathname?.split('/') || []
    const role = segments[1] // [0]='', [1]='issuer'

    const links = {
        investor: [
            { name: "Dashboard", href: "/investor", icon: LayoutDashboard },
            { name: "Marketplace", href: "/investor/marketplace", icon: ShoppingBag },
            { name: "Portfolio", href: "/investor/portfolio", icon: PieChart },
            { name: "Dividend History", href: "/investor/history", icon: ScrollText },
            { name: "Profile", href: "/investor/profile", icon: User },
        ],
        issuer: [
            { name: "Issuance", href: "/issuer", icon: LayoutDashboard },
            { name: "Assets", href: "/issuer/assets", icon: FileText },
            { name: "Expenses", href: "/issuer/expenses", icon: DollarSign },
            { name: "Cap Table", href: "/issuer/captable", icon: Users },
            { name: "Reports", href: "/issuer/reports", icon: FileText },
        ],
        admin: [
            { name: "Overview", href: "/admin", icon: LayoutDashboard },
            { name: "Management", href: "/admin/management", icon: FileStack },
            { name: "Approvals", href: "/admin/approvals", icon: Shield },
            { name: "Compliance", href: "/admin/compliance", icon: Shield },
        ],
        custodian: [
            { name: "Overview", href: "/custodian", icon: LayoutDashboard },
            { name: "Verification", href: "/custodian/verification", icon: Shield },
            { name: "Custody Assets", href: "/custodian/assets", icon: FileText },
            { name: "Escrow", href: "/custodian/escrow", icon: Wallet },
            { name: "Reimbursements", href: "/custodian/reimbursements", icon: FileStack },
            { name: "Other Expenses", href: "/custodian/expenses", icon: DollarSign },
            { name: "Proof of Reserve", href: "/custodian/por", icon: Shield },
        ],
    }

    const currentLinks = links[role as keyof typeof links] || []

    const roleNames: Record<string, string> = {
        investor: "Investor Portal",
        issuer: "Issuer Portal",
        admin: "Admin Console",
        custodian: "Custodian Portal"
    }

    const isActive = (href: string) => {
        if (!pathname) return false
        if (pathname === href) return true
        // For root paths (e.g. /custodian), only exact match
        if (href === `/${role}`) return false
        // For sub-paths, allow prefix match
        return pathname.startsWith(`${href}/`)
    }

    return (
        <div className="pb-12 w-64 border-r min-h-screen bg-card">
            <div className="space-y-4 py-4">
                <div className="px-3 py-2">
                    <h2 className="mb-2 px-4 text-lg font-semibold tracking-tight capitalize">
                        {roleNames[role] || role}
                    </h2>
                    <div className="space-y-1">
                        {currentLinks.map((link) => (
                            <Button
                                key={link.href}
                                variant={isActive(link.href) ? "secondary" : "ghost"}
                                className="w-full justify-start"
                                asChild
                            >
                                <Link href={link.href}>
                                    <link.icon className="mr-2 h-4 w-4" />
                                    {link.name}
                                </Link>
                            </Button>
                        ))}
                    </div>
                </div>
            </div>
        </div>
    )
}
