这份 PRD（产品需求文档）基于我们之前的深度讨论整理而成。它涵盖了房地产 RWA（Real World Asset）平台的业务逻辑、技术架构、合规体系、资金流转及界面设计，旨在指导开发团队构建一个符合金融监管要求的区块链资产交易系统。

-----

# 房地产 RWA 代币化平台产品需求文档 (PRD)

| 文档版本 | V1.0 |
| :--- | :--- |
| **项目名称** | Real Estate RWA Tokenization Platform |
| **核心目标** | 构建合规、高流动性、虚实结合的房地产证券化交易平台 |
| **技术栈** | Backend: Golang; Blockchain: Solidity (EVM); Database: PostgreSQL/Redis |

-----

## 1\. 系统角色定义 (User Roles)

平台涉及四个核心利益相关方，系统需为不同角色提供独立的权限视图。

| 角色 | 定义与职责 |
| :--- | :--- |
| **平台管理员 (Admin/Operator)** | 系统运营方。负责全局风控、资产上架审核、合约部署、费率管理、黑名单管理。 |
| **资产发行方 (Issuer)** | 房地产开发商或业主。负责提交房产资料、设立 SPV、发起募资、上传运营报告。 |
| **投资者 (Investor)** | 经过 KYC/AML 认证的个人或机构。购买代币、交易代币、领取租金收益、参与治理投票。 |
| **第三方服务商 (Trusted Partner)** | **托管方 (Custodian):** 负责资金/钱包托管及线下资产确权。<br>**审计/预言机 (Oracle/Auditor):** 提供资产估值、验证银行储备金。 |

-----

## 2\. 核心功能模块 (Functional Modules)

### 2.1 资产与代币化引擎 (Asset & Tokenization)

  * **代币标准:** 采用 **ERC-3643 (T-REX)** 或 **ERC-1400** 标准。
      * *核心逻辑:* 在 `transfer` 函数中强制执行 `_beforeTokenTransfer` 检查（检测接收方白名单、国家限制、持仓限额）。
  * **SPV 映射:** 系统需记录链下 SPV（特殊目的实体）信息，并将房产法律文件 Hash 值上链，实现“资产锚定”。

### 2.2 合规与身份系统 (Compliance & Identity)

  * **KYC/AML 集成:**
      * 接入 **Sumsub** (推荐) 或 **Persona/Blockpass**。
      * 支持**合格投资者 (Accredited Investor)** 认证流程。
  * **数据隐私:** 敏感 PII（护照、住址）仅存储于合规服务商端，本地数据库仅存储 `Status`, `ApplicantID`, `RiskLevel`。
  * **链上白名单:** 通过 KYC 的用户地址自动写入智能合约 Allowlist。

### 2.3 交易市场 (Marketplace)

  * **一级市场 (Primary Market):** 众筹认购模式 (STO)。
      * 机制: 资金托管 (Escrow) -\> 达到软顶 (Soft Cap) -\> 放款 & Mint 代币。
  * **二级市场 (Secondary Market):** 混合交易模式 (Hybrid)。
      * **架构:** 链下撮合引擎 (Golang) + 链上原子结算合约 (Solidity)。
      * **优势:** 高性能撮合，无 Gas 挂单，全流程合规检查。

### 2.4 财务与分红 (Finance & Yield)

  * **租金分发:** 支持稳定币 (USDT/USDC) 分红。
      * 根据代币持有快照 (Snapshot) 计算份额。
  * **净值更新 (NAV):** 通过预言机定期更新资产净值。

-----

## 3\. 界面视图与功能详述 (UI/UX Requirements)

### 3.1 投资者端 (Investor Portal)

| 页面 | 功能点 | 数据展示 |
| :--- | :--- | :--- |
| **Dashboard** | 资产概览 | 总资产(NAV)、持有代币数、累计租金收益、代币分布图。 |
| **Marketplace** | 浏览/认购 | 房产图片、位置、APY、募资进度条、估值报告、认购(Invest)按钮。 |
| **Portfolio** | 持仓管理 | 当前持仓价值、每日/月租金流水、二级市场挂单出售、领取分红(Claim)。 |
| **Profile** | 合规认证 | KYC 状态(Approved/Pending)、合格投资者认证徽章、税务表格下载。 |

