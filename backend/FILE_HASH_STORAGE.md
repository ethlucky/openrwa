# 文件Hash存储实现完成

## ✅ 已实现功能

### 1. **SHA256 Hash计算和存储**

所有上传的文件都会自动计算SHA256 hash并存储，用于：
- **完整性验证** - 确保文件未被篡改
- **去重检测** - 相同文件可通过hash识别
- **法律举证** - 提供文件原始性证明

### 2. **业务场景分析**

| 文件类型 | 存储Hash | 原因 |
|---------|---------|------|
| 营销素材 (marketing) | ✅ 是 | 虽可更新，但需记录每个版本 |
| 信任凭证 (trust) | ✅ **必须** | 审计报告/法律文件需防篡改证明 |
| 敏感文件 (sensitive) | ✅ **必须** | 合同/契据需完整性验证，GDPR要求 |

**结论：所有文件类型都存储hash，因为：**
- 营销素材：虽然可以更新，但需要版本追踪
- 信任凭证：**法律要求**，必须证明文件未被篡改（Arweave本身提供保证，但数据库记录额外一层）
- 敏感文件：**合规要求**，需要完整性验证和审计追踪

### 3. **数据库Schema**

```sql
CREATE TABLE file_uploads (
    id SERIAL PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    storage_type VARCHAR(20) NOT NULL,
    sha256_hash VARCHAR(64) NOT NULL,  -- ⭐ 核心字段
    tx_id VARCHAR(100),                -- Arweave TX ID
    bucket VARCHAR(50),                -- MinIO bucket
    uploaded_by VARCHAR(42),           -- 上传者钱包地址
    asset_id INTEGER,                  -- 关联资产ID
    category VARCHAR(50),              -- 文件分类
    file_size BIGINT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

CREATE INDEX idx_file_uploads_hash ON file_uploads(sha256_hash);
```

### 4. **API响应示例**

#### Trust文件（Arweave）
```json
{
  "url": "http://localhost:9000/trust/uuid_timestamp.pdf",
  "filename": "uuid_timestamp.pdf",
  "size": 24,
  "content_type": "application/pdf",
  "storage_type": "trust",
  "bucket": "trust",
  "sha256_hash": "a1b2c3d4e5f6...",
  "uploaded_at": "2024-11-30T19:15:00Z"
}
```

#### Sensitive文件（MinIO私有）
```json
{
  "url": "http://localhost:9000/sensitive/uuid_timestamp.pdf",
  "filename": "uuid_timestamp.pdf",
  "size": 32,
  "content_type": "application/pdf",
  "storage_type": "sensitive",
  "bucket": "sensitive",
  "sha256_hash": "f6e5d4c3b2a1...",
  "uploaded_at": "2024-11-30T19:15:00Z"
}
```

### 5. **Hash验证API**

**验证文件完整性:**
```bash
GET /upload/verify/:hash
```

**响应:**
```json
{
  "verified": true,
  "file": {
    "filename": "audit-report.pdf",
    "storage_type": "trust",
    "sha256_hash": "a1b2c3...",
    "uploaded_at": "2024-11-30T10:00:00Z"
  },
  "message": "File hash matches database record",
  "immutable": true,
  "verification_time": "2024-11-30T10:00:00Z"
}
```

## 🎯 使用场景

### 场景1: 审计报告上传（Trust)
```bash
curl -F "file=@audit-q4-2024.pdf" \
     -F "category=trust" \
     -F "file_category=audit_report" \
     http://localhost:8080/upload
```
- ✅ 上传到Arweave（永久存储）
- ✅ 计算并存储SHA256
- ✅ 记录上传者地址
- ✅ 关联到资产ID（可选）

### 场景2: 法律合同上传（Sensitive）
```bash
curl -F "file=@spv-agreement.pdf" \
     -F "category=sensitive" \
     -F "file_category=legal_contract" \
     http://localhost:8080/upload
```
- ✅ 上传到MinIO私有桶
- ✅ 计算并存储SHA256
- ✅ 可以删除（GDPR合规）
- ✅ 需要授权才能访问

### 场景3: 验证文件完整性
```bash
# 获取文件hash
HASH="a1b2c3d4..."

# 验证文件
curl http://localhost:8080/upload/verify/$HASH
```

## 📊 Hash的实际用途

### 1. 法律举证
- 在法律纠纷中，可以通过hash证明文件在特定时间点的状态
- 结合区块链时间戳，提供不可篡改的证据

### 2. 去重检测
```sql
-- 查找重复上传的文件
SELECT sha256_hash, COUNT(*) as count 
FROM file_uploads 
GROUP BY sha256_hash 
HAVING COUNT(*) > 1;
```

### 3. 完整性验证
- 定期验证MinIO中的文件是否与数据库记录的hash一致
- 检测存储损坏或篡改

### 4. 版本追踪
```sql
-- 查看同一原始文件的所有版本
SELECT * FROM file_uploads 
WHERE original_filename = 'annual-report.pdf' 
ORDER BY created_at DESC;
```

## 🔒 安全优势

### 对于Trust文件（Arweave）
1. **双重保证**: Arweave提供不可篡改性 + 数据库记录hash
2. **快速验证**: 无需从Arweave下载即可通过数据库验证
3. **审计追踪**: 记录上传时间、上传者、关联资产

### 对于Sensitive文件（MinIO）
1. **完整性监控**: 定期检查文件是否被篡改
2. **访问审计**: 结合hash可以追踪文件访问历史
3. **GDPR合规**: 删除文件后，hash记录仍可保留用于审计

## ⚠️ 重要注意事项

### MetaData存储
**当前实现：**
- URL: 存储在数据库
- Hash: 存储在数据库（主要）+ MinIO metadata（辅助）
- Arweave TX ID: 存储在数据库

**原因：**
- 数据库查询更快
- 可以关联到其他业务数据（asset_id, uploaded_by）
- 便于生成报表和审计

### Arweave的特殊性
虽然Arweave本身就是不可篡改的，但我们仍然在数据库存储hash：
1. **快速验证**: 无需从Arweave下载
2. **业务关联**: 可以关联到资产、用户等
3. **备份**: 万一Arweave网关不可用，仍有记录
4. **审计**: 提供额外的审计层

## 📝 API总结

| 端点 | 方法 | 功能 |
|------|------|------|
| `/upload` | POST | 上传文件（自动计算hash） |
| `/upload/:category` | GET | 列出文件 |
| `/upload/verify/:hash` | GET | 验证文件hash |
| `/upload/:category/:filename` | DELETE | 删除文件（仅sensitive） |

## ✅ 实现完整性

- [x] SHA256 hash计算
- [x] 数据库存储
- [x] MinIO metadata存储
- [x] Arweave上传（含hash）
- [x] Hash验证API
- [x] 文件分类管理
- [x] 上传者追踪
- [x] 资产关联（可选）

所有文件上传now都会自动计算并存储hash，满足法律合规和业务需求！
