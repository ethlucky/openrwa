import { Transfer, DocumentUpdated, Paused, Unpaused } from '../generated/templates/RealEstateToken/RealEstateToken'
import { Property, User, TokenBalance, Transfer as TransferEntity, Document } from '../generated/schema'
import { BigInt, Address } from '@graphprotocol/graph-ts'

const ZERO_ADDRESS = '0x0000000000000000000000000000000000000000'

export function handleTransfer(event: Transfer): void {
    let property = Property.load(event.address.toHexString())
    if (!property) return

    let from = event.params.from.toHexString()
    let to = event.params.to.toHexString()
    let amount = event.params.value

    // Update or create User entities
    if (from != ZERO_ADDRESS) {
        let fromUser = getOrCreateUser(from)
        updateBalance(fromUser, property, amount, false) // decrease
    } else {
        // Mint event
        property.totalSupply = property.totalSupply.plus(amount)
    }

    if (to != ZERO_ADDRESS) {
        let toUser = getOrCreateUser(to)
        updateBalance(toUser, property, amount, true) // increase
    } else {
        // Burn event
        property.totalSupply = property.totalSupply.minus(amount)
    }

    property.save()

    // Create Transfer record
    let transferId = event.transaction.hash.toHexString() + '-' + event.logIndex.toString()
    let transfer = new TransferEntity(transferId)
    transfer.property = property.id
    transfer.from = from
    transfer.to = to
    transfer.amount = amount
    transfer.timestamp = event.block.timestamp
    transfer.blockNumber = event.block.number
    transfer.txHash = event.transaction.hash
    transfer.save()

    // Update holders count
    updateHoldersCount(property)
}

export function handleDocumentUpdated(event: DocumentUpdated): void {
    let property = Property.load(event.address.toHexString())
    if (!property) return

    let documentId = property.id + '-' + event.params.name.toHexString()
    let document = new Document(documentId)

    document.property = property.id
    document.name = event.params.name
    document.uri = event.params.uri
    document.contentHash = event.params.contentHash
    document.lastUpdated = event.params.timestamp
    document.updatedBy = event.transaction.from
    document.txHash = event.transaction.hash

    document.save()
}

export function handlePaused(event: Paused): void {
    let property = Property.load(event.address.toHexString())
    if (!property) return

    property.isPaused = true
    property.save()
}

export function handleUnpaused(event: Unpaused): void {
    let property = Property.load(event.address.toHexString())
    if (!property) return

    property.isPaused = false
    property.save()
}

// Helper functions
function getOrCreateUser(address: string): User {
    let user = User.load(address)
    if (!user) {
        user = new User(address)
        user.isWhitelisted = false
        user.country = 0
        user.identityHash = null
        user.whitelistedAt = null
        user.save()
    }
    return user
}

function updateBalance(user: User, property: Property, amount: BigInt, isIncrease: boolean): void {
    let balanceId = user.id + '-' + property.id
    let balance = TokenBalance.load(balanceId)

    if (!balance) {
        balance = new TokenBalance(balanceId)
        balance.user = user.id
        balance.property = property.id
        balance.amount = BigInt.zero()
    }

    if (isIncrease) {
        balance.amount = balance.amount.plus(amount)
    } else {
        balance.amount = balance.amount.minus(amount)
    }

    balance.lastUpdated = property.deployedAt // Use current timestamp in real implementation
    balance.save()
}

function updateHoldersCount(property: Property): void {
    // This is a simplified version
    // In production, you'd need to count unique holders with balance > 0
    // For now, we'll leave it as-is and update it periodically or on-demand
}
