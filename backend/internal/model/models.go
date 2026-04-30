package model

import (
	"database/sql"
	"time"
)

type User struct {
	ID                uint64         `json:"id"`
	Username          string         `json:"username"`
	PasswordHash      string         `json:"-"`
	Phone             string         `json:"phone"`
	PhoneVerified     bool           `json:"phone_verified"`
	RealName          sql.NullString `json:"real_name"`
	IDCard            sql.NullString `json:"id_card"`
	Role              string         `json:"role"`
	Level             int            `json:"level"`
	InviterUserID     sql.NullInt64  `json:"inviter_user_id"`
	ParentUserID      sql.NullInt64  `json:"parent_user_id"`
	TeamPath          sql.NullString `json:"team_path"`
	Balance           float64        `json:"balance"`
	FrozenBalance     float64        `json:"frozen_balance"`
	DepositTotal      float64        `json:"deposit_total"`
	DepositAvailable  float64        `json:"deposit_available"`
	PendingBenefitTotal float64      `json:"pending_benefit_total"`
	WithdrawAccountName sql.NullString `json:"withdraw_account_name"`
	WithdrawMethod    sql.NullString `json:"withdraw_method"`
	WithdrawAccount   sql.NullString `json:"withdraw_account"`
	DeviceFingerprint sql.NullString `json:"device_fingerprint"`
	RegisterIP        sql.NullString `json:"register_ip"`
	LastLoginIP       sql.NullString `json:"last_login_ip"`
	Status            string         `json:"status"`
	RiskLevel         string         `json:"risk_level"`
	RegisteredAt      time.Time      `json:"registered_at"`
	RealNameVerifiedAt sql.NullTime  `json:"real_name_verified_at"`
	ActivatedAt       sql.NullTime   `json:"activated_at"`
	InvalidAt         sql.NullTime   `json:"invalid_at"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type AdminUser struct {
	ID           uint64     `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	RealName     sql.NullString `json:"real_name"`
	Role         string     `json:"role"`
	Status       string     `json:"status"`
	LastLoginIP  sql.NullString `json:"last_login_ip"`
	LastLoginAt  sql.NullTime `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type Position struct {
	ID                   uint64         `json:"position_id"`
	UserID               uint64         `json:"user_id"`
	ParentPositionID     sql.NullInt64  `json:"parent_position_id"`
	InviterUserID        sql.NullInt64  `json:"inviter_user_id"`
	CycleNo              int            `json:"cycle_no"`
	Level                int            `json:"level"`
	Status               string         `json:"status"`
	JoinTime             time.Time      `json:"join_time"`
	RechargeTime         sql.NullTime   `json:"recharge_time"`
	ExpectedTeamSize     int            `json:"expected_team_size"`
	CurrentTeamSize      int            `json:"current_team_size"`
	DirectCompletedCount int            `json:"direct_completed_count"`
	WaitUntil            sql.NullTime   `json:"wait_until"`
	CompletedAt          sql.NullTime   `json:"completed_at"`
	InvalidAt            sql.NullTime   `json:"invalid_at"`
	InvalidReason        string         `json:"invalid_reason"`
	InheritedFromPosID   sql.NullInt64  `json:"inherited_from_position_id"`
	ConfigSnapshot       sql.NullString `json:"config_snapshot"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

type RechargeOrder struct {
	ID             uint64         `json:"id"`
	OrderNo        string         `json:"order_no"`
	UserID         uint64         `json:"user_id"`
	Amount         float64        `json:"amount"`
	PayMethod      string         `json:"pay_method"`
	Status         string         `json:"status"`
	CallbackData   sql.NullString `json:"callback_data"`
	ConfigSnapshot sql.NullString `json:"config_snapshot"`
	ReviewedBy     sql.NullInt64  `json:"reviewed_by"`
	ReviewedAt     sql.NullTime   `json:"reviewed_at"`
	PaidAt         sql.NullTime   `json:"paid_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type WithdrawRequest struct {
	ID              uint64         `json:"id"`
	RequestNo       string         `json:"request_no"`
	UserID          uint64         `json:"user_id"`
	PendingBenefitID sql.NullInt64 `json:"pending_benefit_id"`
	WithdrawMethod  string         `json:"withdraw_method"`
	AccountName     string         `json:"account_name"`
	AccountNo       string         `json:"account_no"`
	Amount          float64        `json:"amount"`
	FeeType         string         `json:"fee_type"`
	FeeValue        float64        `json:"fee_value"`
	FeeAmount       float64        `json:"fee_amount"`
	DepositAmount   float64        `json:"deposit_amount"`
	ActualAmount    float64        `json:"actual_amount"`
	Status          string         `json:"status"`
	ReviewRemark    sql.NullString `json:"review_remark"`
	ReviewedBy      sql.NullInt64  `json:"reviewed_by"`
	ReviewedAt      sql.NullTime   `json:"reviewed_at"`
	PaidAt          sql.NullTime   `json:"paid_at"`
	ConfigSnapshot  sql.NullString `json:"config_snapshot"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type TransactionFlow struct {
	ID               uint64         `json:"id"`
	FlowNo           string         `json:"flow_no"`
	UserID           uint64         `json:"user_id"`
	Type             string         `json:"type"`
	Amount           float64        `json:"amount"`
	BalanceBefore    float64        `json:"balance_before"`
	BalanceAfter     float64        `json:"balance_after"`
	DepositBefore    sql.NullFloat64 `json:"deposit_before"`
	DepositAfter     sql.NullFloat64 `json:"deposit_after"`
	RelatedOrderType sql.NullString `json:"related_order_type"`
	RelatedOrderID   sql.NullInt64  `json:"related_order_id"`
	RelatedOrderNo   sql.NullString `json:"related_order_no"`
	RelatedUserID    sql.NullInt64  `json:"related_user_id"`
	RelatedPositionID sql.NullInt64 `json:"related_position_id"`
	ConfigSnapshot   sql.NullString `json:"config_snapshot"`
	Remark           sql.NullString `json:"remark"`
	Status           string         `json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
}

type CommissionPoolAccount struct {
	ID             uint64    `json:"pool_id"`
	PoolName       string    `json:"pool_name"`
	Balance        float64   `json:"balance"`
	TotalIn        float64   `json:"total_in"`
	TotalOut       float64   `json:"total_out"`
	AllowOverdraft bool      `json:"allow_overdraft"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CommissionPoolFlow struct {
	ID              uint64         `json:"id"`
	FlowNo          string         `json:"flow_no"`
	PoolID          uint64         `json:"pool_id"`
	Direction       string         `json:"direction"`
	SourceType      string         `json:"source_type"`
	Amount          float64        `json:"amount"`
	BalanceBefore   float64        `json:"balance_before"`
	BalanceAfter    float64        `json:"balance_after"`
	RelatedUserID   sql.NullInt64  `json:"related_user_id"`
	RelatedPositionID sql.NullInt64 `json:"related_position_id"`
	RelatedOrderType sql.NullString `json:"related_order_type"`
	RelatedOrderID  sql.NullInt64  `json:"related_order_id"`
	OperatorAdminID sql.NullInt64  `json:"operator_admin_id"`
	VoucherNo       sql.NullString `json:"voucher_no"`
	VoucherURL      sql.NullString `json:"voucher_url"`
	Remark          sql.NullString `json:"remark"`
	CreatedAt       time.Time      `json:"created_at"`
}

type CommissionRecord struct {
	ID                uint64         `json:"id"`
	CommissionNo      string         `json:"commission_no"`
	VolunteerUserID   uint64         `json:"volunteer_user_id"`
	InvitedUserID     uint64         `json:"invited_user_id"`
	TriggerType       string         `json:"trigger_type"`
	Amount            float64        `json:"amount"`
	Status            string         `json:"status"`
	PoolID            sql.NullInt64  `json:"pool_id"`
	PoolFlowID        sql.NullInt64  `json:"pool_flow_id"`
	TransactionFlowID sql.NullInt64  `json:"transaction_flow_id"`
	PoolAllowOverdraft bool          `json:"pool_allow_overdraft"`
	PoolBalanceSnapshot float64      `json:"pool_balance_snapshot"`
	ReviewedBy        sql.NullInt64  `json:"reviewed_by"`
	ReviewedAt        sql.NullTime   `json:"reviewed_at"`
	Remark            sql.NullString `json:"remark"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type PendingBenefit struct {
	ID              uint64         `json:"id"`
	BenefitNo       string         `json:"benefit_no"`
	UserID          uint64         `json:"user_id"`
	PositionID      uint64         `json:"position_id"`
	Amount          float64        `json:"amount"`
	Status          string         `json:"status"`
	TargetBonus     float64        `json:"target_bonus"`
	PlatformFeeType string         `json:"platform_fee_type"`
	PlatformFeeValue float64       `json:"platform_fee_value"`
	PlatformFeeAmount float64      `json:"platform_fee_amount"`
	DepositAmount   float64        `json:"deposit_amount"`
	ActualAmount    float64        `json:"actual_amount"`
	ConfigSnapshot  sql.NullString `json:"config_snapshot"`
	GeneratedAt     time.Time      `json:"generated_at"`
	ReviewedBy      sql.NullInt64  `json:"reviewed_by"`
	ReviewedAt      sql.NullTime   `json:"reviewed_at"`
	PaidAt          sql.NullTime   `json:"paid_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type DepositTask struct {
	ID                    uint64         `json:"id"`
	TaskNo                string         `json:"task_no"`
	UserID                uint64         `json:"user_id"`
	PositionID            uint64         `json:"position_id"`
	TotalDeposit          float64        `json:"total_deposit"`
	RemainingDeposit      float64        `json:"remaining_deposit"`
	RequiredInvites       int            `json:"required_invites"`
	CompletedInvites      int            `json:"completed_invites"`
	RefundRequiredInvites int            `json:"refund_required_invites"`
	RefundedInvites       int            `json:"refunded_invites"`
	RefundAmountPerInvite float64        `json:"refund_amount_per_invite"`
	NextCheckDate         sql.NullTime   `json:"next_check_date"`
	Deadline              sql.NullTime   `json:"deadline"`
	Status                string         `json:"status"`
	ConfigSnapshot        sql.NullString `json:"config_snapshot"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
}

type DepositTaskStage struct {
	ID               uint64    `json:"id"`
	StageNo          int       `json:"stage_no"`
	TaskID           uint64    `json:"task_id"`
	PeriodStart      time.Time `json:"period_start"`
	PeriodEnd        time.Time `json:"period_end"`
	RequiredInvites  int       `json:"required_invites"`
	CompletedInvites int       `json:"completed_invites"`
	DeductedAmount   float64   `json:"deducted_amount"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type InheritanceQueue struct {
	ID               uint64         `json:"id"`
	OriginalPositionID uint64       `json:"original_position_id"`
	OriginalUserID   uint64         `json:"original_user_id"`
	ParentPositionID sql.NullInt64  `json:"parent_position_id"`
	Level            int            `json:"level"`
	InvalidTime      time.Time      `json:"invalid_time"`
	QueueTime        time.Time      `json:"queue_time"`
	AvailableAfter   time.Time      `json:"available_after"`
	Status           string         `json:"status"`
	AssignedUserID   sql.NullInt64  `json:"assigned_user_id"`
	AssignedPositionID sql.NullInt64 `json:"assigned_position_id"`
	AssignedAt       sql.NullTime   `json:"assigned_at"`
	Remark           sql.NullString `json:"remark"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type SystemConfig struct {
	ID          uint64     `json:"id"`
	ConfigKey   string     `json:"config_key"`
	ConfigValue string     `json:"config_value"`
	ValueType   string     `json:"value_type"`
	Description sql.NullString `json:"description"`
	IsPublic    bool       `json:"is_public"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type UserRiskRecord struct {
	ID          uint64         `json:"id"`
	UserID      uint64         `json:"user_id"`
	RiskType    string         `json:"risk_type"`
	Evidence    sql.NullString `json:"evidence"`
	Status      string         `json:"status"`
	ReviewAction string        `json:"review_action"`
	ReviewedBy  sql.NullInt64  `json:"reviewed_by"`
	ReviewedAt  sql.NullTime   `json:"reviewed_at"`
	Remark      sql.NullString `json:"remark"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type PositionClosure struct {
	AncestorPositionID   uint64    `json:"ancestor_position_id"`
	DescendantPositionID uint64    `json:"descendant_position_id"`
	Depth                int       `json:"depth"`
	CreatedAt            time.Time `json:"created_at"`
}

type ConfigChangeLog struct {
	ID         uint64         `json:"id"`
	ConfigKey  string         `json:"config_key"`
	OldValue   sql.NullString `json:"old_value"`
	NewValue   string         `json:"new_value"`
	ChangedBy  sql.NullInt64  `json:"changed_by"`
	ChangeReason sql.NullString `json:"change_reason"`
	CreatedAt  time.Time      `json:"created_at"`
}

type AdminAuditLog struct {
	ID         uint64         `json:"id"`
	AdminID    uint64         `json:"admin_id"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   sql.NullInt64  `json:"target_id"`
	Detail     sql.NullString `json:"detail"`
	IP         sql.NullString `json:"ip"`
	CreatedAt  time.Time      `json:"created_at"`
}
