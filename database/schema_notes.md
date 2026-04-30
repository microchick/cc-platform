# 数据库结构备注说明（v1.1）

> 对应文件：`database/schema.sql`  
> 用途：解释核心表、关键字段、状态枚举和资金流含义，方便后端、前端、运营后台和后续 AI 协作开发理解数据库结构。

---

## 一、设计原则

- 所有资金变化必须写入 `transaction_flows` 或 `commission_pool_flows`。
- 普通用户余额、押金、待提现收益、佣金资金池必须分开记录。
- L5 达标收益不直接进入用户余额，先进入 `pending_benefits`。
- 志愿者佣金不直接来自下级充值，统一从 `commission_pool_accounts` 佣金资金池扣除。
- 业务金额、人数、天数、费率、开关和提示文案统一从 `system_configs` 读取。
- 涉及历史订单的表使用 `config_snapshot` 保存当时配置快照，避免后续配置变化影响历史记录。

---

## 二、后台与配置

### `admin_users` 后台管理员表

记录运营后台账号。

关键字段：

- `username`：管理员登录名。
- `password_hash`：管理员密码哈希。
- `role`：管理员角色，区分超级管理员、财务、风控、运营等权限。
- `status`：账号是否启用。
- `last_login_ip` / `last_login_at`：最近登录信息。

### `system_configs` 系统配置表

保存所有可后台自定义的业务参数，禁止在代码中硬编码金额、人数、天数和开关。

关键字段：

- `config_key`：配置键，例如 `entry_fee`、`deposit_amount`。
- `config_value`：配置值，统一以文本保存，由代码按 `value_type` 解析。
- `value_type`：值类型，支持字符串、数字、布尔、JSON、CSV。
- `is_public`：是否允许前端读取。涉及支付展示、语言、提示文案的配置可以公开；涉及资金规则的配置默认不公开。
- `updated_by`：最后修改的管理员。

### `config_change_logs` 配置变更日志

每次后台修改配置时写入，方便追踪是谁在什么时候改了什么规则。

关键字段：

- `config_key`：被修改的配置键。
- `old_value` / `new_value`：修改前后值。
- `changed_by`：操作管理员。
- `change_reason`：修改原因。

### `admin_audit_logs` 后台操作日志

记录后台所有关键操作，例如手动补单、提现审核、资金池充值、风控处理。

关键字段：

- `action`：操作名称。
- `target_type` / `target_id`：被操作对象。
- `before_data` / `after_data`：操作前后数据快照。
- `ip`：操作来源 IP。

---

## 三、用户与风控

### `users` 用户表

记录平台注册用户的基础资料、角色、余额、押金、实名信息和风控信息。

关键字段：

- `role`：用户角色。`volunteer` 表示志愿者，`participant` 表示众筹者。
- `level`：当前众筹等级，`0` 表示未激活，`1-5` 表示 L1-L5。
- `inviter_user_id`：邀请该用户注册的人。
- `parent_user_id`：当前业务上级，可能因继承或系统分配发生变化。
- `team_path`：用户关系路径，用于快速查询上下级。
- `balance`：普通可用余额。
- `frozen_balance`：冻结余额，例如提现申请中冻结的部分。
- `deposit_total`：押金总额。
- `deposit_available`：当前可用或未扣除押金。
- `pending_benefit_total`：待提现收益总额。
- `withdraw_account_name`：提现账户姓名，必须与实名一致且不可改。
- `device_fingerprint` / `register_ip`：风控识别字段。
- `status`：账号状态。`active` 正常，`frozen` 冻结，`invalid` 失效，`deleted` 删除。
- `risk_level`：风控等级。`normal` 正常，`suspected` 疑似，`confirmed` 已确认风险。

### `user_risk_records` 用户风控记录表

记录一人多号、同设备、同 IP、同实名等风险识别和人工审核结果。

关键字段：

- `risk_type`：风险类型，例如同设备、同 IP、同实名。
- `evidence`：证据 JSON，例如关联账号、IP、设备指纹。
- `status`：审核状态。
- `review_action`：审核后处理动作，例如冻结、失效、释放。
- `reviewed_by` / `reviewed_at`：审核人和审核时间。