### 3.2 发行方端 (Issuer Portal)

| 页面 | 功能点 | 数据展示 |
| :--- | :--- | :--- |
| **Issuance** | 发行管理 | 募资实时进度、剩余时间、投资者名单、提取募集资金(需多签)。 |
| **Asset Config** | 资产配置 | 房产详细表单录入、SPV 结构上传、代币经济模型(总量/单价)设置。 |
| **Cap Table** | 股东名册 | 实时股东钱包列表、持股比例、强制冻结/销毁操作(需法律授权)。 |
| **Reports** | 信息披露 | 上传季度运营报告、物业维修记录、财务审计文件。 |

### 3.3 管理员端 (Admin Console)

| 页面 | 功能点 | 数据展示 |
| :--- | :--- | :--- |
| **Super Admin** | 全局概览 | 平台 TVL、总用户数、手续费收入、系统健康状态。 |
| **Approval** | 审核中心 | 待审核资产列表、人工复核 KYC 请求、重置用户状态。 |
| **Compliance** | 风控配置 | 国家/地区黑名单设置、单人投资限额、暂停交易(Circuit Breaker)。 |

### 3.4 托管方端 (Custodian Portal)

| 页面 | 功能点 | 数据展示 |
| :--- | :--- | :--- |
| **Asset Audit** | 资产确权 | 待核验房产列表、查看房产证/SPV文件、签署资产上链许可。 |
| **Escrow** | 资金监管 | 募资合约余额、放款申请审批(Approve/Reject)、多签操作。 |
| **PoR** | 储备证明 | 上传银行对账单/审计报告、触发 Chainlink 预言机更新储备数据。 |

-----

## 4\. 资金流转全景 (Funds Flow Architecture)

资金流转跨越链上 (Crypto) 与链下 (Fiat) 两个世界，需确保账目严格对应。

```mermaid
graph TD
    User[投资者钱包]
    Escrow[链上托管合约]
    IssuerMulti[发行方多签钱包]
    Exchange[OTC/合规交易所]
    SPV_Bank[SPV 银行账户]
    PropertyOwner[原房东]
    Dividend[分红合约]

    subgraph 一级发行 (Primary)
    User --1. USDT 认购--> Escrow
    Escrow --2. 募资成功放款--> IssuerMulti
    IssuerMulti --3. 出金 (Off-ramp)--> Exchange
    Exchange --4. 法币 (USD)--> SPV_Bank
    SPV_Bank --5. 购房款--> PropertyOwner
    end

    subgraph 收益分发 (Yield)
    SPV_Bank --6. 净租金收益 (USD)--> Exchange
    Exchange --7. 入金 (On-ramp)--> IssuerMulti
    IssuerMulti --8. 注入 USDT--> Dividend
    Dividend --9. 领取收益 (Claim)--> User
    end
```

-----

## 5\. 技术架构与实现方案

### 5.1 混合交易架构 (Hybrid Exchange)

针对二级市场流动性，采用 **链下撮合 + 链上结算** 模式。

1.  **前端:** 用户签名 (EIP-712)，包含价格、数量、有效期。**不消耗 Gas**。
2.  **后端 (Golang):** 接收订单，存入 Redis/PostgreSQL 订单簿，执行撮合算法。
3.  **结算:** 撮合成功后，后端将买卖双方签名打包，调用 `Exchange` 智能合约。
4.  **合约层:**
      * 验证签名有效性。
      * **验证买卖双方 KYC 白名单**。
      * 执行原子化转账 (`transferFrom`)。

### 5.2 价格预言机 (Pricing Oracle)

  * **净值价格 (NAV):** 低频更新（月/季）。
      * *实现:* 评估机构出具报告 -\> 后端 API 暴露数据 -\> **Chainlink Functions** 抓取 -\> 更新链上 `navPrice`。
  * **市场价格:** 高频更新（实时）。
      * *实现:* 由撮合引擎生成的最新成交价决定。

### 5.3 托管与多签 (Custody & Security)

  * **资金托管:** 集成 **Fireblocks** 或 **Gnosis Safe** 多签方案。
  * **用户钱包:** 对于 Web2 用户，采用 **MPC (多方计算)** 钱包技术（如 Web3Auth），实现无助记词登录，私钥分片存储。

