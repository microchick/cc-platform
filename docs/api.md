# CC分销平台 API 接口文档（v1.1）

> 技术栈：Golang REST API / MySQL  
> 鉴权方式：用户端使用 Bearer Token；后台端使用 Admin Bearer Token  
> 响应格式：统一 JSON  
> 本文档基于：`CC分销平台_开发需求总结_v1.1.md` 与 `database/schema.sql`

---

## 一、通用约定

### 1.1 Base URL

```text
用户端：/api
后台端：/api/admin
内部任务：/api/internal
```

### 1.2 通用响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

### 1.3 通用错误码

| code | 说明 |
|---:|---|
| `0` | 成功 |
| `400` | 请求参数错误 |
| `401` | 未登录或 Token 无效 |
| `403` | 无权限 |
| `404` | 资源不存在 |
| `409` | 状态冲突，例如重复提交、订单已处理 |
| `422` | 业务规则不满足 |
| `500` | 服务器错误 |

### 1.4 分页参数

```text
page: 当前页，默认 1
page_size: 每页数量，默认 20，最大 100
```

分页响应：

```json
{
  "items": [],
  "page": 1,
  "page_size": 20,
  "total": 100
}
```

---

## 二、用户认证与资料

### 2.1 注册

`POST /api/auth/register`

说明：

- 注册时记录手机号、设备指纹、IP、邀请人。
- 是否短信验证由 `phone_sms_verify_enabled` 配置控制。
- 注册成功后触发风控检查。
- 如果志愿者佣金触发条件为 `registered`，注册成功后可创建佣金记录。

请求：

```json
{
  "username": "user001",
  "password": "password123",
  "phone": "13800000000",
  "invite_code": "ABC123",
  "device_fingerprint": "device-id",
  "sms_code": ""
}
```

响应：

```json
{
  "user_id": 1,
  "token": "jwt-token",
  "role": "volunteer",
  "risk_level": "normal"
}
```

### 2.2 登录

`POST /api/auth/login`

请求：

```json
{
  "username": "user001",
  "password": "password123",
  "device_fingerprint": "device-id"
}
```

响应：

```json
{
  "token": "jwt-token",
  "user": {
    "id": 1,
    "username": "user001",
    "role": "volunteer",
    "level": 0,
    "status": "active"
  }
}
```

### 2.3 获取个人信息

`GET /api/user/profile`

响应：

```json
{
  "id": 1,
  "username": "user001",
  "phone": "13800000000",
  "real_name": "张三",
  "role": "participant",
  "level": 2,
  "balance": "300.00",
  "frozen_balance": "0.00",
  "deposit_total": "1200.00",
  "deposit_available": "900.00",
  "pending_benefit_total": "16200.00",
  "status": "active",
  "risk_level": "normal"
}
```

### 2.4 提交实名认证

`PUT /api/user/real-name`

说明：

- 姓名和身份证提交后原则上不可修改。
- 提交后触发同实名风控检查。
- 如果志愿者佣金触发条件为 `real_name_verified`，实名成功后可触发佣金。

请求：

```json
{
  "real_name": "张三",
  "id_card": "110101199001011234"
}
```

响应：

```json
{
  "verified": true,
  "real_name_verified_at": "2026-04-30T10:00:00+08:00"
}
```

### 2.5 绑定提现账户

`PUT /api/user/withdraw-account`

说明：

- 提现账户姓名默认使用实名姓名，不允许用户自行改名。
- 提现方式是否开放由后台配置控制。

请求：

```json
{
  "withdraw_method": "alipay",
  "account_no": "user@example.com"
}
```

响应：

```json
{
  "withdraw_account_name": "张三",
  "withdraw_method": "alipay",
  "account_no": "user@example.com"
}
```

---

## 三、角色、充值与众筹入场

### 3.1 创建充值订单

`POST /api/recharge/create`

说明：

- 用于众筹者入场、重新参与押金或其他充值。
- 支付方式开放状态由 `payment_methods_enabled` 控制。
- PayPal、信用卡等展示但未开放方式，应返回未开放提示。

请求：

```json
{
  "amount": "300.00",
  "pay_method": "usdt",
  "purpose": "entry_fee"
}
```