---

## 四、众筹位置与关系

### `positions` 众筹位置表

记录用户每一次参与众筹的“位置”。一个用户可以因为重新参与而拥有多条历史位置。

关键字段：

- `user_id`：占据该位置的用户。
- `parent_position_id`：上级位置。
- `cycle_no`：该用户第几轮参与。
- `level`：位置当前等级 L1-L5。
- `status`：位置状态。`active` 进行中，`waiting` 等待，`invalid` 失效，`completed` 完成，`replaced` 被继承替换。
- `join_time`：加入当前位置的时间。
- `recharge_time`：充值激活时间，用于继承排序兜底。
- `expected_team_size`：当前等级预期团队人数。
- `current_team_size`：当前有效团队人数。
- `direct_completed_count`：已完成的有效直接下级数，用于 L5 发放判断。
- `wait_until`：失效后进入系统分配队列前的等待截止时间。
- `invalid_reason`：失效原因。
- `inherited_from_position_id`：如果该位置由继承产生，记录来源位置。
- `config_snapshot`：创建位置时的晋级规则快照。

### `position_closure` 位置闭包表

用于高效查询任意位置的所有上级和所有下级。

关键字段：

- `ancestor_position_id`：祖先位置。
- `descendant_position_id`：后代位置。
- `depth`：层级距离，`0` 表示自己，`1` 表示直接下级。

### `inheritance_queue` 继承/系统分配队列表

记录失效后等待系统分配的新位置。

关键字段：

- `original_position_id`：原始失效位置。
- `original_user_id`：原始失效用户。
- `available_after`：等待期结束时间，默认由 `invalid_wait_days` 配置计算。
- `status`：队列状态。`waiting` 等待分配，`assigned` 已分配，`expired` 过期，`cancelled` 取消。
- `assigned_user_id` / `assigned_position_id`：被分配的新用户和新位置。

---

## 五、充值、提现与待提现收益

### `recharge_orders` 充值订单表

记录 USDT、支付宝、微信等充值订单，以及后台手动补单。

关键字段：

- `order_no`：订单号。
- `amount`：充值金额。
- `pay_method`：充值方式。
- `status`：订单状态。
- `callback_data`：支付渠道回调原始数据。
- `config_snapshot`：充值拆分配置快照，例如入场费、上级返还金额、向上 4 级分账金额。

### `pending_benefits` 待提现收益表

记录众筹者达到 L5 并满足发放条件后生成的收益。该收益不直接进入普通余额。

关键字段：

- `benefit_no`：收益单号。
- `amount` / `target_bonus`：达标收益金额，默认 16200。
- `platform_fee_type` / `platform_fee_value` / `platform_fee_amount`：平台费配置和计算结果。
- `deposit_amount`：本次提现需扣押金金额，默认 1200。
- `actual_amount`：扣除平台费和押金后的实际金额，默认 14700。
- `status`：状态。`pending` 待申请，`withdraw_applied` 已申请提现，`approved` 审核通过，`rejected` 拒绝，`paid` 已打款。

### `withdraw_requests` 提现申请表

记录用户提现申请，所有提现必须人工审核。

关键字段：

- `pending_benefit_id`：如果是 L5 收益提现，关联待提现收益。
- `withdraw_method`：提现方式。
- `account_name` / `account_no`：收款账户信息。
- `fee_type` / `fee_value` / `fee_amount`：平台费配置和计算结果。
- `deposit_amount`：本次扣除押金。
- `actual_amount`：实际打款金额。
- `status`：提现状态。
- `reviewed_by` / `reviewed_at`：审核人和审核时间。

---

## 六、资金流水与佣金资金池

### `transaction_flows` 用户资金流水表

记录用户维度的所有资金变化。该表应尽量只追加，不做物理删除。

关键字段：

- `flow_no`：流水号。
- `user_id`：流水所属用户。
- `type`：流水类型，例如充值、佣金、分红、提现、押金扣除、押金返还。
- `amount`：金额，正数表示入账，负数表示出账。
- `balance_before` / `balance_after`：变动前后余额。
- `deposit_before` / `deposit_after`：变动前后押金。
- `related_order_type` / `related_order_id` / `related_order_no`：关联业务单据。
- `config_snapshot`：资金计算时的配置快照。

