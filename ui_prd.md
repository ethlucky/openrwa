为了构建一个高标准、可落地开发的 PRD，我们需要将抽象的功能点转化为具象的**页面布局（Layout）**、**交互元素（Interaction）**和**数据字段（Data Fields）**。

以下是针对四大角色的**详细 UI 界面描述文档**。开发团队可以直接参考此文档进行原型图（Wireframe）和高保真设计图（UI Design）的制作。

---

# 1. 投资者端 (Investor Portal)
**定位：** ToC 端，类似于 Coinbase 或 Robinhood，强调简洁、信任感和资产可视化的美感。
**主要配色：** 深色模式可选，主色调建议使用深蓝（信任）搭配金色（财富/RWA）。

### 1.1 仪表盘 (Dashboard) - 登录后的首页
* **顶部区域 (Hero Section):**
    * **左侧：总资产卡片 (Total Balance)。** 大号字体显示当前账户的总净值（例如 `$12,450.00`），下方小字显示 `+2.4% (24h)` 的涨跌幅。
    * **右侧：未领取收益 (Unclaimed Yield)。** 显示累计的待领取租金（如 `$124.50 USDC`）。
        * **交互按钮：** 一个高亮的绿色按钮 `[Claim All]`，点击触发钱包签名领取收益。
* **中部区域 (Asset Allocation):**
    * **图表：** 一个圆环图 (Donut Chart)，显示资产分布：`30% 住宅地产`、`20% 商业地产`、`50% 现金(USDT)`。
* **底部区域 (Recent Activity):**
    * **列表：** 时间轴风格的交易记录。
        * *Icon (💰)* | *收到租金分红 - Miami Villa* | *+$45.00 USDC* | *2023-10-27*
        * *Icon (🏠)* | *认购成功 - London Apt* | *-1,000.00 USDT* | *2023-10-25*

### 1.2 资产市场 (Marketplace) - 核心购物区
* **左侧侧边栏 (Filters):**
    * **筛选器：** 资产类型（住宅/商业/酒店）、国家（美国/英国/迪拜）、预期年化（5-8% / 8-12%）、状态（募资中/交易中）。
* **主区域 (Grid View):** 3列或4列的卡片布局。
    * **房产卡片 (Card Component):**
        * **封面图：** 房产高清渲染图，左上角标签 `[Commercial]`。
        * **标题：** `Luxury Condo in Manhattan, NY`。
        * **核心数据行：** `APY: 8.5%` | `Term: 3 Years`。
        * **进度条：** 显示募资进度（例如 `75% Funded`），下方显示 `还剩 4 天`。
        * **按钮：** `[View Details]`。

### 1.3 房产详情页 (Property Detail) - 转化页
* **顶部画廊 (Gallery):** 左侧大图 + 右侧小图拼贴，支持点击全屏查看房产照片和视频。
* **右侧吸附栏 (Sticky Action Bar):** 核心交易区。
    * **状态：** `🟢 Open for Investment`。
    * **输入框：** `Amount to Invest (USDT)`，下方有 `Min: $50` 提示。
    * **预估计算器：** 输入金额后自动显示：`预计年租金: $4.25`，`获得份额: 0.002%`。
    * **主按钮：** 大尺寸按钮 `[Invest Now]`。
* **中部详情 Tab 页：**
    * **Tab 1: 概况 (Overview):** 地图定位（Google Maps 集成）、房产描述、周边设施。
    * **Tab 2: 财务 (Financials):** 历史租金表、运营成本明细、预期回报率计算公式。
    * **Tab 3: 文件 (Documents):** 列表展示可下载的 PDF：`资产评估报告.pdf`、`SPV 法律架构.pdf`、`合规审计书.pdf`。

### 1.4 个人中心与合规 (Profile & Settings)
* **KYC 状态栏：**
    * 如果未认证：显示红色警告条 `⚠️ 您尚未完成身份认证，无法交易。` -> 按钮 `[Start KYC]`。
    * 如果已认证：显示绿色徽章 `✅ Identity Verified`。
* **合格投资者认证 (Accreditation):**
    * 卡片显示：`Status: Not Accredited`。
    * 操作：`[Apply for Upgrade]` -> 跳转上传资产证明/收入证明的流程。
* **安全设置：** 绑定 2FA（Google Authenticator）、查看已授权的合约列表。

---

# 2. 发行方端 (Issuer Portal)
**定位：** B2B 管理后台，功能类似 Shopify 商家后台，强调流程引导和数据录入。

### 2.1 发行概览 (Issuer Dashboard)
* **数据看板 (Stats Cards):**
    * `Total Raised`: $5,000,000 (已募资总额)。
    * `Active Assets`: 3 (运营中资产)。
    * `Investors`: 1,240 (独立持币地址数)。
* **待办事项列表 (Action Required):**
    * `🔴 [Urgent] Verify Wallet for Asset #102`。
    * `🟠 [Pending] Upload Q3 Financial Report for Asset #005`。

### 2.2 创建资产向导 (Create Asset Wizard) - 分步表单
* **顶部进度条 (Stepper):** `Basic Info` -> `SPV Legal` -> `Tokenomics` -> `Review`。
* **Step 1 基本信息：** 输入房产地址、Google Maps 坐标、上传高清图片（支持拖拽）、填写描述文案。
* **Step 2 法律结构：**
    * 输入 SPV 公司名称、注册号。
    * 上传 `Deed of Trust` (信托契据) 和 `Title Report` (产权报告)。
* **Step 3 代币模型：**
    * 输入 `Token Symbol` (e.g., RWA-NY01)。
    * 输入 `Hard Cap` (硬顶金额) 和 `Soft Cap` (软顶金额)。
    * 输入 `Token Price` (e.g., $1.00)。
