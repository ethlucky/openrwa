在使用 `go-ethereum` (Geth) 的 Go 后端中，核心原则是：**“只做‘写’操作（发送交易）和‘关键性’的读操作（实时性要求极高）”**。

与 The Graph 负责“海量历史数据查询”不同，`go-ethereum` 在你的 RWA 架构中扮演的是\*\*“执行者” (Executor)\*\* 和 **“守门人” (Gatekeeper)** 的角色。它掌握着 Admin 私钥，负责将链下的业务结果“推”到链上。

以下是必须由 `go-ethereum` 实现的详细功能清单：

-----

### 1\. 核心写操作 (Write Operations - Admin Transactions)

这部分是后端最不可替代的功能。因为涉及到**Admin 私钥签名**，绝对不能在前端（浏览器）完成，必须在后端安全环境进行。

#### A. 身份白名单管理 (Identity/KYC)

  * **场景**：Sumsub 回调通知用户 KYC 通过。
  * **Geth 任务**：
      * 调用 `IdentityRegistry` 合约的 `addClaim` 或 `addInvestor` 方法。
      * **参数**：用户钱包地址、国籍代码 (ISO)、身份文件 Hash。
      * **重要性**：这是合规的第一步，没有这一步用户无法在前端 Mint。

#### B. 资产价格更新 (Oracle / NAV Update)

  * **场景**：链下估值模型算出新的房价，或者每月审计报告出炉。
  * **Geth 任务**：
      * 调用 `RealEstateToken` 合约的 `updateNAV` 方法。
      * **参数**：`newPrice` (注意精度转换，如 18位 decimals)。
      * **重要性**：确保链上价格与现实世界锚定。

#### C. 链上文档存证 (Document Anchoring)

  * **场景**：房产审计报告上传到 Arweave 后，获得了一个 TXID。
  * **Geth 任务**：
      * 调用合约的 `setDocument` 方法。
      * **参数**：文档名称 (Bytes32)、文档 URL (Arweave Link)、文档内容 Hash。
      * **重要性**：法律上的“不可篡改性”证明。

#### D. 收益分发 (Dividend Distribution)

  * **场景**：SPV 收到租金，管理员将其换成 USDC 转入钱包。
  * **Geth 任务**：
      * 步骤 1：调用 ERC20 (USDC) 的 `approve`，授权分红合约扣款。
      * 步骤 2：调用 `DividendDistributor` 合约的 `depositDividend`。
      * **重要性**：触发链上分红逻辑，自动分配给成千上万的持币者。

#### E. 资产发行/部署 (Factory Deployment)

  * **场景**：运营在后台点击“上架新房产”。
  * **Geth 任务**：
      * 调用 `RWAFactory` 合约的 `deployNewAssetToken` 方法。
      * **重要性**：自动化部署新的 ERC-3643 代币合约，并将地址回写到 Postgres 数据库。

-----

### 2\. 关键读操作 (Critical Read Operations)

虽然 The Graph 能查数据，但它有 **数秒到数分钟的延迟 (Indexing Delay)**。在某些涉及金钱的判断逻辑中，后端必须直接问节点要“最新”状态。

#### A. 投资前的双重检查 (Pre-Mint Check)

  * **场景**：用户点击“投资”生成交易载荷前。
  * **Geth 任务**：
      * 调用 `token.totalSupply()` 和 `token.cap()` (募资上限)。
      * **逻辑**：如果 `Cap - Supply < UserAmount`，直接报错，不让前端发起交易。
      * **原因**：防止 The Graph 没更新，用户发了交易却因为额度不足被 Revert，浪费 Gas。

#### B. 检查用户 USDC 授权 (Allowance Check)

  * **场景**：如果是后端代扣费模式。
  * **Geth 任务**：
      * 调用 USDC 合约的 `allowance(userAddr, spenderAddr)`。
      * **原因**：确保用户已经授权平台扣款，否则交易必败。

-----

### 3\. 实时事件监听 (Real-time Event Listening)

这里指的是**WebSocket (WSS)** 监听。用于触发**秒级响应**的链下业务，不能等 The Graph 索引。

#### A. 交易确认与状态流转

  * **场景**：用户前端转圈圈等待 Mint 结果。
  * **Geth 任务**：
      * 使用 `client.SubscribeFilterLogs` 监听 `Mint` 或 `Transfer` 事件。
      * **动作**：一旦收到事件，**立即**更新 Postgres 中的订单状态为 `Success`，并通过 WebSocket 推送给前端，告诉用户“成功了”。
      * **对比**：The Graph 可能要等 1-2 分钟，用户体验太差。

#### B. 异常风控 (Risk Control)

  * **场景**：监测到异常大额交易或合约暂停事件。
  * **Geth 任务**：
      * 监听 `Paused` 或 `ComplianceBreached` 事件。
      * **动作**：立即发送短信/邮件给管理员，并在后端 API 层紧急切断所有新交易请求。

-----

### 4\. 基础设施与签名管理 (Infrastructure & Signing)

这是 Go 后端最底层的“脏活累活”。

#### A. 交易签名与发送 (Raw Transaction Signing)

  * **核心功能**：将业务意图转化为签名的二进制数据。
  * **技术点**：
      * 使用 `bind.NewKeyedTransactorWithChainID` (如果是本地私钥 - **仅限测试**)。
      * **生产环境**：实现自定义的 `bind.SignerFn`，该函数会调用 **AWS KMS** 或 **HashiCorp Vault** 对 Hash 进行签名。**切记：生产环境 Go 代码中不应出现明文私钥。**

#### B. Nonce 管理 (Nonce Management)

  * **痛点**：如果你在一秒钟内发了 10 笔“添加白名单”的交易，默认的 Geth Nonce 机制可能会乱，导致交易覆盖或卡死。
  * **Geth 任务**：
      * 维护一个 Redis 计数器或内存锁，确保发出的每一笔交易 Nonce 是严格递增的 (`PendingNonceAt`).
      * 实现“加速交易”逻辑：如果一笔交易卡在 Mempool 太久，自动提高 Gas Price 并使用相同的 Nonce 重发。

#### C. Gas 费估算 (Gas Estimation)

  * **场景**：为了保证 Admin 交易必成功且不浪费钱。
  * **Geth 任务**：
      * 调用 `client.SuggestGasPrice` (Legacy) 或 `client.SuggestGasTipCap` (EIP-1559)。
      * 调用 `client.EstimateGas` 预执行交易，确保不会 Revert。

-----

### 代码实现结构建议 (Go Developers)

在你的 Go 项目结构中，建议这样封装：

```go
/pkg
  /blockchain
    client.go          // 初始化 Geth Client (HTTP & WSS)
    signer.go          // 封装 AWS KMS 签名逻辑
    events.go          // 封装 WebSocket 事件监听与重连机制
    /contracts         // abigen 生成的 Go Binding 文件
      identity_registry.go
      real_estate_token.go
    /services
      admin_service.go // 包含 AddToWhitelist, UpdateNAV 等具体业务逻辑
```

**总结：**

  * **The Graph** 是你的“报表中心”和“查询数据库”。
  * **Go-Ethereum** 是你的“操作臂”和“实时监视器”。
    凡是涉及到**改变链上状态**、**花钱 (Gas)**、**私钥签名** 的操作，全都要放到 `go-ethereum` 这一层来做。