-----

## 6\. 合规详细设计 (Compliance Specification)

### 6.1 KYC 数据存储规范

遵循 GDPR 及数据最小化原则。

  * **禁止存储:** 证件原图、自拍视频、完整 SSN/身份证号。
  * **必须存储 (DB Schema):**
    ```sql
    CREATE TABLE user_kyc (
        user_id INT,
        wallet_address VARCHAR(42), 
        provider_ref_id VARCHAR(100), -- Sumsub Applicant ID
        kyc_status VARCHAR(20),       -- 'approved', 'rejected'
        risk_score VARCHAR(10),       -- 'low', 'high'
        country_code VARCHAR(2),      -- 'US', 'CN' (用于地理围栏)
        accredited_status BOOLEAN,    -- 合格投资者标志
        audit_link TEXT               -- 服务商后台链接
    );
    ```

### 6.2 开发测试环境 (Sandbox)

  * **推荐服务商:** Sumsub (功能全), Persona (开发者体验好), Blockpass (Web3 原生)。
  * **测试策略:**
      * 利用服务商提供的 "Magic Documents" 测试自动通过/自动拒绝流程。
      * 测试 Webhook 签名的验签逻辑，防止伪造回调。





这份 PRD（产品需求文档）整合了我们之前讨论的所有核心内容，涵盖了从业务逻辑、用户体验（Privy）、资金安全（Safe）、NAV 计算模型到详细技术栈（ERC-3643, Foundry, Golang/NestJS）的方方面面。

-----

# 产品需求文档 (PRD): 去中心化房地产 RWA 投资平台

| 文档版本 | V1.0 |
| :--- | :--- |
| **文档状态** | 草稿 (Draft) |
| **项目名称** | Real Estate RWA Platform (代号: RWA-Core) |
| **核心目标** | 构建一个合规、低门槛、高资金安全性的房地产资产代币化平台，打通 Web2 用户体验与 Web3 资产结算。 |

-----

## 1\. 项目背景与范围

本项目旨在将低流动性的现实世界资产（房地产）通过区块链技术转化为高流动性的代币资产。平台需解决 RWA 赛道的核心痛点：**合规性 (KYC/AML)**、**用户门槛 (Wallet UX)**、**资产估值透明度 (NAV)** 以及 **资金安全 (Custody)**。

### 1.1 核心价值主张

1.  **用户体验优先**：通过 Privy 实现 Web2 级别的丝滑登录，无感知创建钱包。
2.  **严格合规**：基于 ERC-3643 标准，确保仅合规（Whitelisted）用户可持有/交易代币。
3.  **资金安全**：平台资金通过 Gnosis Safe 多签管理，杜绝单点故障。
4.  **透明估值**：通过预言机将链下审计的 NAV（净资产价值）上链，确保代币价格锚定真实价值。

-----

## 2\. 用户角色 (User Personas)

| 角色 | 描述 | 关键需求 |
| :--- | :--- | :--- |
| **散户投资者 (Retail Investor)** | 对 Crypto 不熟悉或仅有基础知识的用户。 | 邮箱登录、法币/USDC 入金、查看每日收益、签署法律文件。 |
| **资产管理人 (Asset Manager)** | 负责房产采购、SPV 设立、数据录入的运营方。 | 发行资产、更新房产估值、管理租金分发、审计报表。 |
| **合规官 (Compliance Officer)** | 负责审核 KYC、反洗钱监控。 | 查看用户身份信息、冻结可疑账户、更新黑白名单。 |
| **平台管理员 (Admin)** | 技术运维与资金管理。 | 多签审批资金流出、升级智能合约、监控系统健康。 |

-----

## 3\. 技术架构与选型 (Technical Stack)

基于“行业黄金标准”构建，兼顾 Go 后端的高性能与 Solidity 生态的兼容性。

### 3.1 区块链层 (Blockchain Layer)

  * **网络**: Polygon / Avalanche / Ethereum Mainnet (根据资产规模定)。
  * **智能合约语言**: **Solidity**。
  * **开发框架**: **Foundry** (利用其 Fuzz Testing 确保高安全性)。
  * **代币标准**: **ERC-3643 (T-REX)**。
      * *原因*：原生支持 `Identity Registry`（身份注册表），强制链上合规检查。
  * **合约升级**: OpenZeppelin UUPS 代理模式。

