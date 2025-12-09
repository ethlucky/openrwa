# RWA Storage System Setup

## 存储架构

根据文件类型和用途，系统使用三层存储：

| 类型 | 存储后端 | 访问权限 | 用途 |
|------|---------|---------|------|
| **营销素材** (marketing) | MinIO 公开桶 | 公开访问 | 房产图片、视频、3D漫游、宣传册 |
| **信任凭证** (trust) | Arweave/MinIO | 公开访问 | 审计报告、估值报告、法律模板 |
| **敏感文件** (sensitive) | MinIO 私有桶 | 需要授权 | SPV契据、股东名册、未脱敏合同 |

## 快速启动

### 1. 启动MinIO (Docker)

```bash
cd /Users/eva/Documents/work/rwa/backend
docker-compose up -d
```

**服务端口:**
- MinIO API: http://localhost:9000
- MinIO Console: http://localhost:9001
- PostgreSQL: localhost:5432
- Redis: localhost:6379

**MinIO 登录:**
- Username: `minioadmin`
- Password: `minioadmin`

### 2. 验证MinIO运行

```bash
# 检查MinIO状态
curl http://localhost:9000/minio/health/live

# 访问MinIO控制台
open http://localhost:9001
```

### 3. 启动后端服务器

```bash
# 确保.env中有MinIO配置
go run cmd/server/main.go
```

## 文件上传API

### 端点: `POST /upload`

**请求参数:**
- `file`: 上传的文件
- `category`: 文件类别
  - `marketing` - 营销素材 (最大50MB)
  - `trust` - 信任凭证 (最大10MB)
  - `sensitive` - 敏感文件 (最大10MB)

**示例:**

```bash
# 上传营销图片
curl -F "file=@property.jpg" -F "category=marketing" \
  http://localhost:8080/upload

# 上传审计报告
curl -F "file=@audit-report.pdf" -F "category=trust" \
  http://localhost:8080/upload

# 上传敏感文件
curl -F "file=@contract.pdf" -F "category=sensitive" \
  http://localhost:8080/upload
```

**响应:**
```json
{
  "url": "http://localhost:9000/marketing/uuid_timestamp.jpg",
  "category": "marketing",
  "size": 1024567,
  "storage": "marketing"
}
```

## 存储桶结构

MinIO自动创建以下桶：

```
rwa-minio/
├── marketing/     (公开访问)
│   ├── property-images/
│   ├── videos/
│   └── brochures/
├── trust/         (公开访问)
│   ├── audit-reports/
│   ├── valuations/
│   └── legal-templates/
└── sensitive/     (私有访问)
    ├── contracts/
    ├── spv-documents/
    └── shareholder-records/
```

## 前端集成

### TypeScript/React

```typescript
import { uploadFile } from '@/lib/api';

// 上传营销图片
const handleUpload = async (file: File) => {
  const result = await uploadFile(file, 'marketing');
  console.log('Uploaded to:', result.url);
};

// 上传审计报告 (不可篡改)
const uploadAuditReport = async (file: File) => {
  const result = await uploadFile(file, 'trust');
  // URL将是Arweave链接（生产环境）或MinIO链接（开发环境）
};
```

### API Client (`lib/api.ts`)

已存在的`uploadFile`函数会自动路由到正确的存储后端。

## 生产环境配置

### Arweave Integration (信任凭证)

对于 `trust` 类别的文件，生产环境应使用Arweave：

```go
// 在 storage/storage_service.go 中实现
func (s *StorageService) uploadToArweave(file io.Reader) (string, error) {
    // 1. 使用 Irys SDK
    // 2. 上传到 Arweave
    // 3. 返回 TX ID
    return "https://arweave.net/tx-id", nil
}
```

**所需依赖:**
```bash
# Arweave Go SDK (待实现)
go get github.com/everFinance/goar
```

### MinIO生产配置

```yaml
# docker-compose.prod.yml
services:
  minio:
    image: minio/minio:latest
    environment:
      MINIO_ROOT_USER: ${MINIO_ROOT_USER}
      MINIO_ROOT_PASSWORD: ${MINIO_ROOT_PASSWORD}
    volumes:
      - /data/minio:/data
    deploy:
      replicas: 4  # 分布式部署
```

## 文件删除

**只允许删除敏感文件** (GDPR合规):

```bash
curl -X DELETE http://localhost:8080/storage/sensitive/filename.pdf
```

营销素材和信任凭证**不可删除**（不可篡改性）。

## 故障排除

### MinIO连接失败

```bash
# 检查Docker容器
docker ps | grep minio

# 重启MinIO
docker-compose restart minio

# 查看日志
docker-compose logs minio
```

### 桶不存在

MinIO会自动创建桶，但如果失败：

```bash
# 手动创建桶
docker-compose exec minio mc mb /data/marketing
docker-compose exec minio mc mb /data/trust
docker-compose exec minio mc mb /data/sensitive
```

### 文件访问权限问题

```bash
# 设置public桶为公开访问
docker-compose exec minio mc anonymous set download /data/marketing
docker-compose exec minio mc anonymous set download /data/trust
```

## 监控和限制

### 存储配额

在MinIO Console中设置每个桶的配额：

- `marketing`: 100GB
- `trust`: 50GB
- `sensitive`: 200GB

### 访问日志

```bash
# 查看MinIO访问日志
docker-compose logs -f minio | grep PUT
```

## 备份策略

### 敏感文件备份 (必须加密)

```bash
# 使用 restic 或 duplicity 加密备份
restic backup /data/minio/sensitive --repo s3:s3.amazonaws.com/rwa-backups
```

### 信任凭证

Arweave上的文件自动永久保存，无需备份。

---

## 完整启动流程

```bash
# 1. 启动所有服务
cd /Users/eva/Documents/work/rwa/backend
docker-compose up -d

# 2. 等待服务就绪
sleep 10

# 3. 验证MinIO
curl http://localhost:9000/minio/health/live

# 4. 启动后端
go run cmd/server/main.go

# 5. 测试上传
curl -F
 "file=@test.jpg" -F "category=marketing" \
  http://localhost:8080/upload
```

访问MinIO Console: http://localhost:9001 (minioadmin/minioadmin)
