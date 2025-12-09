#!/bin/bash
set -e

echo "🔨 Generating Go bindings from Solidity contracts..."

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Check if abigen is installed
ABIGEN_PATH=$(go env GOPATH)/bin/abigen
if ! [ -f "$ABIGEN_PATH" ]; then
    echo "⚠️  abigen not found. Installing..."
    go install github.com/ethereum/go-ethereum/cmd/abigen@latest
    echo "${GREEN}✅ abigen installed${NC}"
fi

# Navigate to project root
cd "$(dirname "$0")/.."

# Compile contracts
echo "${BLUE}📦 Compiling Solidity contracts...${NC}"
cd contracts
forge build --optimize --optimizer-runs 200

# Create output directory if it doesn't exist
mkdir -p ../backend/internal/blockchain/contracts

# Generate bindings for each contract
cd ..
CONTRACTS=(
    "ModularCompliance:contracts/out/ModularCompliance.sol/ModularCompliance.json"
    "RealEstateToken:contracts/out/RealEstateToken.sol/RealEstateToken.json"
    "RWAAssetFactory:contracts/out/RWAAssetFactory.sol/RWAAssetFactory.json"
    "RWAIdentityRegistry:contracts/out/IdentityRegistry.sol/RWAIdentityRegistry.json"
    "RWAPriceOracle:contracts/out/RWAPriceOracle.sol/RWAPriceOracle.json"
)

for contract_info in "${CONTRACTS[@]}"; do
    IFS=':' read -r name path type <<< "$contract_info"
    
    # Use type if specified, otherwise use name
    type_name=${type:-$name}
    
    echo "${BLUE}🔄 Generating binding for ${name}...${NC}"
    
    # Extract ABI and Bin
    abi_file="${path}"
    
    if [ -f "$abi_file" ]; then
        # Convert name to lowercase (compatible with bash 3.x)
        output_file=$(echo "$name" | tr '[:upper:]' '[:lower:]')
        
        $ABIGEN_PATH --abi <(jq -r .abi "$abi_file") \
               --bin <(jq -r .bytecode.object "$abi_file") \
               --pkg contracts \
               --type "$name" \
               --out "backend/internal/blockchain/contracts/${output_file}.go"
        
        echo "${GREEN}✅ Generated ${output_file}.go${NC}"
    else
        echo "⚠️  Skipping ${name}: ${abi_file} not found"
    fi
done

echo "${GREEN}✨ All bindings generated successfully!${NC}"
echo ""
echo "Generated files:"
ls -lh backend/internal/blockchain/contracts/*.go | awk '{print "  📄", $9, "(" $5 ")"}'
