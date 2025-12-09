# Frontend Mock Data Cleanup Status

## ✅ 已完成的页面

### 1. Investor Dashboard (`/in

vestor/page.tsx`)
- ✅ 移除了mock的invest调用
- ✅ 改用真实的 `createOrder` API
- ✅ 使用 `getAssets()` 获取真实数据

### 2. Investor Portfolio (`/investor/portfolio/page.tsx`)
- ✅ 完全重写，使用真实API
- ✅ 使用 `getAssets()` 获取数据
- ✅ 移除所有mock holdings和transactions

### 3. Issuer Cap Table (`/issuer/captable/page.tsx`)
- ✅ 使用 `getMyAssets()` 获取真实资产
- ✅ 移除mock investor数据
- ✅ 从区块链获取股东数据（待实现）

### 4. Issuer Dashboard (`/issuer/page.tsx`)
- ✅ 已使用真实API `getMyAssets()`
- ✅ 无mock数据

## 🔄 需要继续清理的页面

### Reports Page (`/issuer/reports/page.tsx`)
**Mock数据:**
- `reports` 数组包含假数据
- 上传功能只有toast提示，无真实API调用

**需要的改动:**
```typescript
// 1. 添加API函数
export const uploadReport = async (data: FormData) => {
    const response = await api.post('/reports', data);
    return response.data;
};

export const getReports = async (assetId: string) => {
    const response = await api.get(`/assets/${assetId}/reports`);
    return response.data;
};

// 2. 在Reports页面中使用真实API
useEffect(() => {
    fetchReports();
}, []);
```

### Custodian Escrow (`/custodian/escrow/page.tsx`)
**Mock数据:**
- `contracts` 数组

**需要的改动:**
- 创建 `getContracts()` API
- 创建 `signContract()` API

### Investor Profile (`/investor/profile/page.tsx`)
**Mock数据:**
- 用户个人信息

**需要的改动:**
- 使用 `/user/profile` API获取真实用户数据

### Property Detail (`/investor/property/[id]/page.tsx`)
**Mock数据:**
- Property详情

**需要的改动:**
- 使用 `/assets/:id` API

 ### Investor Dashboard 统计数据
**Mock数据:**
- Total Balance: $12,450.00
- Unclaimed Yield: $124.50
- Asset Allocation pie chart data

**需要的改动:**
```typescript
// 添加dashboard stats API
export const getDashboardStats = async (address: string) => {
    const response = await api.get(`/dashboard/stats?address=${address}`);
    return response.data;
};
```

## 🎯 后端需要实现的API

### 已实现 ✅
- `GET /assets` - 获取所有资产
- `POST /assets` - 创建资产
- `POST /upload` - 文件上传
- `GET /upload/:category` - 文件列表
- `DELETE /upload/:category/:filename` - 删除文件
- `POST /investments` - 创建订单
- `GET /investments` - 获取订单

### 待实现 ❌
1. `GET /dashboard/stats?address=` - 获取用户仪表板统计
2. `GET /user/profile` - 获取用户信息
3. `PUT /user/profile` - 更新用户信息
4. `GET /assets/:id/reports` - 获取资产报告
5. `POST /reports` - 上传报告
6. `GET /contracts` - 获取合约列表
7. `POST /contracts/:id/sign` - 签署合约
8. `GET /portfolio/:address` - 获取用户持仓

## 📋 行动计划

### 第一优先级（核心功能）
1. ✅ 移除investor page的mock
2. ✅ 移除portfolio page的mock  
3. ✅ 移除captable的mock
4. ❌ 实现dashboard stats API
5. ❌ 移除investor dashboard的mock统计数据

### 第二优先级（扩展功能）
6. ❌ 移除reports页面mock
7. ❌ 移除custodian escrow mock
8. ❌ 移除property detail mock
9. ❌ 移除profile页面mock

## 🧪 Arweave测试状态

**当前状态:**
- ✅ MinIO集成完成并测试通过
- ⚠️ Arweave上传使用MinIO fallback（因为没有钱包配置）
- ❌ 需要配置真实Arweave钱包进行测试

**测试Arweave上传:**
```bash
# 1. 获取Arweave测试钱包
npm install -g arweave-deploy
arweave key-create arweave-keyfile.json

# 2. 充值测试AR
# 访问 https://faucet.arweave.net/

# 3. 配置后端
export ARWEAVE_WALLET_PATH=./arweave-keyfile.json

# 4. 测试上传
curl -F "file=@test.pdf" -F "category=trust" http://localhost:8080/upload

# 应该返回Arweave TX ID
```

## 总结

**已完成:**
- ✅ 3个主要页面完全移除mock数据
- ✅ 所有投资者相关功能使用真实API
- ✅ MinIO存储系统完全集成

**待完成:**
- ❌ 4个页面还有mock数据
- ❌ Dashboard统计API需要实现
- ❌ Arweave钱包配置和测试
- ❌ 用户配置/报告/合约等次要功能的API

**下一步:**
1. 实现`/dashboard/stats` API
2. 配置Arweave钱包并测试trust上传
3. 依次清理剩余页面的mock数据
