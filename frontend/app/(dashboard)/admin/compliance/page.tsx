"use client"

import { useState, useEffect, useMemo } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { Checkbox } from "@/components/ui/checkbox"
import { ScrollArea } from "@/components/ui/scroll-area"
import { MoreHorizontal, Search, ShieldBan, Lock, Unlock, Loader2, Globe, Wallet, X, Flag, Plus, ChevronDown, Check } from "lucide-react"
import { getUsers, getBlacklist, addToBlacklist, removeFromBlacklist, freezeUser, unfreezeUser, BlacklistEntry, setGlobalRestrictedCountries } from "@/lib/api"
import { toast } from "sonner"

interface User {
    id: number
    wallet_address: string
    email: string
    kyc_status: string
    kyc_verified_at: string | null
    country: string
    role: string
    is_frozen: boolean
    frozen_reason: string
    created_at: string
}

// ISO 3166-1 numeric country codes with names
const countryCodeMap: Record<number, { name: string; flag: string }> = {
    840: { name: "United States", flag: "🇺🇸" },
    156: { name: "China", flag: "🇨🇳" },
    643: { name: "Russia", flag: "🇷🇺" },
    392: { name: "Japan", flag: "🇯🇵" },
    826: { name: "United Kingdom", flag: "🇬🇧" },
    276: { name: "Germany", flag: "🇩🇪" },
    250: { name: "France", flag: "🇫🇷" },
    380: { name: "Italy", flag: "🇮🇹" },
    124: { name: "Canada", flag: "🇨🇦" },
    36: { name: "Australia", flag: "🇦🇺" },
    410: { name: "South Korea", flag: "🇰🇷" },
    356: { name: "India", flag: "🇮🇳" },
    76: { name: "Brazil", flag: "🇧🇷" },
    484: { name: "Mexico", flag: "🇲🇽" },
    408: { name: "North Korea", flag: "🇰🇵" },
    364: { name: "Iran", flag: "🇮🇷" },
    192: { name: "Cuba", flag: "🇨🇺" },
    760: { name: "Syria", flag: "🇸🇾" },
    112: { name: "Belarus", flag: "🇧🇾" },
    862: { name: "Venezuela", flag: "🇻🇪" },
    344: { name: "Hong Kong", flag: "🇭🇰" },
    702: { name: "Singapore", flag: "🇸🇬" },
    158: { name: "Taiwan", flag: "🇹🇼" },
    528: { name: "Netherlands", flag: "🇳🇱" },
    756: { name: "Switzerland", flag: "🇨🇭" },
    682: { name: "Saudi Arabia", flag: "🇸🇦" },
    784: { name: "UAE", flag: "🇦🇪" },
}

// Country code mappings for legacy blacklist display
const countryNames: Record<string, string> = {
    IR: "Iran",
    KP: "North Korea",
    CU: "Cuba",
    SY: "Syria",
    RU: "Russia",
    BY: "Belarus",
    VE: "Venezuela",
    US: "United States",
    CN: "China",
    UK: "United Kingdom",
}

// Format date helper
const formatDate = (dateStr: string | null) => {
    if (!dateStr) return "-"
    const date = new Date(dateStr)
    return date.toLocaleDateString("zh-CN", {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit"
    })
}