### 3.2 客户端 (Client Side)

  * **Web 框架**: **Next.js (React)** + TypeScript。
  * **钱包连接**: **Privy** (核心组件)。
      * *功能*：Social Login (Email/Google)、嵌入式钱包生成。
  * **Web3 交互**: **Wagmi + Viem** (替代 Ethers.js，更轻量)。
  * **状态管理**: TanStack Query (用于处理链上异步数据)。
  * **法律签署**: **DocuSign API** (前端嵌入签署页面)。

### 3.3 服务端 (Server Side)

  * **后端语言**:
      * **TypeScript (NestJS)**: 用于处理常规业务逻辑、API 聚合。
      * **Golang**: 用于高性能事件监听 (Event Listener)、私钥管理服务、交易构建 (Tx Builder)。
  * **数据库**: **PostgreSQL** (存储用户数据、房产元数据、法律文件关联)。
  * **链上索引**: **The Graph** 或 **Goldsky** (实时索引链上持有者数据)。
  * **存储**: IPFS (存储房产图片、脱敏后的审计报告) + AWS S3 (存储私有法律文件)。

### 3.4 基础设施与集成 (Infrastructure)

  * **平台钱包**: **Safe (Gnosis Safe)**。
      * *用途*：资金归集 (Treasury)、合约 Admin 权限管理。
  * **KYC/AML**: **Sumsub** 或 Onfido。
  * **托管/MPC**: **Fireblocks** 或 BitGo (可选，用于更高等级的资金托管)。
  * **预言机**: **Chainlink Functions** (用于将后端 NAV 数据推送到链上)。

-----

## 4\. 核心功能模块详情

### 4.1 模块一：身份与合规 (Onboarding & Compliance)

**逻辑流程**：

1.  用户通过 Privy (Email/Google) 登录。
2.  Privy 后台生成嵌入式钱包地址。
3.  前端引导用户进行 KYC (调用 Sumsub SDK)。
4.  Sumsub 返回 `Approved` 状态至后端 (Webhook)。
5.  后端 (Golang/NestJS) 验证回调签名，调用 Fireblocks/Admin Wallet 签名交易。
6.  调用 ERC-3643 合约的 `IdentityRegistry.addClaim()`，将用户地址加入白名单。

**技术要点**：

  * **白名单强制性**：ERC-3643 的 `transfer` 函数会检查接收方是否在白名单内，否则交易 revert。

### 4.2 模块二：资产发行与管理 (Asset Origination)

**逻辑流程**：

1.  **设立 SPV**：线下设立特殊目的公司持有房产。
2.  **上链配置**：管理员在后台输入房产信息（地址、估值、租金回报率），上传法律文件。
3.  **合约部署**：工厂合约 (Factory) 部署一个新的 ERC-3643 代币合约（代表该房产）。
4.  **认购协议**：用户投资前，前端调用 DocuSign API，用户签署 `Subscription Agreement`。后端记录签署状态 ID。

### 4.3 模块三：NAV 计算与价格更新 (NAV Calculation)

**核心公式**：
$$NAV_{Token} = \frac{(\text{房产最新估值} + \text{SPV现金储备} + \text{应收租金}) - (\text{维护成本} + \text{管理费} + \text{负债})}{\text{已发行代币总量}}$$

**执行逻辑 (T+1 更新)**：

1.  **链下估值**：每周期（如每月）由第三方评估机构出具报告，或基于算法模型更新房产价值。
2.  **会计核算**：基金行政人 (Fund Admin) 核算所有费用和坏账减值 (Write-downs)。
3.  **数据推送**：
      * 后端 API 生成包含最新 NAV 的 JSON 数据，并附带审计方签名。
      * **Chainlink Functions** 读取该 API，验证签名。
      * 调用 RWA 合约的 `updatePrice(uint256 newNav)` 函数。
4.  **精度处理**：链下法币 (2位小数) 转链上 (18位小数)，需注意精度丢失，建议使用定点数库。

### 4.4 模块四：交易与资金流 (Investment & Treasury)

**逻辑流程**：

