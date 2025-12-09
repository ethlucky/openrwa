#!/bin/bash
# Backup and remove old manual bindings

echo "🧹 Cleaning up old manual bindings..."

cd "$(dirname "$0")/.."

# Backup old files
mkdir -p .backup/old-bindings
cp backend/internal/blockchain/contracts/{abis,modular_compliance,real_estate_token,asset_factory,identity_registry,price_oracle}.go .backup/old-bindings/ 2>/dev/null || true

# Remove old manual files  
rm -f backend/internal/blockchain/contracts/abis.go
rm -f backend/internal/blockchain/contracts/modular_compliance.go
rm -f backend/internal/blockchain/contracts/real_estate_token.go
rm -f backend/internal/blockchain/contracts/asset_factory.go
rm -f backend/internal/blockchain/contracts/identity_registry.go
rm -f backend/internal/blockchain/contracts/price_oracle.go

echo "✅ Old bindings removed (backed up in .backup/old-bindings/)"
echo "📦 Active bindings:"
ls -lh backend/internal/blockchain/contracts/*.go | awk '{print "  ", $9, "("$5")"}'
