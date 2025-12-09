Admin 点击 Deploy 并成功生成 Token 地址（例如 `0xabc...`）后，这意味着\*\*“容器”已经建好了，但里面是空的（Total Supply = 0）\*\*。

接下来的流程是从\*\*“合约部署完成”**到**“正式募资结束”\*\*的完整闭环。这个阶段的核心任务是：**销售代币、归集资金、现实交割**。

以下是详细的步骤流程：

-----

### 第一阶段：系统同步与上架 (System Sync & Launch)

**目标**：让前端用户看到这个资产，并准备好接收资金。

1.  **后端回写 (Backend Sync)**
      * **触发**：Go 后端监听到链上 `TokenDeployed` 事件。
      * **动作**：
          * 将新生成的 `contract_address` 更新到 Postgres 数据库。
          * 通知 **The Graph** 开始索引这个新地址（如果是动态数据源模板）。
2.  **配置销售参数 (Sales Config)**
      * **角色**：Admin
      * **动作**：在后台设置：
          * **Start Date / End Date**：募资起止时间。
          * **Payment Token**：接受什么币（通常是 USDC）。
          * **Exchange Rate**：汇率（通常 1 Token = 1 USDC，或者基于 NAV）。
3.  **正式发布 (Publish)**
      * **角色**：Admin
      * **动作**：点击 **"Publish to Marketplace"**。
      * **结果**：前端 User Dashboard 的“Upcoming”或“Live”列表中刷出了这个房产。

-----

### 第二阶段：用户认购与铸造 (Subscription & Minting)

**目标**：用户打钱，合约发币。这是链上交互最密集的阶段。

*在此阶段，合约的 `Total Supply` 会从 0 逐渐增加到 `Hard Cap`。*

1.  **用户签署认购协议 (Sign Legal Docs)**
      * **用户**：点击“Invest”，弹出 DocuSign。
      * **系统**：用户签完后，后端记录 `signed_status = true`。只有签了合同才能进行下一步。
2.  **资金授权 (Approve USDC)**
      * **用户**：前端唤起钱包，调用 USDC 合约的 `approve(RWA_Contract, amount)`。
      * **目的**：允许 RWA 合约划转用户的 USDC。
3.  **执行购买 (Buy/Mint)**
      * **方式 A（用户直接调用）**：用户调用 `invest(amount)`。合约检查白名单 -\> 扣 USDC -\> Mint Token。
      * **方式 B（原子化后端调用 - 推荐）**：
          * 用户前端签名（EIP-712）表示同意投资。
          * Go 后端检查所有合规条件（KYC、合同、额度）。
          * **Go 后端（Agent 角色）** 发送交易调用 `mint(user, amount)`。
          * *优势：Gas 费可以由平台代付，体验更好，且风控更严。*

-----

### 第三阶段：募资结算 (Settlement & Closing)

**目标**：募资成功，把钱从合约/临时账户提到多签金库，准备买房。

1.  **达到目标 (Target Reached)**
      * 当 `Total Supply` 达到硬顶（Hard Cap）或募资时间截止。
      * Admin 在后台点击 **"Finalize Fundraising"**（结束募资）。
      * **链上动作**：合约状态变为 `Closed`，停止接受新的 Mint 请求。
2.  **资金归集 (Fund Sweep)**
      * **现状**：此时，用户充值的 100 万 USDC 躺在 RWA Token 合约地址（或中间托管合约）里。
      * **操作**：**CFO 发起 Gnosis Safe 多签提案** —— `withdrawFunds(amount, recipient)`。
      * **Recipient**：必须是 **SPV 的多签金库地址**。
      * **结果**：资金从代币合约转移到 SPV 金库。

-----

### 第四阶段：现实世界交割 (Real-World Execution)

**目标**：钱这就位了，去买房。

1.  **法币出金 (Off-Ramp)**
      * **操作**：CFO 将 USDC 通过 Circle/Coinbase 兑换成 USD 法币，打入 SPV 的实体银行账户。
2.  **购房交割 (Property Purchase)**
      * **操作**：线下律师操作，SPV 使用这就位资金支付房款，完成过户。
3.  **最终确权 (Final Attestation)**
      * **角色**：Custodian
      * **动作**：确认房产证已过户给 SPV，再次上传一份 **"Post-Closing Attestation"**（交割后确权书）。
      * **上链**：Admin 将这份新文档 Hash 更新到合约中。

-----

### 第五阶段：运营与分红 (Operations & Lifecycle)

**目标**：房子开始收租，给 Token 持有者发钱。

1.  **租金上链**
      * 每月租金扣除管理费后，兑换成 USDC，存入分红合约。
2.  **快照与分发**
      * Admin 调用 `createSnapshot()`。
      * Admin 调用 `distribute()`。
3.  **净值更新 (NAV Update)**
      * 每季度重新评估房价，调用 `updateNAV()` 更新代币价格。

-----

### 总结：Token 地址生成后的数据流向

```mermaid
sequenceDiagram
    participant User
    participant Backend
    participant Contract (Token)
    participant Safe (Treasury)
    participant OffChain (Bank/SPV)

    Note over Backend, Contract: 阶段 1: 上架
    Backend->>Backend: 状态设为 "Fundraising"
    
    Note over User, Contract: 阶段 2: 销售 (Mint)
    User->>Contract: Approve USDC
    User->>Contract: Invest / Mint
    Contract->>Contract: Mint Token 给 User
    Contract->>Contract: 收取 USDC (暂存)
    
    Note over Safe, OffChain: 阶段 3: 结算
    Backend->>Contract: 停止募资 (Finalize)
    Safe->>Contract: 提取资金 (Withdraw)
    Contract->>Safe: 转账 USDC
    Safe->>OffChain: USDC 转法币 -> 买房
    
    Note over User, Contract: 阶段 4: 运营
    OffChain->>Safe: 租金收益
    Safe->>Contract: 存入分红
    Contract->>User: 用户领取分红
```

**简单来说：**
生成地址只是造好了\*\*“股票代码”\*\*。
接下来你要做的是：**开盘（上架） -\> 卖股票（Mint） -\> 提钱去干活（买房） -\> 给大家分红（运营）。**