1.  **入金**：用户通过 Privy 钱包将 USDC 存入平台。
2.  **购买 (Mint)**：
      * 用户发起 `buyTokens(amount)` 交易。
      * 合约检查：用户在白名单？DocuSign 已签署？
      * 转移 USDC 至 **Safe 多签钱包**。
      * 合约按当前 NAV 价格 Mint 相应数量的 RWA 代币给用户。
3.  **分红 (Distribute Yield)**：
      * 租金收入进入 Safe 钱包。
      * 管理员将租金兑换为 USDC。
      * 调用合约 `distributeDividends`，根据持仓快照将 USDC 空投或累积到用户余额。

### 4.5 模块五：二级市场 (未来扩展 - Uniswap V4 整合)

*虽然初期以一级市场发行为主，但需为未来二级市场做准备。*

  * **Hook 设计**：利用 Uniswap V4 Hooks，创建一个挂钩了 RWA 白名单检查的 Pool。
  * **功能**：在 V4 Pool 进行 swap 时，Hook 的 `beforeSwap` 钩子会调用 RWA 合约检查买卖双方是否都通过了 KYC。如果未通过，交易直接失败。这使得 RWA 可以在无需许可的 DEX 上进行合规交易。

-----

## 5\. 详细数据流转图 (Data Flow)

```mermaid
sequenceDiagram
    participant User as 用户 (Privy Wallet)
    participant Frontend as 前端 (Next.js)
    participant Backend as 后端 (Go/NestJS)
    participant KYC as Sumsub/DocuSign
    participant Chain as 智能合约 (ERC-3643)
    participant Safe as 资金库 (Gnosis Safe)

    Note over User, Safe: 阶段 1: 身份入驻
    User->>Frontend: 社交登录 (Privy)
    Frontend->>KYC: 上传证件
    KYC-->>Backend: Webhook: 验证通过
    Backend->>Chain: 交易: Add directly to Whitelist
    Chain-->>Chain: 更新 Identity Registry

    Note over User, Safe: 阶段 2: 投资 (Mint)
    User->>Frontend: 点击 "投资 1000 USDC"
    Frontend->>KYC: 检查 DocuSign 签署状态
    Frontend->>Chain: 调用 Mint()
    Chain->>Chain: Check: Whitelist? KYC?
    Chain->>User: Transfer 1000 USDC from User
    User->>Safe: USDC 进入多签金库
    Chain->>User: Mint 1000 RWA Tokens

    Note over User, Safe: 阶段 3: NAV 更新
    Backend->>Backend: 计算最新 NAV (链下)
    Backend->>Chain: Oracle 推送新价格
    Chain-->>Chain: Update Token Price
```

-----

## 6\. 非功能性需求 (Non-Functional Requirements)

1.  **安全性 (Security)**

      * 所有智能合约上线前必须经过至少一家头部机构（如 CertiK, Trail of Bits）审计。
      * 后端 API 必须具备速率限制 (Rate Limiting) 和 DDoS 防护。
      * Safe 多签策略：建议 3/5 签名（3人同意方可转账），且私钥持有者需地理位置分散。

2.  **数据一致性 (Consistency)**

      * 链下数据库 (Postgres) 与链上数据 (The Graph) 需保持最终一致性。建议构建一个 **Reconciliation Service (对账服务)**，每日自动比对链上 Token 总量与链下资产价值。

3.  **可扩展性 (Scalability)**

      * ERC-3643 标准允许在同一身份注册表下发行多个不同的房产代币，无需为每个用户重复做 KYC。

-----

## 7\. 实施路线图 (Roadmap)

  * **Phase 1: MVP 开发 (Month 1-2)**
      * 搭建 Privy + Next.js 前端框架。
      * 部署 Gnosis Safe。
      * 开发基础 ERC-3643 合约。
      * 完成 Sumsub KYC 集成。
  * **Phase 2: 资产上链与 NAV 模块 (Month 3)**
      * 开发后端 NAV 计算逻辑与数据库设计。
      * 集成 Chainlink Functions 进行预言机喂价。
      * 完成 DocuSign 法律文件签署流程。
  * **Phase 3: 测试与审计 (Month 4)**
      * Foundry Fuzz Testing。
      * 合约审计。
      * 主网 Beta 发布，邀请白名单用户测试。




