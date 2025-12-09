# 智能合约绑定自动化

## 快速开始

### 1. 首次设置（只需一次）

```bash
# 安装 abigen
go install github.com/ethereum/go-ethereum/cmd/abigen@latest
```

### 2. 每次修改合约后运行

```bash
# 从项目根目录运行
./scripts/generate-bindings.sh
```

这个脚本会自动：
1. ✅ 编译所有 Solidity 合约（`forge build`）
2. ✅ 为每个合约生成 Go bindings
3. ✅ 替换旧的手动定义的 bindings

## 生成的文件

脚本会在 `backend/internal/blockchain/contracts/` 目录下生成：

```
backend/internal/blockchain/contracts/
├── modularcompliance.go      # ModularCompliance 合约
├── realestatetoken.go         # RealEstateToken 合约
├── rwaassetfactory.go         # RWAAssetFactory 合约
├── identityregistry.go        # IdentityRegistry 合约
└── rwappriceoracle.go         # RWAPriceOracle 合约
```

## 工作流程

```mermaid
graph LR
    A[修改 Solidity] --> B[./scripts/generate-bindings.sh]
    B --> C[forge build]
    C --> D[abigen 生成 Go 代码]
    D --> E[重启后端]
```

## 示例：修改合约

```bash
# 1. 修改合约
vim contracts/src/compliance/ModularCompliance.sol

# 2. 生成新的 bindings
./scripts/generate-bindings.sh

# 3. 重启后端（自动使用新的合约代码）
cd backend
go run cmd/server/main.go
```

## abigen 生成的代码包含什么？

与手动定义的 ABI 相比，`abigen` 自动生成：

- ✅ **完整的 ABI**（所有方法，不仅仅是我们使用的）
- ✅ **Bytecode**（用于部署新合约）
- ✅ **类型安全的 Go 函数**（编译时检查参数类型）
- ✅ **事件监听器**（可以监听合约事件）
- ✅ **自动更新**（合约改了就重新生成）

## 故障排除

### 如果 `abigen` 未找到

```bash
# 确保 $GOPATH/bin 在 PATH 中
export PATH=$PATH:$(go env GOPATH)/bin

# 或者直接使用完整路径
$(go env GOPATH)/bin/abigen --version
```

### 如果编译失败

```bash
# 先手动测试编译
cd contracts
forge build

# 检查错误信息
```

## 旧方式 vs 新方式

| 方面 | 旧方式（手动 ABI） | 新方式（abigen） |
|------|------------------|-----------------|
| **更新** | 手动复制粘贴 | 运行一个脚本 |
| **完整性** | 只包含需要的方法 | 包含所有方法 |
| **类型安全** | 运行时错误 | 编译时检查 |
| **维护** | 容易出错 | 自动化 |

## 清理旧文件

生成新的 bindings 后，可以删除旧的手动定义：

```bash
# 备份后删除
rm backend/internal/blockchain/contracts/abis.go
```

新的 bindings 会自动包含所有需要的 ABI 和 bytecode！
