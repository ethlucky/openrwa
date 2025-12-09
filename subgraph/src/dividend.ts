import { DividendCreated, Claimed } from '../generated/RWADividend/RWADividend'
import { DividendDistribution, UserClaimRecord, Property } from '../generated/schema'

export function handleDividendCreated(event: DividendCreated): void {
    let distributionId = event.params.id.toString()
    let distribution = new DividendDistribution(distributionId)

    distribution.property = event.params.rwaToken.toHexString()
    distribution.totalAmount = event.params.amount
    distribution.merkleRoot = event.params.merkleRoot
    distribution.ipfsReport = '' // Can be extracted from event if needed
    distribution.timestamp = event.block.timestamp
    distribution.blockNumber = event.block.number

    distribution.save()
}

export function handleClaimed(event: Claimed): void {
    let claimId = event.transaction.hash.toHexString() + '-' + event.logIndex.toString()
    let claim = new UserClaimRecord(claimId)

    let distributionId = event.params.id.toString()
    let distribution = DividendDistribution.load(distributionId)

    if (distribution) {
        claim.distribution = distributionId
        claim.user = event.params.user.toHexString()
        claim.property = distribution.property
        claim.amount = event.params.amount
        claim.timestamp = event.block.timestamp
        claim.blockNumber = event.block.number
        claim.txHash = event.transaction.hash

        claim.save()
    }
}
