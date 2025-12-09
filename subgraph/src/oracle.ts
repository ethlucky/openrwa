import { NAVUpdated } from '../generated/RWAPriceOracle/RWAPriceOracle'
import { Property, NAVRecord } from '../generated/schema'

export function handleNAVUpdated(event: NAVUpdated): void {
    let propertyId = event.params.token.toHexString()
    let property = Property.load(propertyId)

    if (property) {
        // Update current NAV
        property.currentNAV = event.params.newPrice
        property.save()

        // Create NAV history record
        let recordId = event.transaction.hash.toHexString() + '-' + event.logIndex.toString()
        let record = new NAVRecord(recordId)

        record.property = propertyId
        record.price = event.params.newPrice
        record.timestamp = event.params.timestamp
        record.blockNumber = event.block.number
        record.txHash = event.transaction.hash

        record.save()
    }
}
