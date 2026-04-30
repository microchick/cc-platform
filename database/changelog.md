# Database Changelog

## 2026-04-30 - v1.1 初始数据库设计

### 变更内容

- 新增完整数据库结构文件：`database/schema.sql`。
- 新增初始配置和佣金资金池种子文件：`database/seed.sql`。
- 覆盖以下核心表：
  - `admin_users`
  - `users`
  - `user_risk_records`
  - `system_configs`
  - `config_change_logs`
  - `positions`
  - `position_closure`
  - `inheritance_queue`
  - `recharge_orders`
  - `pending_benefits`
  - `withdraw_requests`
  - `transaction_flows`
  - `commission_pool_accounts`
  - `commission_pool_flows`
  - `commission_records`
  - `deposit_tasks`
  - `deposit_task_stages`
  - `admin_audit_logs`

### 变更原因

根据 `CC分销平台_开发需求总结_v1.1.md`，先落地 MySQL 核心表结构，保证后续开发时用户、众筹位置、继承队列、资金流水、佣金资金池、押金任务、待提现收益和后台配置都有明确的数据承载。

### 关键设计说明

- 使用 `position_closure` 闭包表维护上下级位置关系，便于查询不限层级的下级和继承候选人。
- 使用 `pending_benefits` 单独记录 L5 达标后的待提现收益，避免直接混入普通余额。
- 使用 `commission_pool_accounts` 和 `commission_pool_flows` 记录佣金资金池余额、手动充值、失效本金入池、扣押金入池和佣金出池。
- 使用 `commission_records` 记录志愿者佣金触发条件、待发放/已发放状态和资金池扣款关联。
- 资金相关表保留 `config_snapshot` 字段，用于记录当时生效的金额、人数、周期和费率配置。
- 所有后台配置统一进入 `system_configs`，默认值写入 `database/seed.sql`。

### 对应 SQL

- `database/schema.sql`
- `database/seed.sql`

## 2026-04-30 - v1.1 数据库备注说明

### 变更内容

- 新增 `database/schema_notes.md`。
- 补充所有核心表的用途、关键字段说明、状态枚举说明和核心资金状态流说明。

### 变更原因

`schema.sql` 主要用于执行建表，字段数量较多，仅靠字段名不利于快速理解。新增数据库备注说明文档，方便开发者、运营后台设计和后续 AI 协作时快速理解表结构。

### 对应文件

- `database/schema_notes.md`