响应：

```json
{
  "order_no": "RC202604300001",
  "amount": "300.00",
  "pay_method": "usdt",
  "status": "pending",
  "pay_url": "https://pay.example.com/order/RC202604300001"
}
```

### 3.2 支付回调

`POST /api/recharge/callback`

说明：

- 支付渠道调用。
- 必须验签、校验金额、保证幂等。
- 支付成功后按配置执行入场金额拆分。

请求示例：

```json
{
  "order_no": "RC202604300001",
  "amount": "300.00",
  "status": "success",
  "trade_no": "PAY123",
  "sign": "signature"
}
```

响应：

```json
{
  "processed": true
}
```

### 3.3 升级为众筹者

`PUT /api/user/upgrade-role`

说明：

- 志愿者余额达到入场金额，或用户完成充值后，可升级为众筹者。
- 激活成功后创建 L1 `positions`。
- 如果邀请人是志愿者，则根据规则进入系统分配机制。
- 如果邀请人是晋级中的众筹者，则成为其直属下级。

请求：

```json
{
  "source": "balance",
  "recharge_order_no": ""
}
```

响应：

```json
{
  "role": "participant",
  "level": 1,
  "position_id": 1001,
  "parent_position_id": 900
}
```

### 3.4 当前众筹位置

`GET /api/position/current`

响应：

```json
{
  "position_id": 1001,
  "level": 2,
  "status": "active",
  "join_time": "2026-04-30T10:00:00+08:00",
  "expected_team_size": 3,
  "current_team_size": 3,
  "direct_completed_count": 1,
  "next_level_requirements": {
    "level": 3,
    "required_invites": 9,
    "deadline_days": 14
  }
}
```

---

## 四、团队与位置

### 4.1 团队树

`GET /api/team/tree`

查询参数：

```text
position_id: 可选，默认当前有效位置
depth: 查询深度，默认 3
```

响应：

```json
{
  "position_id": 1001,
  "user_id": 1,
  "level": 2,
  "children": [
    {
      "position_id": 1002,
      "user_id": 2,
      "level": 1,
      "status": "active",
      "children": []
    }
  ]
}
```

### 4.2 重新发起众筹

`POST /api/position/restart`

说明：

- 用户失效后重新参与，默认需缴纳 `restart_deposit_amount`。
- 重新参与会创建新位置，历史位置保留。

请求：

```json
{
  "recharge_order_no": "RC202604300002"
}
```

响应：

```json
{
  "position_id": 2001,
  "level": 1,
  "status": "active",
  "deposit_amount": "1200.00"
}
```

---

## 五、资金流水、待提现收益与提现

### 5.1 资金流水列表

`GET /api/transaction/list`

查询参数：

```text
type: 可选，流水类型
page: 页码
page_size: 每页数量
```

响应：

```json
{
  "items": [
    {
      "flow_no": "TF202604300001",
      "type": "commission",
      "amount": "300.00",
      "balance_before": "0.00",
      "balance_after": "300.00",
      "created_at": "2026-04-30T10:00:00+08:00"
    }
  ],
  "page": 1,
  "page_size": 20,
  "total": 1
}
```

### 5.2 待提现收益列表

`GET /api/pending-benefit/list`

响应：

```json
{
  "items": [
    {
      "benefit_no": "PB202604300001",
      "amount": "16200.00",
      "platform_fee_amount": "300.00",
      "deposit_amount": "1200.00",
      "actual_amount": "14700.00",
      "status": "pending"
    }
  ]
}
```

### 5.3 申请提现

`POST /api/withdraw/apply`

说明：

- 支持普通余额提现和 L5 待提现收益提现。
- L5 收益提现需关联 `pending_benefit_no`。
- 所有提现进入人工审核。

请求：

```json
{
  "pending_benefit_no": "PB202604300001",
  "amount": "16200.00",
  "withdraw_method": "alipay",
  "account_no": "user@example.com"
}
```

响应：

```json
{
  "request_no": "WD202604300001",
  "amount": "16200.00",
  "fee_amount": "300.00",
  "deposit_amount": "1200.00",
  "actual_amount": "14700.00",
  "status": "pending"
}
```

