# CC分销平台部署文档

## 环境要求

- Golang 1.21+
- Node.js 18+
- MySQL 8.0+
- Git

## 数据库初始化

1. 创建数据库

```sql
CREATE DATABASE cc_platform CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. 执行数据库脚本

```bash
mysql -u root -p cc_platform < database/schema.sql
mysql -u root -p cc_platform < database/seed.sql
```

## 后端部署

1. 进入后端目录

```bash
cd backend
```

2. 安装依赖

```bash
go mod download
```

3. 配置环境变量

```bash
export DB_HOST=127.0.0.1
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=cc_platform
export PORT=8080
```

4. 编译运行

```bash
go build -o cc-platform ./cmd/main.go
./cc-platform
```

或使用开发模式运行：

```bash
go run ./cmd/main.go
```

## 前端部署

1. 进入前端目录

```bash
cd frontend
```

2. 安装依赖

```bash
npm install
```

3. 配置环境变量

创建 `.env.local` 文件：

```
API_BASE_URL=http://localhost:8080
```

4. 开发模式运行

```bash
npm run dev
```

5. 生产构建

```bash
npm run build
npm start
```

## 生产环境部署建议

### 后端

- 使用 systemd 或 supervisor 管理进程
- 配置 Nginx 反向代理
- 启用 HTTPS
- 配置日志轮转
- 定期备份数据库

### 前端

- 使用 PM2 或 systemd 管理 Next.js 进程
- 配置 Nginx 静态文件缓存
- 启用 CDN 加速
- 配置 SSL 证书

### 数据库

- 配置主从复制
- 定期备份
- 监控慢查询
- 优化索引

## 定时任务配置

以下内部接口需要配置定时任务调用：

```bash
# 每5分钟检查晋级
curl -H "X-Internal-Token: internal-task-token-change-in-production" \
  -X POST http://localhost:8080/api/internal/position/check-upgrades \
  -d '{"position_id": 0}'

# 每10分钟处理继承队列
curl -H "X-Internal-Token: internal-task-token-change-in-production" \
  -X POST http://localhost:8080/api/internal/position/inherit \
  -d '{"position_id": 0, "reason": "timeout"}'

# 每小时检查押金任务阶段
curl -H "X-Internal-Token: internal-task-token-change-in-production" \
  -X POST http://localhost:8080/api/internal/deposit-task/check-stages \
  -d '{"task_id": 0}'

# 每30分钟重试待发放佣金
curl -H "X-Internal-Token: internal-task-token-change-in-production" \
  -X POST http://localhost:8080/api/internal/commissions/retry-pending \
  -d '{"limit": 100}'
```

## 安全注意事项

1. 修改 JWT 密钥：在 `system_configs` 表中配置 `jwt_secret`
2. 修改内部任务 Token：在代码中修改 `getInternalToken()` 返回值
3. 配置 CORS 白名单
4. 启用 HTTPS
5. 定期更新依赖包
6. 监控异常登录和交易
