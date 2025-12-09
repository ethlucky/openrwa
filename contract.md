基于我们确定的 **ERC-3643 (T-REX)** 标准，针对房地产 RWA 项目，合约端的功能实现远比普通 ERC-20 复杂。它需要把法律合规性（Compliance）写在代码里，同时支持房地产特有的业务逻辑（如分红、估值更新）。

以下是智能合约端必须实现的**6大核心模块**及其具体功能接口（Interface）：

-----

### 1\. 身份注册表模块 (Identity Registry)

**核心目的**：这是 RWA 的“看门人”。确保存有 Token 的地址都已经通过了 KYC，且身份信息已上链（以 Hash 形式）。

  * **`addClaim(address user, uint16 country, bytes32 identityHash)`**
      * **功能**：当 Gin 后端确认 Sumsub KYC 通过后，调用此函数将用户地址加入白名单。
      * **参数**：
          * `country`: 用户国籍代码 (ISO 3166)，用于后续做合规限制（如：禁止某国用户购买）。
          * `identityHash`: 链下身份文件的哈希值，用于审计对应关系。
  * **`removeClaim(address user)`**
      * **功能**：当用户 KYC 过期或被列入黑名单时，移除其持有/接收代币的资格。
  * **`isVerified(address user)`**
      * **功能**：查询某个地址是否合规。这是转账逻辑中被高频调用的“只读”函数。

### 2\. 合规规则模块 (Compliance Modules)

**核心目的**：实现可插拔的法律限制规则。

  * **`canTransfer(address from, address to, uint256 amount)`**
      * **功能**：这是 ERC-3643 的核心钩子函数。**每一次**转账前都会自动触发。
      * **实现逻辑**：
        1.  检查 `to` 地址是否在 Identity Registry 中。
        2.  检查 `from` 和 `to` 的国籍是否在允许列表。
        3.  检查是否超过单人最大持仓限制（防止恶意收购）。
        4.  检查是否处于锁定期（Lock-up Period）。
      * **返回**：如果所有检查通过，返回 True，否则交易 Revert。
  * **`setComplianceModule(address module)`**
      * **功能**：允许你在不更换代币合约的情况下，更换合规规则（例如：法律变更，允许更多国家投资者入场）。

### 3\. 代币核心模块 (Token Core)

**核心目的**：基于 ERC-20，但对其标准方法进行了“魔改”以适应监管。

  * **`mint(address to, uint256 amount)`**
      * **功能**：发行代币。
      * **限制**：只能由 Admin 或 Agent 角色调用。通常在用户入金并在前端签署认购协议后触发。
  * **`burn(address user, uint256 amount)`**
      * **功能**：销毁代币。用于房产出售后清算，或用户赎回资金。
  * **`forcedTransfer(address from, address to, uint256 amount)`**
      * **RWA 刚需功能**：这是与普通 Crypto 最不同的地方。
      * **场景**：如果用户私钥丢失，或者法院判决强制执行资产冻结/转移，平台管理员（Admin）必须有权强制将代币从用户 A 转移到用户 B。**这是法律合规的要求。**
  * **`pause() / unpause()`**
      * **功能**：紧急熔断。如果发现合约漏洞或房产发生重大法律纠纷，暂停所有转账。

### 4\. 资产估值模块 (Valuation / NAV)

**核心目的**：存储房产的价值，让链上价格锚定现实。

  * **`updateNAV(uint256 totalValuation, uint256 supply)`**
      * **功能**：更新净资产价值。
      * **调用者**：仅限预言机（Oracle）或 NAV Manager 角色。
      * **逻辑**：存储最新的 NAV 价格和时间戳。
      * `tokenPrice = totalValuation / supply` (简化逻辑)。
  * **`getLatestNAV()`**
      * **功能**：前端和外部 DeFi 协议读取当前代币对应的法币价值。

### 5\. 分红/收益模块 (Dividend Distribution)

**核心目的**：处理房租收益的分发。建议使用“拉取模式(Pull)”或“快照分发”。

  * **`depositDividend(address token, uint256 amount)`**
      * **功能**：管理员将租金（如 USDC）存入分红合约。
  * **`createSnapshot()`**
      * **功能**：记录当前区块高度的所有持币人余额。确保分红是发给“此时此刻”的持有者。
  * **`claimDividend()`**
      * **功能**：用户自己来领取应得的租金（减少项目方的 Gas 消耗）。
      * **计算**：`用户分红 = (用户快照余额 / 总发行量) * 总租金池`。

### 6\. 文档存证模块 (Document Management)

**核心目的**：将链下法律文件与链上代币绑定。

  * **`setDocument(bytes32 name, string uri, bytes32 documentHash)`**
      * **功能**：上传文件索引。
      * **参数**：
          * `uri`: 这里填你的 Arweave 链接（如 `ar://...`）或 MinIO 链接。
          * `documentHash`: 文件的 SHA-256 哈希值，用于证明文件未被篡改。
  * **`getDocument(bytes32 name)`**
      * **功能**：获取特定文档（如“房产审计报告”）的链接和哈希。

-----

### 总结：合约开发的工作流

为了实现上述功能，你的合约目录结构（Foundry）大概是这样的：

```text
contracts/
├── registry/
│   ├── IdentityRegistry.sol       // 身份存储 (Module 1)
│   ├── TrustedIssuersRegistry.sol
├── compliance/
│   ├── ModularCompliance.sol      // 合规引擎 (Module 2)
│   ├── modules/
│       ├── CountryAllowModule.sol // 国籍限制逻辑
│       ├── MaxBalanceModule.sol   // 持仓上限逻辑
├── token/
│   ├── RealEstateToken.sol        // 核心代币 (Module 3 & 4 & 6)
├── dividend/
│   ├── DividendDistributor.sol    // 分红合约 (Module 5)
```

**最核心的差异点提醒**：
千万不要直接写死 `transfer` 函数。一定要在 ERC-20 的 `_beforeTokenTransfer` 钩子中调用 `IdentityRegistry` 和 `Compliance` 模块的检查函数。这是 RWA 合规的基石。