### 5.4 提现记录

`GET /api/withdraw/list`

响应：

```json
{
  "items": [
    {
      "request_no": "WD202604300001",
      "amount": "16200.00",
      "actual_amount": "14700.00",
      "status": "pending",
      "created_at": "2026-04-30T10:00:00+08:00"
    }
  ]
}
```

---

## 六、押金任务

### 6.1 押金任务状态

`GET /api/deposit-task/status`

响应：

```json
{
  "task_no": "DT202604300001",
  "total_deposit": "1200.00",
  "remaining_deposit": "900.00",
  "required_invites": 6,
  "completed_invites": 2,
  "refund_required_invites": 4,
  "refunded_invites": 1,
  "refund_amount_per_invite": "300.00",
  "next_check_date": "2026-05-30",
  "deadline": "2026-07-29",
  "status": "in_progress"
}
```

### 6.2 押金任务阶段记录

`GET /api/deposit-task/stages`

响应：

```json
{
  "items": [
    {
      "stage_no": 1,
      "period_start": "2026-04-30",
      "period_end": "2026-05-30",
      "required_invites": 2,
      "completed_invites": 1,
      "deducted_amount": "300.00",
      "status": "deducted"
    }
  ]
}
```

---

## 七、后台认证

### 7.1 后台登录

`POST /api/admin/auth/login`

请求：

```json
{
  "username": "admin",
  "password": "password"
}
```

响应：

```json
{
  "token": "admin-jwt-token",
  "admin": {
    "id": 1,
    "username": "admin",
    "role": "super_admin"
  }
}
```

---

## 八、后台用户与风控

### 8.1 用户列表

`GET /api/admin/users`

查询参数：

```text
keyword: 用户名/手机号/实名
role: volunteer/participant
status: active/frozen/invalid
risk_level: normal/suspected/confirmed
page, page_size
```

响应：

```json
{
  "items": [
    {
      "id": 1,
      "username": "user001",
      "phone": "13800000000",
      "role": "participant",
      "level": 2,
      "balance": "300.00",
      "status": "active",
      "risk_level": "normal"
    }
  ],
  "total": 1
}
```

### 8.2 用户详情

`GET /api/admin/users/{id}`

响应：

```json
{
  "id": 1,
  "username": "user001",
  "profile": {},
  "current_position": {},
  "balances": {},
  "risk_records": []
}
```

### 8.3 风控审核

`POST /api/admin/risk/review`

请求：

```json
{
  "risk_record_id": 10,
  "action": "freeze",
  "remark": "同设备多账号，人工确认冻结"
}
```

响应：

```json
{
  "reviewed": true,
  "user_status": "frozen"
}
```

---

## 九、后台充值、提现与资金

### 9.1 充值订单列表

`GET /api/admin/recharge/orders`

查询参数：

```text
order_no, user_id, status, pay_method, page, page_size
```

### 9.2 手动补单

`POST /api/admin/recharge/manual-confirm`

请求：

```json
{
  "order_no": "RC202604300001",
  "remark": "支付回调失败，人工确认到账"
}
```

响应：

```json
{
  "confirmed": true,
  "order_status": "success"
}
```

### 9.3 提现申请列表

`GET /api/admin/withdraw/requests`

查询参数：

```text
request_no, user_id, status, page, page_size
```

### 9.4 提现审核

`POST /api/admin/withdraw/review`

请求：

```json
{
  "request_no": "WD202604300001",
  "action": "approved",
  "remark": "审核通过"
}
```

可选 `action`：

- `approved`
- `rejected`
- `paid`

响应：

```json
{
  "request_no": "WD202604300001",
  "status": "approved"
}
```

### 9.5 资金流水

`GET /api/admin/transactions`

查询参数：

```text
user_id, type, related_order_no, page, page_size
```

### 9.6 待提现收益管理

`GET /api/admin/pending-benefits`

查询参数：

```text
user_id, status, benefit_no, page, page_size
```

---

## 十、后台佣金资金池

### 10.1 资金池总览

`GET /api/admin/commission-pool`

响应：

```json
{
  "pool_id": 1,
  "pool_name": "default",
  "balance": "12000.00",
  "total_in": "50000.00",
  "total_out": "38000.00",
  "allow_overdraft": false,
  "pending_commission_amount": "900.00"
}
```