* **Step 4 提交：** 点击 `[Submit for Approval]`，状态变为 `Pending Admin Review`。

### 2.3 资产运维与分红 (Asset Operations)
* **资产列表：** 表格展示。
    * 列：`Asset Name`, `Status (Fundraising/Active)`, `Next Dividend Date`.
    * 操作：`[Manage]`.
* **分红管理弹窗 (Dividend Modal):** 点击 Manage 后进入。
    * **输入：** `Distributable Cash (USDC)` 输入本期要分发的租金总额。
    * **上传：** 上传银行转账回单（证明 SPV 确实有这笔钱）。
    * **预览：** 系统自动计算 `Yield per Token: $0.04`。
    * **确认：** 点击 `[Execute Distribution]` -> 触发钱包多签交易。

---

# 3. 管理员端 (Admin Console)
**定位：** 内部风控与运营系统，类似 Retool 或 Ant Design Pro，强调数据密度和权限控制。

### 3.1 超级看板 (Global Overview)
* **系统健康度：**
    * `Total Value Locked (TVL)`: 平台总资产规模。
    * `Protocol Fees`: 本月累积的手续费收入。
    * `Gas Tank`: 后端用于支付 Gas 的钱包余额（低余额变红预警）。
* **实时风控流 (Risk Feed):**
    * 滚动显示系统日志：`User 0x12... try to buy from Blocked Country (Iran) - Blocked.`

### 3.2 审核中心 (Review Center)
这是一个**分屏 (Split Screen)** 界面，专为高效审核设计。
* **左侧：申请列表 (Queue)。** 列表项显示 `Asset: London Apt` 或 `KYC: John Doe`。
* **右侧：详情审核区。**
    * **上部：** 显示用户提交的原始资料（如 PDF 预览、证件照片）。
    * **下部：** 审核表单。
        * `Document Hash Match?` [Yes/No]
        * `Appraisal Value Reasonable?` [Yes/No]
        * `Admin Note:` 输入拒绝理由或备注。
    * **底部按钮组：** 绿色 `[Approve & Deploy]`（直接部署合约） / 红色 `[Reject]`。

### 3.3 用户与合规管理 (User & Compliance)
* **用户全库 (User Table):**
    * 支持按 `Wallet Address`, `Email`, `Identity ID` 搜索。
    * 列：`KYC Status`, `Country`, `Accredited Level`, `Risk Score`.
    * **行操作：** 点击 `[More]` -> 选择 `Freeze Account`（冻结该用户代币）或 `Force Transfer`（根据法庭令强制划转）。
* **黑名单设置 (Blacklist):**
    * 输入钱包地址或国家代码，添加到全局拦截列表。

---

# 4. 托管方端 (Custodian / Trustee Portal)
**定位：** 极简的安全确认工具，类似 Gnosis Safe 的多签界面，供第三方机构（银行/信托/审计）使用。

### 4.1 待办签名箱 (Signature Inbox)
* **界面逻辑：** 这是一个任务列表，也是该角色的主页。
* **任务卡片：**
    * **类型：** `Fund Release` (资金释放) 或 `Asset Verification` (资产确权)。
    * **描述：** `Issuer requested to withdraw $5,000,000 USDT to Bank Account ****-1234`.
    * **倒计时：** `Expires in 24 hours`.
    * **操作：** 点击进入详情。

### 4.2 资产确权详情页 (Verification Detail)
* **链下数据区：** 显示发行方上传的房产证原件扫描件。
* **链上数据区：** 显示智能合约中记录的 `Document Hash`。
* **操作表单：**
    * **核对确认：** 勾选 `I certify that I have verified the physical deed`.
    * **输入外部ID：** 填写政府土地局的登记编号。
    * **签名：** 点击 `[Sign & Verify]` -> 弹出硬件钱包（Ledger/Trezor）连接提示，进行私钥签名。

### 4.3 储备证明上传 (Proof of Reserve)
* **历史记录表：** 显示过去每个月的储备金更新记录。
* **更新数据弹窗：**
    * **日期：** 选择快照日期。
    * **银行余额：** 输入当前 SPV 银行账户的法币余额。
    * **附件：** 拖拽上传带有银行盖章的 PDF 对账单。
    * **预言机触发：** 点击 `[Push to Oracle]`，Chainlink 节点将抓取此数据并更新链上 NAV。

---

### 总结：界面设计的核心差异

| 角色 | 界面关键词 | 核心交互模式 |
| :--- | :--- | :--- |
| **投资者** | **诱惑、便捷** | 浏览商品 -> 点击购买 -> 查看收益 |
| **发行方** | **录入、进度** | 填写表单 -> 提交审核 -> 分发资金 |
| **管理员** | **监控、开关** | 查看列表 -> 审核通过/拒绝 -> 配置参数 |
| **托管方** | **严谨、核对** | 查看单据 -> 硬件钱包签名确认 |



公共营销素材	房产高清图、视频、3D漫游、宣传册	本地minio 	追求加载速度和用户体验，不需要永久存储，随时可能更新。
公共信任凭证	审计报告、脱敏的房产估值报告、通用法律模板	本地Arweave	需要“不可篡改”和“永久性”来建立投资者信任。
敏感/合规文件	SPV 原始契据、股东详细名册、未脱敏的合同	本地minio(私有桶) 必须中心化存储。涉及隐私 (GDPR) 和商业机密，且法律上要求必须具备“删除权”。

先从Create New Asset流程的整个存储方式的话按照以上规则，重新实现刚才的功能