export default function CompliancePage() {
    const [searchTerm, setSearchTerm] = useState("")
    const [users, setUsers] = useState<User[]>([])
    const [loading, setLoading] = useState(true)
    const [blacklist, setBlacklist] = useState<BlacklistEntry[]>([])
    const [blacklistLoading, setBlacklistLoading] = useState(true)

    // Wallet address blocking
    const [addressInput, setAddressInput] = useState("")
    const [blockingAddress, setBlockingAddress] = useState(false)

    // Country restriction - multi-select
    const [selectedCountries, setSelectedCountries] = useState<number[]>([])
    const [countrySearchTerm, setCountrySearchTerm] = useState("")
    const [countryPickerOpen, setCountryPickerOpen] = useState(false)
    const [blockingCountry, setBlockingCountry] = useState(false)
    const [restrictedCountries, setRestrictedCountries] = useState<number[]>([])

    // Filter countries based on search
    const filteredCountries = useMemo(() => {
        const search = countrySearchTerm.toLowerCase()
        return Object.entries(countryCodeMap)
            .filter(([code, info]) => {
                // Already restricted - don't show
                if (restrictedCountries.includes(parseInt(code))) return false
                // Filter by search
                return info.name.toLowerCase().includes(search) || code.includes(search)
            })
            .sort((a, b) => a[1].name.localeCompare(b[1].name))
    }, [countrySearchTerm, restrictedCountries])

    useEffect(() => {
        loadUsers()
        loadBlacklist()
    }, [])

    const loadUsers = async () => {
        try {
            const data = await getUsers()
            setUsers(data)
        } catch (error) {
            console.error("Failed to load users", error)
            toast.error("Failed to load users")
        } finally {
            setLoading(false)
        }
    }

    const loadBlacklist = async () => {
        try {
            const data = await getBlacklist()
            setBlacklist(data)
        } catch (error) {
            console.error("Failed to load blacklist", error)
            toast.error("Failed to load blacklist")
        } finally {
            setBlacklistLoading(false)
        }
    }

    // Block wallet address
    const handleBlockAddress = async () => {
        if (!addressInput.trim()) {
            toast.error("Please enter a wallet address")
            return
        }

        // Validate it looks like an address
        if (!addressInput.startsWith("0x") || addressInput.length !== 42) {
            toast.error("Please enter a valid wallet address (0x...)")
            return
        }

        setBlockingAddress(true)
        try {
            await addToBlacklist(addressInput.trim())
            toast.success("Wallet address blocked")
            setAddressInput("")
            loadBlacklist()
        } catch (error: unknown) {
            console.error("Failed to block address", error)
            const errMsg = (error as { response?: { data?: { error?: string } } })?.response?.data?.error || "Failed to block address"
            toast.error(errMsg)
        } finally {
            setBlockingAddress(false)
        }
    }

    // Toggle country selection
    const toggleCountrySelection = (code: number) => {
        if (selectedCountries.includes(code)) {
            setSelectedCountries(selectedCountries.filter(c => c !== code))
        } else {
            setSelectedCountries([...selectedCountries, code])
        }
    }

    // Block countries (on-chain compliance) - batch
    const handleBlockCountries = async () => {
        if (selectedCountries.length === 0) {
            toast.error("Please select at least one country")
            return
        }

        setBlockingCountry(true)
        try {
            await setGlobalRestrictedCountries(selectedCountries, 'add')
            const names = selectedCountries.map(code => countryCodeMap[code]?.name || `${code}`).join(', ')
            toast.success(`${selectedCountries.length} countries added to restrictions: ${names}`)
            setRestrictedCountries([...restrictedCountries, ...selectedCountries])
            setSelectedCountries([])
            setCountryPickerOpen(false)
        } catch (error: unknown) {
            console.error("Failed to restrict countries", error)
            const errMsg = (error as { response?: { data?: { error?: string } } })?.response?.data?.error || "Failed to restrict countries"
            toast.error(errMsg)
        } finally {
            setBlockingCountry(false)
        }
    }

    // Remove country restriction
    const handleRemoveCountryRestriction = async (countryCode: number) => {
        try {
            await setGlobalRestrictedCountries([countryCode], 'remove')
            const countryInfo = countryCodeMap[countryCode]
            toast.success(`${countryInfo?.flag} ${countryInfo?.name} removed from restrictions`)
            setRestrictedCountries(restrictedCountries.filter(c => c !== countryCode))
        } catch (error) {
            console.error("Failed to remove country restriction", error)
            toast.error("Failed to remove country restriction")
        }
    }

    const handleUnblock = async (entry: BlacklistEntry) => {
        try {
            await removeFromBlacklist(entry.id)
            toast.success("Entity removed from blacklist")
            loadBlacklist()
        } catch (error) {
            console.error("Failed to remove from blacklist", error)
            toast.error("Failed to remove from blacklist")
        }
    }

    const handleFreeze = async (user: User) => {
        try {
            await freezeUser(user.wallet_address, "Admin action")
            toast.success("Account frozen")
            loadUsers()
        } catch (error) {
            console.error("Failed to freeze user", error)
            toast.error("Failed to freeze account")
        }
    }

    const handleUnfreeze = async (user: User) => {
        try {
            await unfreezeUser(user.wallet_address)
            toast.success("Account unfrozen")
            loadUsers()
        } catch (error) {
            console.error("Failed to unfreeze user", error)
            toast.error("Failed to unfreeze account")
        }
    }

    const formatBlacklistValue = (entry: BlacklistEntry) => {
        if (entry.type === "country") {
            const name = countryNames[entry.value] || entry.value
            return `${entry.value} (${name})`
        }
        // Truncate wallet addresses for display
        if (entry.value.length > 12) {
            return `${entry.value.slice(0, 6)}...${entry.value.slice(-4)}`
        }
        return entry.value
    }

    const filteredUsers = users.filter(user =>
        user.wallet_address.toLowerCase().includes(searchTerm.toLowerCase()) ||
        user.email.toLowerCase().includes(searchTerm.toLowerCase()) ||
        user.id.toString().includes(searchTerm)
    )

    // Filter blacklist to only show wallet addresses (not countries)
    const addressBlacklist = blacklist.filter(entry => entry.type === "wallet" || entry.type === "address" || (entry.value.startsWith("0x") && entry.value.length === 42))

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">User & Compliance</h2>
            </div>

            <div className="grid gap-4 md:grid-cols-7">
                {/* User Table */}
                <Card className="col-span-4">
                    <CardHeader>
                        <CardTitle>User Database</CardTitle>
                        <div className="relative">
                            <Search className="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
                            <Input
                                placeholder="Search by wallet, email, or ID..."
                                className="pl-8"
                                value={searchTerm}
                                onChange={(e) => setSearchTerm(e.target.value)}
                            />
                        </div>
                    </CardHeader>
                    <CardContent>
                        {loading ? (
                            <div className="flex justify-center p-4">
                                <Loader2 className="h-6 w-6 animate-spin" />
                            </div>
                        ) : (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Wallet / Email</TableHead>
                                        <TableHead>KYC</TableHead>
                                        <TableHead>创建时间</TableHead>
                                        <TableHead>KYC认证时间</TableHead>
                                        <TableHead>状态</TableHead>
                                        <TableHead></TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {filteredUsers.map((user) => (
                                        <TableRow key={user.id}>
                                            <TableCell>
                                                <div className="font-mono text-xs">
                                                    {user.wallet_address}
                                                </div>
                                                <div className="text-xs text-muted-foreground">{user.email}</div>
                                            </TableCell>
                                            <TableCell>
                                                <Badge variant={user.kyc_status === "verified" ? "default" : "secondary"}>
                                                    {user.kyc_status}
                                                </Badge>
                                            </TableCell>
                                            <TableCell className="text-xs text-muted-foreground">
                                                {formatDate(user.created_at)}
                                            </TableCell>
                                            <TableCell className="text-xs text-muted-foreground">
                                                {formatDate(user.kyc_verified_at)}
                                            </TableCell>
                                            <TableCell>
                                                {user.is_frozen ? (
                                                    <Badge variant="destructive">Frozen</Badge>
                                                ) : (
                                                    <Badge variant="outline">Active</Badge>
                                                )}
                                            </TableCell>
                                            <TableCell>
                                                <DropdownMenu>
                                                    <DropdownMenuTrigger asChild>
                                                        <Button variant="ghost" className="h-8 w-8 p-0">
                                                            <MoreHorizontal className="h-4 w-4" />
                                                        </Button>
                                                    </DropdownMenuTrigger>
                                                    <DropdownMenuContent align="end">
                                                        <DropdownMenuLabel>Actions</DropdownMenuLabel>
                                                        <DropdownMenuSeparator />
                                                        {user.is_frozen ? (
                                                            <DropdownMenuItem onClick={() => handleUnfreeze(user)}>
                                                                <Unlock className="mr-2 h-4 w-4" />
                                                                Unfreeze Account
                                                            </DropdownMenuItem>
                                                        ) : (
                                                            <DropdownMenuItem onClick={() => handleFreeze(user)}>
                                                                <Lock className="mr-2 h-4 w-4" />
                                                                Freeze Account
                                                            </DropdownMenuItem>
                                                        )}
                                                        <DropdownMenuItem className="text-red-600" onClick={() => {
                                                            setAddressInput(user.wallet_address)
                                                        }}>
                                                            <ShieldBan className="mr-2 h-4 w-4" />
                                                            Add to Blacklist
                                                        </DropdownMenuItem>
                                                    </DropdownMenuContent>
                                                </DropdownMenu>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                    {filteredUsers.length === 0 && (
                                        <TableRow>
                                            <TableCell colSpan={6} className="text-center text-muted-foreground">
                                                No users found
                                            </TableCell>
                                        </TableRow>
                                    )}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>

                {/* Right Column - Blacklist & Country Restrictions */}
                <div className="col-span-3 space-y-4">
                    {/* Country Restrictions (On-Chain) */}
                    <Card>
                        <CardHeader className="pb-3">
                            <div className="flex items-center gap-2">
                                <Globe className="h-5 w-5 text-blue-500" />
                                <CardTitle className="text-lg">Country Restrictions</CardTitle>
                            </div>
                            <CardDescription>
                                On-chain compliance - blocked countries cannot trade tokens
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            {/* Multi-select Country Picker */}
                            <Popover open={countryPickerOpen} onOpenChange={setCountryPickerOpen}>
                                <PopoverTrigger asChild>
                                    <Button variant="outline" className="w-full justify-between" role="combobox">
                                        <span className="flex items-center gap-2">
                                            <Globe className="h-4 w-4" />
                                            {selectedCountries.length === 0
                                                ? "Select countries to restrict..."
                                                : `${selectedCountries.length} countries selected`}
                                        </span>
                                        <ChevronDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                                    </Button>
                                </PopoverTrigger>
                                <PopoverContent className="w-80 p-0" align="start">
                                    <div className="p-3 border-b">
                                        <div className="relative">
                                            <Search className="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
                                            <Input
                                                placeholder="Search countries or codes..."
                                                value={countrySearchTerm}
                                                onChange={(e) => setCountrySearchTerm(e.target.value)}
                                                className="pl-8"
                                            />
                                        </div>
                                    </div>
                                    <ScrollArea className="h-[200px]">
                                        <div className="p-2 space-y-1">
                                            {filteredCountries.length === 0 ? (
                                                <p className="text-sm text-muted-foreground text-center py-4">
                                                    No countries found
                                                </p>
                                            ) : (
                                                filteredCountries.map(([code, info]) => {
                                                    const numericCode = parseInt(code)
                                                    const isSelected = selectedCountries.includes(numericCode)
                                                    return (
                                                        <div
                                                            key={code}
                                                            className={`flex items-center gap-2 p-2 rounded cursor-pointer hover:bg-accent ${isSelected ? 'bg-accent' : ''}`}
                                                            onClick={() => toggleCountrySelection(numericCode)}
                                                        >
                                                            <Checkbox checked={isSelected} />
                                                            <span className="text-lg">{info.flag}</span>
                                                            <span className="flex-1 text-sm">{info.name}</span>
                                                            <span className="text-xs text-muted-foreground">({code})</span>
                                                        </div>
                                                    )
                                                })
                                            )}
                                        </div>
                                    </ScrollArea>
                                    {selectedCountries.length > 0 && (
                                        <div className="p-3 border-t flex justify-between items-center">
                                            <span className="text-sm text-muted-foreground">
                                                {selectedCountries.length} selected
                                            </span>
                                            <Button
                                                size="sm"
                                                variant="destructive"
                                                onClick={handleBlockCountries}
                                                disabled={blockingCountry}
                                            >
                                                {blockingCountry ? (
                                                    <Loader2 className="h-4 w-4 animate-spin mr-2" />
                                                ) : (
                                                    <Plus className="h-4 w-4 mr-2" />
                                                )}
                                                Add to Restrictions
                                            </Button>
                                        </div>
                                    )}
                                </PopoverContent>
                            </Popover>

                            {/* Restricted Countries List */}
                            <div className="space-y-2">
                                <h4 className="text-sm font-medium flex items-center gap-2">
                                    <Flag className="h-4 w-4" />
                                    Restricted Countries ({restrictedCountries.length})
                                </h4>
                                {restrictedCountries.length === 0 ? (
                                    <p className="text-sm text-muted-foreground text-center py-3 border rounded-lg border-dashed">
                                        No countries restricted
                                    </p>
                                ) : (
                                    <div className="space-y-1 max-h-[160px] overflow-y-auto">
                                        {restrictedCountries.map((code) => {
                                            const info = countryCodeMap[code]
                                            return (
                                                <div key={code} className="flex items-center justify-between p-2 border rounded bg-red-50 dark:bg-red-950/20">
                                                    <div className="flex items-center gap-2">
                                                        <span className="text-lg">{info?.flag || "🏳️"}</span>
                                                        <span className="text-sm font-medium">{info?.name || `Country ${code}`}</span>
                                                        <span className="text-xs text-muted-foreground">({code})</span>
                                                    </div>
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        className="h-6 w-6 p-0 text-red-500 hover:text-red-700"
                                                        onClick={() => handleRemoveCountryRestriction(code)}
                                                    >
                                                        <X className="h-4 w-4" />
                                                    </Button>
                                                </div>
                                            )
                                        })}
                                    </div>
                                )}
                            </div>
                        </CardContent>
                    </Card>

                    {/* Wallet Address Blacklist */}
                    <Card>
                        <CardHeader className="pb-3">
                            <div className="flex items-center gap-2">
                                <Wallet className="h-5 w-5 text-orange-500" />
                                <CardTitle className="text-lg">Address Blacklist</CardTitle>
                            </div>
                            <CardDescription>
                                Block specific wallet addresses from platform access
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="flex gap-2">
                                <Input
                                    placeholder="Enter wallet address (0x...)"
                                    value={addressInput}
                                    onChange={(e) => setAddressInput(e.target.value)}
                                    onKeyDown={(e) => e.key === "Enter" && handleBlockAddress()}
                                    className="font-mono text-sm"
                                />
                                <Button
                                    variant="destructive"
                                    size="icon"
                                    onClick={handleBlockAddress}
                                    disabled={blockingAddress}
                                >
                                    {blockingAddress ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
                                </Button>
                            </div>

                            {/* Blocked Addresses List */}
                            <div className="space-y-2">
                                <h4 className="text-sm font-medium flex items-center gap-2">
                                    <ShieldBan className="h-4 w-4" />
                                    Blocked Addresses ({addressBlacklist.length})
                                </h4>
                                {blacklistLoading ? (
                                    <div className="flex justify-center p-4">
                                        <Loader2 className="h-5 w-5 animate-spin" />
                                    </div>
                                ) : addressBlacklist.length === 0 ? (
                                    <p className="text-sm text-muted-foreground text-center py-3 border rounded-lg border-dashed">
                                        No addresses blocked
                                    </p>
                                ) : (
                                    <div className="space-y-1 max-h-[160px] overflow-y-auto">
                                        {addressBlacklist.map((entry) => (
                                            <div key={entry.id} className="flex items-center justify-between p-2 border rounded bg-orange-50 dark:bg-orange-950/20">
                                                <div className="flex items-center gap-2">
                                                    <ShieldBan className="h-4 w-4 text-orange-500" />
                                                    <span className="text-sm font-mono" title={entry.value}>
                                                        {formatBlacklistValue(entry)}
                                                    </span>
                                                </div>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    className="h-6 w-6 p-0 text-orange-500 hover:text-orange-700"
                                                    onClick={() => handleUnblock(entry)}
                                                >
                                                    <X className="h-4 w-4" />
                                                </Button>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </div>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </div>
    )
}
