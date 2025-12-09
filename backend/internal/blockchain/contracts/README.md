# Blockchain Integration - Contract Bindings Generation

## Prerequisites

1. Install `abigen`:
```bash
go install github.com/ethereum/go-ethereum/cmd/abigen@latest
```

2. Ensure contracts are compiled:
```bash
cd ../../contracts
forge build
```

## Generate Bindings

Run this script from the `backend` directory:

```bash
#!/bin/bash

# Set paths
CONTRACTS_DIR="../contracts/out"
BINDINGS_DIR="./internal/blockchain/contracts"

# Create bindings directory
mkdir -p $BINDINGS_DIR

# Generate IdentityRegistry binding
abigen --abi $CONTRACTS_DIR/RWAIdentityRegistry.sol/RWAIdentityRegistry.json \
       --bin $CONTRACTS_DIR/RWAIdentityRegistry.sol/RWAIdentityRegistry.bin \
       --pkg contracts \
       --type IdentityRegistry \
       --out $BINDINGS_DIR/identity_registry.go

# Generate RealEstateToken binding
abigen --abi $CONTRACTS_DIR/RealEstateToken.sol/RealEstateToken.json \
       --bin $CONTRACTS_DIR/RealEstateToken.sol/RealEstateToken.bin \
       --pkg contracts \
       --type RealEstateToken \
       --out $BINDINGS_DIR/real_estate_token.go

# Generate RWAAssetFactory binding
abigen --abi $CONTRACTS_DIR/RWAAssetFactory.sol/RWAAssetFactory.json \
       --bin $CONTRACTS_DIR/RWAAssetFactory.sol/RWAAssetFactory.bin \
       --pkg contracts \
       --type RWAAssetFactory \
       --out $BINDINGS_DIR/factory.go

# Generate RWAPriceOracle binding
abigen --abi $CONTRACTS_DIR/RWAPriceOracle.sol/RWAPriceOracle.json \
       --bin $CONTRACTS_DIR/RWAPriceOracle.sol/RWAPriceOracle.bin \
       --pkg contracts \
       --type RWAPriceOracle \
       --out $BINDINGS_DIR/price_oracle.go

# Generate RWADividendMerkle binding
abigen --abi $CONTRACTS_DIR/RWADividendMerkle.sol/RWADividendMerkle.json \
       --bin $CONTRACTS_DIR/RWADividendMerkle.sol/RWADividendMerkle.bin \
       --pkg contracts \
       --type RWADividendMerkle \
       --out $BINDINGS_DIR/dividend.go

echo "Contract bindings generated successfully!"
```

## After Generation

1. Import contracts in `admin_service.go`:
```go
import "rwa/internal/blockchain/contracts"
```

2. Uncomment contract calls in service methods

3. Test contract interactions:
```bash
go test ./internal/blockchain/services/...
```
