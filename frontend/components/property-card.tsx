import { Card, CardContent, CardFooter, CardHeader } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Progress } from "@/components/ui/progress"
import { MapPin, Building2 } from "lucide-react"
import Link from "next/link"

interface PropertyCardProps {
    id: string
    title: string
    location: string
    type: string
    apy: number
    minInvestment: number
    totalRaised: number
    hardCap: number
    image: string
    status: "fundraising" | "active" | "sold_out" | "scheduled" | "paused"
}

export function PropertyCard({ property }: { property: PropertyCardProps }) {
    const progress = (property.totalRaised / property.hardCap) * 100

    const getStatusBadge = (status: string) => {
        switch (status) {
            case "scheduled": return { label: "Coming Soon", variant: "secondary" as const }
            case "fundraising": return { label: "Fundraising", variant: "default" as const }
            case "active": return { label: "Fundraising", variant: "default" as const }
            case "sold_out": return { label: "Sold Out", variant: "secondary" as const }
            case "paused": return { label: "Paused", variant: "outline" as const }
            default: return { label: status, variant: "outline" as const }
        }
    }

    const badge = getStatusBadge(property.status)

    return (
        <Card className="overflow-hidden flex flex-col">
            <div className="relative h-48 w-full">
                <img
                    src={property.image}
                    alt={property.title}
                    className="h-full w-full object-cover transition-transform hover:scale-105"
                />
                <Badge className="absolute left-2 top-2 bg-black/50 hover:bg-black/70 backdrop-blur-md">
                    {property.type}
                </Badge>
                <Badge className="absolute right-2 top-2" variant={badge.variant}>
                    {badge.label}
                </Badge>
            </div>
            <CardHeader className="p-4 pb-2">
                <div className="flex justify-between items-start">
                    <div>
                        <h3 className="font-semibold text-lg line-clamp-1">{property.title}</h3>
                        <div className="flex items-center text-sm text-muted-foreground mt-1">
                            <MapPin className="h-3 w-3 mr-1" />
                            {property.location}
                        </div>
                    </div>
                </div>
            </CardHeader>
            <CardContent className="p-4 pt-2 flex-1">
                <div className="grid grid-cols-2 gap-4 mb-4">
                    <div>
                        <p className="text-xs text-muted-foreground">APY</p>
                        <p className="font-bold text-green-600">{property.apy}%</p>
                    </div>
                    <div>
                        <p className="text-xs text-muted-foreground">Min Investment</p>
                        <p className="font-bold">${property.minInvestment}</p>
                    </div>
                </div>
                <div className="space-y-1">
                    <div className="flex justify-between text-xs">
                        <span>Raised: ${property.totalRaised.toLocaleString()}</span>
                        <span>{Math.round(progress)}%</span>
                    </div>
                    <Progress value={progress} className="h-2" />
                </div>
            </CardContent>
            <CardFooter className="p-4 pt-0">
                <Link href={`/investor/property/${property.id}`} className="w-full">
                    <Button className="w-full">View Details</Button>
                </Link>
            </CardFooter>
        </Card>
    )
}
