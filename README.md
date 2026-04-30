# CC分销平台

## 项目简介

CC分销平台是一个包含用户注册、实名认证、充值激活、角色选择、推荐关系、众筹晋级、位置继承、系统分配、押金任务、提现审核、后台配置和资金流水记录的分销平台。

## 技术栈

- **前端**：Next.js 14 (App Router) + TypeScript + TailwindCSS
- **后端**：Golang + Gin Framework
- **数据库**：MySQL 8.0+

## 项目结构

```
cc-platform/
├── backend/                    # Golang后端
│   ├── cmd/
│   │   └── main.go            # 应用入口
│   ├── internal/
│   │   ├── database/          # 数据库连接
│   │   ├── handler/           # HTTP处理器
│   │   ├── middleware/        # 中间件
│   │   ├── model/             # 数据模型
│   │   ├── repository/        # 数据访问层
│   │   └── service/           # 业务逻辑层
│   └── go.mod
├── frontend/                   # Next.js前端
│   ├── src/
│   │   ├── app/               # 页面路由
│   │   ├── lib/               # 工具库
│   │   └── components/        # 组件
│   ├── package.json
│   └── next.config.js
├── database/                   # 数据库脚本
│   ├── schema.sql             # 数据库结构
│   ├── seed.sql               # 初始数据
│   └── changelog.md           # 变更日志
├── docs/                       # 文档
│   └── api.md                 # API文档
├── DEPLOYMENT.md              # 部署文档
└── README.md
```

## 快速开始

### 1. 初始化数据库

```bash
mysql -u root -p cc_platform < database/schema.sql
mysql -u root -p cc_platform < database/seed.sql
```

### 2. 启动后端

```bash
cd backend
go mod download
export DB_HOST=127.0.0.1
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=cc_platform
go run ./cmd/main.go
```

后端服务将在 `http://localhost:8080` 启动

### 3. 启动前端

```bash
cd frontend
npm install
npm run dev
```

前端服务将在 `http://localhost:3000` 启动

## 功能模块

### 用户端

- 用户注册/登录
- 实名认证
- 充值支付
- 角色升级（志愿者/众筹者）
- 团队管理
- 位置管理
- 提现申请
- 押金任务
- 资金流水

### 后台管理

- 用户管理
- 充值订单管理
- 提现审核
- 佣金资金池管理
- 风控审核
- 系统配置
- 继承队列管理
- 佣金记录管理

## API文档

详细API文档请参考：[docs/api.md](docs/api.md)

## 部署文档

详细部署文档请参考：[DEPLOYMENT.md](DEPLOYMENT.md)

## 核心业务规则

### 角色模式

1. **志愿者模式**
   - 无需充值
   - 推荐新用户获得佣金
   - 余额达到入场金额可升级为众筹者

2. **众筹者模式**
   - 支付入场金额激活L1
   - 推荐下级晋级（L1-L5）
   - 完成L5后获得目标收益

### 资金拆分

- 入场金额：300元（可配置）
- 返还上级本金：100元（可配置）
- 向上4级分账：200元（可配置）

### 佣金资金池

- 志愿者佣金来源
- 失效本金入池
- 押金扣除入池
- 后台手动充值

### 押金任务

- L5收益提现时扣除押金
- 按阶段检查推荐人数
- 未达标扣款入佣金池

## 开发说明

### 后端开发

- 使用 Gin 框架处理HTTP请求
- Repository 层负责数据库操作
- Service 层实现业务逻辑
- Handler 层处理请求参数和响应

### 前端开发

- 使用 Next.js 14 App Router
- TypeScript 类型安全
- TailwindCSS 样式
- Zustand 状态管理
- Axios HTTP请求

## 许可证

本项目仅供学习和参考使用。
