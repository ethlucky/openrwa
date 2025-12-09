import { UserVerified, UserRemoved } from '../generated/RWAIdentityRegistry/RWAIdentityRegistry'
import { User, ComplianceLog } from '../generated/schema'

export function handleUserVerified(event: UserVerified): void {
    let userId = event.params.user.toHexString()
    let user = User.load(userId)

    if (!user) {
        user = new User(userId)
    }

    user.isWhitelisted = true
    user.country = event.params.country
    user.identityHash = event.params.identityHash
    user.whitelistedAt = event.block.timestamp
    user.save()

    // Create compliance log
    let logId = event.transaction.hash.toHexString() + '-' + event.logIndex.toString()
    let log = new ComplianceLog(logId)

    log.type = 'WHITELIST_ADD'
    log.initiator = event.transaction.from
    log.targetUser = event.params.user
    log.country = event.params.country
    log.identityHash = event.params.identityHash
    log.timestamp = event.block.timestamp
    log.blockNumber = event.block.number
    log.txHash = event.transaction.hash

    log.save()
}

export function handleUserRemoved(event: UserRemoved): void {
    let userId = event.params.user.toHexString()
    let user = User.load(userId)

    if (user) {
        user.isWhitelisted = false
        user.save()
    }

    // Create compliance log
    let logId = event.transaction.hash.toHexString() + '-' + event.logIndex.toString()
    let log = new ComplianceLog(logId)

    log.type = 'WHITELIST_REMOVE'
    log.initiator = event.transaction.from
    log.targetUser = event.params.user
    log.country = 0
    log.identityHash = null
    log.timestamp = event.block.timestamp
    log.blockNumber = event.block.number
    log.txHash = event.transaction.hash

    log.save()
}