### `commission_pool_accounts` 佣金资金池账户表

记录志愿者佣金资金池总金额。默认只有一个 `default` 资金池。

关键字段：

- `balance`：当前资金池余额，可根据配置允许为负数。
- `total_in`：累计入池金额。
- `total_out`：累计出池金额。
- `allow_overdraft`：是否允许透支。

### `commission_pool_flows` 佣金资金池流水表

记录资金池所有入账和出账。

关键字段：

- `direction`：`in` 入池，`out` 出池。
- `source_type`：来源或用途。包括手动充值、失效本金入池、扣押金入池、佣金出池、人工调整。
- `amount`：流水金额。
- `balance_before` / `balance_after`：资金池变动前后余额。
- `operator_admin_id`：如果是后台手动操作，记录管理员。
- `voucher_no` / `voucher_url`：手动充值凭证。

### `commission_records` 志愿者佣金记录表

记录志愿者推荐佣金的触发、待发放和已发放状态。

关键字段：

- `volunteer_user_id`：获得佣金的志愿者。
- `invited_user_id`：被邀请的新用户。
- `trigger_type`：佣金触发条件，支持注册、实名、激活。
- `amount`：佣金金额，默认 300。
- `status`：`pending` 待发放，`paid` 已发放，`failed` 发放失败。
- `pool_flow_id`：关联资金池出账流水。
- `transaction_flow_id`：关联用户入账流水。
- `pool_allow_overdraft`：发放时是否允许资金池透支。

---

## 七、押金任务

### `deposit_tasks` 押金任务表

记录用户 L5 提现扣押金后生成的后续推荐任务。

关键字段：

- `total_deposit`：押金总额，默认 1200。
- `remaining_deposit`：剩余押金。
- `required_invites`：任务总推荐人数，默认可配置为 6。
- `completed_invites`：已完成推荐人数。
- `refund_required_invites`：押金返还所需推荐人数，默认 4。
- `refunded_invites`：已返还押金对应的人数。
- `refund_amount_per_invite`：每完成 1 人返还押金金额，默认 300。
- `stage_days`：阶段周期，默认 30 天。
- `stage_required_invites`：每阶段需推荐人数，默认 2。
- `stage_deduct_amount`：每阶段未达标扣除押金金额，默认 300。
- `next_check_date`：下次阶段检查日。
- `deadline`：任务截止日。

### `deposit_task_stages` 押金任务阶段表

记录押金任务每个阶段的检查和扣款结果。

关键字段：

- `stage_no`：阶段序号。
- `period_start` / `period_end`：阶段时间范围。
- `required_invites` / `completed_invites`：阶段目标和完成数。
- `deduct_amount` / `deducted_amount`：应扣和已扣金额。
- `pool_flow_id`：如果扣押金进入佣金资金池，关联资金池入账流水。
- `status`：阶段状态。`passed` 达标，`deducted` 已扣款，`pending` 待检查。

---

## 八、核心状态流

### 志愿者佣金

1. 新用户通过志愿者邀请。
2. 达到后台配置的触发条件：注册、实名或激活。
3. 创建 `commission_records`。
4. 检查 `commission_pool_accounts.balance`。
5. 资金池足够或允许透支时，写 `commission_pool_flows` 出账。
6. 写 `transaction_flows` 给志愿者入账。

### 众筹者 L5 收益

1. 用户达到 L5。
2. 满足有效直接下级数量和团队满员条件。
3. 创建 `pending_benefits`。
4. 用户提交提现申请，创建 `withdraw_requests`。
5. 后台审核通过并打款。
6. 生成资金流水和押金任务。

### 失效继承

1. `positions.status` 改为 `invalid`。
2. 失效本金或扣押金进入佣金资金池。
3. 优先寻找发展人数最多的有效下级继承。
4. 人数相同按充值时间最早排序。
5. 没有继承人则写入 `inheritance_queue`。
6. 等待期结束后，系统分配新用户占据该失效位置。

