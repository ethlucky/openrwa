import { AssetDeployed } from '../generated/RWAAssetFactory/RWAAssetFactory'
import { Property } from '../generated/schema'
import { RealEstateToken as RealEstateTokenTemplate } from '../generated/templates'
import { Address, BigInt } from '@graphprotocol/graph-ts'

export function handleAssetDeployed(event: AssetDeployed): void {
    // Create new Property entity
    let property = new Property(event.params.tokenAddress.toHexString())

    property.symbol = event.params.symbol
    property.name = event.params.name
    property.owner = event.params.owner
    property.totalSupply = BigInt.zero()
    property.currentNAV = BigInt.zero()
    property.holdersCount = 0
    property.isPaused = false
    property.deployedAt = event.params.timestamp

    property.save()

    // Start indexing this token
    RealEstateTokenTemplate.create(event.params.tokenAddress)
}
