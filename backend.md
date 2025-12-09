基于我们确定的架构（Go/Gin + Postgres + 链上/链下混合架构），服务端（Backend）不仅仅是一个简单的 API 接口提供者，它是整个 RWA 平台的**中央协调器**。它需要连接 Web2（KYC、电子签、存储）和 Web3（智能合约、钱包）。

以下是服务端必须实现的详细功能列表，按业务模块划分：

---

### 1. 用户认证与账户管理模块 (User & Auth)
**核心职责**：验证 Privy 身份，维护链下用户画像。

* **API 接口**：
    * `POST /auth/login`：接收 Privy 前端传来的 `access_token` 或 `id_token`。
        * *逻辑*：解析 JWT，验证签名。如果用户不存在，在 Postgres `users` 表创建新记录（绑定 `privy_did` 和 `wallet_address`）。
    * `GET /user/profile`：获取用户详细信息（KYC 状态、国籍、最后登录时间）。
    * `POST /user/bind-email`：绑定或更新通知邮箱（用于接收分红通知）。

### 2. 合规与 KYC 集成模块 (Compliance & KYC)
**核心职责**：处理 Sumsub 交互，根据结果触发链上白名单交易。

* **API 接口**：
    * `GET /kyc/token`：生成 Sumsub SDK 所需的 `accessToken`。
        * *逻辑*：调用 Sumsub API，为当前用户创建一个 Applicant ID。
    * `POST /webhook/sumsub`：**核心接口**。接收 Sumsub 的回调通知。
        * *逻辑*：
            1.  验证 Webhook 签名（防止伪造）。
            2.  解析结果：`reviewStatus: approved` 或 `rejected`。
            3.  解析数据：提取用户国籍 (ISO Code)、证件有效期。
            4.  更新 Postgres `users.kyc_status`。
            5.  **触发链上操作**：如果通过，将该任务推送到“链上交易队列”（见模块 6）。

### 3. 资产管理与 CMS 模块 (Asset Management)
**核心职责**：管理房产数据，处理 MinIO 和 Arweave 的存储逻辑。

* **API 接口 (Admin)**：
    * `POST /admin/assets`：创建新的房产项目草稿。
    * `POST /admin/assets/upload/marketing`：获取 MinIO **Public** Bucket 的上传预签名 URL (Presigned URL)。
        * *用途*：前端直接上传高清图、视频，不经过后端流量。
    * `POST /admin/assets/upload/trust`：上传审计报告/估值文件。
        * *逻辑*：后端接收文件 -> 调用 Irys SDK 上传至 **Arweave** -> 返回 TXID -> 存入 Postgres。
    * `PUT /admin/assets/:id/publish`：上架资产，将其状态改为“募资中”。

* **API 接口 (User)**：
    * `GET /assets`：获取房产列表（支持分页、筛选）。
    * `GET /assets/:id`：获取房产详情（合并 DB 中的描述和 Arweave 中的审计报告链接）。

### 4. 法律文件与电子签模块 (Legal & DocuSign)
**核心职责**：确保用户在 Mint 代币前签署了具有法律效力的合同。

* **API 接口**：
    * `POST /legal/sign-intent`：用户点击“签署认购协议”。
        * *逻辑*：调用 DocuSign API，基于模板创建一个 Envelope，生成嵌入式签署 URL 返回给前端。
    * `POST /webhook/docusign`：接收签署完成通知。
        * *逻辑*：
            1.  验证回调。
            2.  从 DocuSign 下载已签署的 PDF 文件。
            3.  将 PDF 上传至 **MinIO Private Bucket** (加密存储)。
            4.  在 Postgres 中记录 `user_id`, `asset_id`, `contract_path`, `signed_at`。
            5.  更新用户对该资产的 `eligibility` (即：允许 Mint)。
    * `GET /legal/my-contracts`：用户查看已签署的合同。
        * *逻辑*：生成 MinIO Private Bucket 的临时访问链接 (Expires in 5 mins)。

### 5. 投资与交易协调模块 (Investment Coordinator)
**核心职责**：连接前端支付意图与链上状态。

* **API 接口**：
    * `POST /invest/prepare`：用户输入投资金额。
        * *逻辑*：
            1.  检查用户是否在白名单 (Check DB)。
            2.  检查用户是否已签署合同 (Check DB)。
            3.  检查房产剩余额度 (Check DB + Chain)。
            4.  返回 `transaction_payload`（包含合约函数调用数据），供前端 Wagmi 唤起钱包签名。
    * `GET /invest/history`：获取用户的投资记录。
        * *逻辑*：聚合 Postgres 里的签署记录和 The Graph 索引到的链上 Mint 事件。

### 6. 链上交互服务 (Blockchain Service - Worker)
**核心职责**：这是后端唯一的“写链”入口，管理 Admin 私钥，执行自动化任务。建议作为独立的 Go Routine 或微服务运行。

* **功能逻辑**：
    * **白名单添加器 (Whitelister)**：
        * 监听 Redis/DB 中的“KYC 通过事件”。
        * 使用 `go-ethereum` 加载 Admin 私钥。
        * 构建交易：调用 `IdentityRegistry.addClaim(userAddr, country, hash)`。
        * 广播交易，并监控 Receipt 确认状态。
    * **NAV 预言机推送 (NAV Oracle Pusher)**：
        * 定时任务 (Cron Job)：例如每天凌晨 0 点。
        * 读取 Postgres 中最新的 `nav_price`。
        * 调用合约 `RealEstateToken.updateNAV(price)`。
    * **交易监听器 (Tx Listener)**：
        * 监听合约的 `Transfer`, `Mint` 事件。
        * 当事件发生时，反向更新 Postgres 的统计数据（如：当前已募集总额）。

### 7. 统计与对账模块 (Analytics & Reconciliation)
**核心职责**：确保链上链下数据一致，提供仪表盘数据。

* **API 接口**：
    * `GET /dashboard/stats`：返回 TVL (总锁仓价值)、总分红金额、用户总数。
* **后台任务**：
    * **每日对账**：
        * 读取链上 `totalSupply` * `currentNAV`。
        * 对比链下 Postgres 中记录的资产估值。
        * 如果差异超过阈值（如 0.01%），发送警报给管理员。

---

### 总结：服务端数据架构

为了支持上述功能，你的 Postgres 数据库至少需要以下几张核心表：

1.  **Users**: 用户基础信息 (`kyc_status`, `wallet`, `did`)
2.  **Assets**: 房产信息 (`nav`, `arweave_links`, `minio_links`, `status`)
3.  **Investments**: 用户的投资行为记录 (`amount`, `tx_hash`, `asset_id`)
4.  **LegalContracts**: 法律文件关联 (`docusign_id`, `minio_path`, `user_id`)
5.  **NavHistory**: 历史净值记录（用于画价格走势图）

### 技术细节提醒
* **并发控制**：在处理投资额度扣减时，虽然最终一致性靠链，但后端最好用 Redis 锁做一个临时的库存预扣，防止超卖导致用户 Gas 浪费（交易 Revert）。
* **私钥安全**：模块 6 中的 Admin 私钥绝对不能明文存储。生产环境请使用 AWS KMS 或 HashiCorp Vault，Go 代码通过 API 调用签名接口，而不是直接接触私钥。