### 10.2 资金池流水

`GET /api/admin/commission-pool/flows`

查询参数：

```text
source_type: manual_recharge/failed_principal/deposit_deduct/commission_payout
direction: in/out
page, page_size
```

### 10.3 手动充值资金池

`POST /api/admin/commission-pool/recharge`

请求：

```json
{
  "amount": "10000.00",
  "reason": "初始佣金池充值",
  "voucher_no": "VOUCHER001",
  "voucher_url": "",
  "remark": "后台手动充值"
}
```

响应：

```json
{
  "flow_no": "CPF202604300001",
  "balance_before": "0.00",
  "balance_after": "10000.00"
}
```

### 10.4 志愿者佣金记录

`GET /api/admin/commissions`

查询参数：

```text
volunteer_user_id, invited_user_id, status, page, page_size
```

### 10.5 重试待发放佣金

`POST /api/admin/commissions/retry`

请求：

```json
{
  "commission_no": "CM202604300001"
}
```

响应：

```json
{
  "commission_no": "CM202604300001",
  "status": "paid"
}
```

---

## 十一、后台位置与继承队列

### 11.1 继承队列

`GET /api/admin/inheritance-queue`

查询参数：

```text
status, level, page, page_size
```

### 11.2 手动分配队列位置

`POST /api/admin/inheritance-queue/assign`

请求：

```json
{
  "queue_id": 1,
  "user_id": 100,
  "remark": "人工分配"
}
```

响应：

```json
{
  "assigned": true,
  "position_id": 3001
}
```

---

## 十二、后台配置

### 12.1 配置列表

`GET /api/admin/configs`

响应：

```json
{
  "items": [
    {
      "config_key": "entry_fee",
      "config_value": "300",
      "value_type": "number",
      "description": "众筹者入场金额"
    }
  ]
}
```

### 12.2 修改配置

`PUT /api/admin/configs/{config_key}`

请求：

```json
{
  "config_value": "300",
  "change_reason": "调整入场金额"
}
```

响应：

```json
{
  "config_key": "entry_fee",
  "old_value": "300",
  "new_value": "300"
}
```

重要校验：

- 入场金额 = 上级本金返还 + 向上 4 级分账总额。
- 向上 4 级分账总额 = 1-4 级分账金额之和。
- 押金返还人数 * 每人返还金额不能超过押金金额，除非后台另有超额奖励配置。
- 支付/提现方式必须在系统支持枚举内。

---

## 十三、内部任务接口

内部接口只允许服务端或定时任务调用，不对前端开放。

### 13.1 晋级检查

`POST /api/internal/position/check-upgrades`

请求：

```json
{
  "position_id": 1001
}
```

### 13.2 触发位置继承

`POST /api/internal/position/inherit`

请求：

```json
{
  "position_id": 1001,
  "reason": "timeout"
}
```

响应：

```json
{
  "handled": true,
  "result": "inherited",
  "new_position_id": 1002
}
```

### 13.3 系统分配位置

`POST /api/internal/position/assign`

请求：

```json
{
  "user_id": 100,
  "source": "volunteer_invite"
}
```

响应：

```json
{
  "assigned": true,
  "position_id": 3001,
  "queue_id": 1
}
```

### 13.4 押金阶段检查

`POST /api/internal/deposit-task/check-stages`

请求：

```json
{
  "task_id": 1
}
```

响应：

```json
{
  "checked": true,
  "deducted_amount": "300.00"
}
```

### 13.5 重试待发放佣金

`POST /api/internal/commissions/retry-pending`

请求：

```json
{
  "limit": 100
}
```

响应：

```json
{
  "processed": 80,
  "paid": 60,
  "still_pending": 20
}
```

---

## 十四、事务要求

以下接口必须使用数据库事务：

- 支付回调成功处理。
- 手动补单。
- 升级为众筹者。
- 志愿者佣金发放。
- 资金池手动充值。
- L5 待提现收益生成。
- 提现审核。
- 押金阶段扣款。
- 位置失效与继承。
- 系统分配位置。
- 后台配置修改。

