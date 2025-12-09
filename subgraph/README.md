# RWA Platform Subgraph

The Graph subgraph for indexing RWA real estate tokenization platform events.

## Setup

1. Install dependencies:
```bash
npm install
```

2. Update contract addresses in `subgraph.yaml` after deployment

3. Copy ABIs from contracts:
```bash
cp ../contracts/out/RWAAssetFactory.sol/RWAAssetFactory.json abis/
cp ../contracts/out/RealEstateToken.sol/RealEstateToken.json abis/
cp ../contracts/out/RWADividend.sol/RWADividendMerkle.json abis/RWADividend.json
cp ../contracts/out/RWAIdentityRegistry.sol/RWAIdentityRegistry.json abis/
cp ../contracts/out/RWAPriceOracle.sol/RWAPriceOracle.json abis/
```

4. Generate code:
```bash
npm run codegen
```

5. Build:
```bash
npm run build
```

6. Deploy to Graph Studio:
```bash
npm run deploy
```

## Indexed Data

### Assets & Market Data
- Property details (symbol, name, supply)
- NAV price history
- Document updates

### User Portfolio  
- Token balances per user
- Transfer history
- Whitelist status

### Dividends
- Distribution events
- User claim records

### Compliance
- Whitelist additions/removals
- Audit trail

## Example Queries

### Get all properties with current NAV:
\`\`\`graphql
{
  properties {
    id
    symbol
    name
    currentNAV
    totalSupply
    holdersCount
  }
}
\`\`\`

### Get user portfolio:
\`\`\`graphql
{
  user(id: "0x...") {
    balances {
      property {
        symbol
        name
        currentNAV
      }
      amount
    }
  }
}
\`\`\`

### Get NAV history for a property:
\`\`\`graphql
{
  property(id: "0x...") {
    navHistory(orderBy: timestamp, orderDirection: desc) {
      price
      timestamp
    }
  }
}
\`\`\`
