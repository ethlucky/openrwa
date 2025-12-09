点击 "Submit for Approval" (提交审核) 是发行方（Issuer）将资产从“草稿状态”推向“待审核状态”的关键动作。

在成熟的 RWA 系统架构中，这个步骤通常 90% 是链下操作 (Off-chain)，只有 10% 是加密签名操作 (Cryptographic)，通常不直接上链消耗 Gas。

这是为了防止垃圾数据上链、节省 Gas 费，并确保只有经过合规审查的数据才会被写入不可篡改的区块链。

以下是点击该按钮后，系统后台发生的详细全流程拆解：

一、 核心流程概览
前端 (Client): 整理数据 -> 钱包签名 (EIP-712) -> 发送请求。

后端 (Server): 接收文件 -> 混合存储 (minio/Arweave) -> 计算哈希 (Hashing) -> 写入数据库 -> 触发通知。

链上 (Blockchain): 暂无交互 (Smart Contract 通常在管理员审核通过后的“Deploy”阶段才部署)。

二、 详细操作步骤 (Step-by-Step)
第 1 步：前端数据打包与签名 (Client-Side)
发生位置：发行方的浏览器/App

当发行方点击按钮时，前端并不会直接发请求，而是先弹出一个钱包签名框。

数据冻结: 前端将表单中所有的关键信息（资产名称、发行总量、单价、SPV 编号）打包成一个 JSON 对象。

EIP-712 签名 (关键合规步骤):

操作: 调用 MetaMask/WalletConnect 弹出签名请求。

内容: 用户会看到“我承诺上述资产信息的真实性，并提交审核...”。

目的: 这是一个链下的法律承诺。即使数据还没上链，这个签名证明了“是这个发行方的钱包提交了这些数据”。如果未来出现欺诈，这个签名就是法律证据。

发送 Payload: 将 Form Data + Signature 一起发送给后端 API。

第 2 步：文件处理与哈希计算 (Server-Side File Processing)
发生位置：Golang 后端服务

后端接收到请求后，首先处理上传的文件（这步最耗时）。

文件分流存储:

图片/视频: 上传至  minio (Public Bucket) -> 获取 public_url。

审计/估值报告: 上传至 Arweave -> 获取 immutable_link。

敏感合同/SPV文件: 上传至  minio (Private Bucket) -> 获取 private_url。

生成数字指纹 (Hashing):

后端对敏感文件（如房产证 PDF）进行 SHA-256 计算，生成 Hash 值 (e.g., 0xabc...123)。

意义: 这个 Hash 值稍后会被写入智能合约。管理员和托管方下载文件后，计算出的 Hash 必须与此一致，防止文件被偷偷替换。

第 3 步：数据库状态变更 (Database Transaction)
发生位置：PostgreSQL

后端将整理好的元数据写入业务数据库。

创建记录: 在 assets 表中创建新行。

存储关键字段:

status: 从 draft 更新为 pending_approval。

issuer_signature: 存入刚才的 EIP-712 签名。

document_hashes: 存入刚才计算的 PDF 哈希值 JSON 数组。

offchain_data: 存入 minio 和 Arweave 的链接。

生成资产 ID: 系统生成一个内部 ID (e.g., RWA-2025-001)。