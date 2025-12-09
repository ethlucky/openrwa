在使用 The Graph 时，核心原则是：“只索引链上发生的、查询成本高昂的、且前端展示需要高频读取的数据。”对于一个 RWA 房地产项目，单纯靠 Go-Ethereum 直连节点（RPC）去查询数据极其缓慢且功能有限（例如：RPC 无法回答“查询某用户过去一年所有的分红记录”）。以下是必须放入 The Graph 进行 Index（索引）的四大核心板块及其详细的数据结构设计：1. 资产与行情板块 (Assets & Market Data)场景：前端“房产大厅”列表页、房产详情页的价格走势图。需要索引的事件 (Events):TokenDeployed (新房产上线)NAVUpdated (净值更新 - 最重要)Transfer (用于计算持有人数)GraphQL 实体设计 (Entity):GraphQLtype Property @entity {
  id: ID!                   # 代币合约地址
  symbol: String!           # 代币符号 (e.g., "RWA-NYC-001")
  totalSupply: BigInt!      # 总发行量
  currentNAV: BigInt!       # 当前最新净值
  holdersCount: Int!        # 持币人数
  isPaused: Boolean!        # 是否暂停交易

  # 关联字段
  navHistory: [NavRecord!]! @derivedFrom(field: "property")
  distributions: [Dividend!]! @derivedFrom(field: "property")
}

type NavRecord @entity {
  id: ID!                   # txHash + logIndex
  property: Property!       # 关联房产
  price: BigInt!            # 当时价格
  timestamp: BigInt!        # 更新时间 (用于画K线图)
}
解决了什么痛点？如果没有 The Graph，你想画出“过去 12 个月的房价走势图”，需要遍历数百万个区块去查找 NAVUpdated 事件，速度极慢。2. 用户持仓与投资组合 (User Portfolio)场景：用户端的“我的资产”仪表盘。需要索引的事件 (Events):Transfer (转账、Mint、Burn)IdentityAdded (白名单状态)GraphQL 实体设计 (Entity):GraphQLtype User @entity {
  id: ID!                   # 钱包地址
  isWhitelisted: Boolean!   # 是否在白名单
  country: Int              # 国籍代码 (用于合规展示)
  identityExpiry: BigInt    # 身份过期时间

  # 关联字段
  balances: [TokenBalance!]! @derivedFrom(field: "user")
}

type TokenBalance @entity {
  id: ID!                   # 用户地址 + 代币地址
  user: User!
  property: Property!
  amount: BigInt!           # 持有数量
  currentValue: BigInt!     # 计算字段 (amount * property.currentNAV)
  sharePercentage: BigDecimal! # 持股比例
}
解决了什么痛点？聚合查询：RPC 只能查“A 有多少 Token B”。The Graph 可以查“列出 A 拥有的所有 RWA 代币及其总价值”，这是前端仪表盘最需要的接口。3. 分红与收益记录 (Dividends & Yield)场景：用户查看“累计收益”，以及管理员查看“历史分发记录”。需要索引的事件 (Events):DividendDeposited (项目方存入租金)DividendClaimed (用户领取租金)GraphQL 实体设计 (Entity):GraphQLtype DividendDistribution @entity {
  id: ID!                   # 分发批次 ID
  property: Property!
  totalAmount: BigInt!      # 本次分红总金额 (USDC)
  timestamp: BigInt!        # 分红时间
  snapshotBlock: BigInt!    # 快照区块高度
}

type UserClaimRecord @entity {
  id: ID!                   # txHash
  user: User!
  property: Property!
  amount: BigInt!           # 领取金额
  timestamp: BigInt!
}
解决了什么痛点？用户想看“我上个月收了多少房租”，这种历史累计数据并不存储在智能合约的 State 变量里，必须靠索引 Logs 来获取。4. 合规与审计追踪 (Compliance & Audit)场景：管理员后台，合规官审查资金流向。需要索引的事件 (Events):DocumentUpdated (链上文档哈希变更)RuleUpdated (合规规则变更)ForcedTransfer (强制执行记录)GraphQL 实体设计 (Entity):GraphQLtype ComplianceLog @entity {
  id: ID!
  property: Property!
  type: String!             # 类型: "FORCE_TRANSFER", "FREEZE_ASSET"
  initiator: Bytes!         # 执行者 (Admin地址)
  targetUser: Bytes!        # 被执行人
  reason: String            # 链上备注
  timestamp: BigInt!
}

type Document @entity {
  id: ID!                   # 文档名称 Hash
  property: Property!
  url: String!              # Arweave/IPFS 链接
  contentHash: Bytes!       # 文件指纹
  lastUpdated: BigInt!
}
解决了什么痛点？透明度：RWA 最重要的是信任。前端可以直接展示：“看，这是最新的审计报告，这是它的链上更新时间”，并且数据来源是 The Graph (链上)，而非你的中心化后端。总结：数据流向分工为了让你更清楚 Postgres 和 The Graph 的界限：数据类型存储位置查询来源例子私有/静态数据PostgresGin API用户的 Email、手机号、KYC 证件照片、未签署的合同。高频/实时状态The GraphGraphQL用户持仓余额、当前 NAV、是否白名单。历史/统计数据The GraphGraphQLNAV 历史走势 (K线)、分红历史记录、所有转账记录。混合数据Postgres (Cache)Gin API房产列表页（因为列表页既需要房产的高清图[Postgres]，也需要当前价格[Graph]。通常由后端聚合这两个数据源后返回给前端）。开发建议在开发 subgraph.yaml 时，特别注意 ERC-3643 的 Proxy 模式。如果你的房产是通过 Factory 部署的，你需要使用 The Graph 的 Data Source Templates (动态数据源) 功能。当 Factory 发出 TokenDeployed 事件时，动态创建并监听这个新合约地址，否则无法索引新上架的房产。