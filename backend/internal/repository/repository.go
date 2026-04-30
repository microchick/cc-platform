package repository

import (
	"cc-platform/internal/database"
	"cc-platform/internal/model"
	"context"
	"database/sql"
	"fmt"
	"time"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (username, password_hash, phone, phone_verified, real_name, id_card, 
		role, level, inviter_user_id, parent_user_id, team_path, balance, frozen_balance, 
		deposit_total, deposit_available, pending_benefit_total, withdraw_account_name, 
		withdraw_method, withdraw_account, device_fingerprint, register_ip, last_login_ip, 
		status, risk_level, registered_at, real_name_verified_at, activated_at, invalid_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := database.DB.ExecContext(ctx, query,
		user.Username, user.PasswordHash, user.Phone, user.PhoneVerified,
		user.RealName, user.IDCard, user.Role, user.Level,
		user.InviterUserID, user.ParentUserID, user.TeamPath,
		user.Balance, user.FrozenBalance, user.DepositTotal, user.DepositAvailable,
		user.PendingBenefitTotal, user.WithdrawAccountName, user.WithdrawMethod,
		user.WithdrawAccount, user.DeviceFingerprint, user.RegisterIP, user.LastLoginIP,
		user.Status, user.RiskLevel, user.RegisteredAt, user.RealNameVerifiedAt,
		user.ActivatedAt, user.InvalidAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint64(id)
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	query := `SELECT id, username, password_hash, phone, phone_verified, real_name, id_card, 
		role, level, inviter_user_id, parent_user_id, team_path, balance, frozen_balance, 
		deposit_total, deposit_available, pending_benefit_total, withdraw_account_name, 
		withdraw_method, withdraw_account, device_fingerprint, register_ip, last_login_ip, 
		status, risk_level, registered_at, real_name_verified_at, activated_at, invalid_at, 
		created_at, updated_at FROM users WHERE id = ?`

	user := &model.User{}
	err := database.DB.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Phone, &user.PhoneVerified,
		&user.RealName, &user.IDCard, &user.Role, &user.Level,
		&user.InviterUserID, &user.ParentUserID, &user.TeamPath,
		&user.Balance, &user.FrozenBalance, &user.DepositTotal, &user.DepositAvailable,
		&user.PendingBenefitTotal, &user.WithdrawAccountName, &user.WithdrawMethod,
		&user.WithdrawAccount, &user.DeviceFingerprint, &user.RegisterIP, &user.LastLoginIP,
		&user.Status, &user.RiskLevel, &user.RegisteredAt, &user.RealNameVerifiedAt,
		&user.ActivatedAt, &user.InvalidAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT id, username, password_hash, phone, phone_verified, real_name, id_card, 
		role, level, inviter_user_id, parent_user_id, team_path, balance, frozen_balance, 
		deposit_total, deposit_available, pending_benefit_total, withdraw_account_name, 
		withdraw_method, withdraw_account, device_fingerprint, register_ip, last_login_ip, 
		status, risk_level, registered_at, real_name_verified_at, activated_at, invalid_at, 
		created_at, updated_at FROM users WHERE username = ?`

	user := &model.User{}
	err := database.DB.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Phone, &user.PhoneVerified,
		&user.RealName, &user.IDCard, &user.Role, &user.Level,
		&user.InviterUserID, &user.ParentUserID, &user.TeamPath,
		&user.Balance, &user.FrozenBalance, &user.DepositTotal, &user.DepositAvailable,
		&user.PendingBenefitTotal, &user.WithdrawAccountName, &user.WithdrawMethod,
		&user.WithdrawAccount, &user.DeviceFingerprint, &user.RegisterIP, &user.LastLoginIP,
		&user.Status, &user.RiskLevel, &user.RegisteredAt, &user.RealNameVerifiedAt,
		&user.ActivatedAt, &user.InvalidAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	query := `SELECT id, username, password_hash, phone, phone_verified, real_name, id_card, 
		role, level, inviter_user_id, parent_user_id, team_path, balance, frozen_balance, 
		deposit_total, deposit_available, pending_benefit_total, withdraw_account_name, 
		withdraw_method, withdraw_account, device_fingerprint, register_ip, last_login_ip, 
		status, risk_level, registered_at, real_name_verified_at, activated_at, invalid_at, 
		created_at, updated_at FROM users WHERE phone = ?`

	user := &model.User{}
	err := database.DB.QueryRowContext(ctx, query, phone).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Phone, &user.PhoneVerified,
		&user.RealName, &user.IDCard, &user.Role, &user.Level,
		&user.InviterUserID, &user.ParentUserID, &user.TeamPath,
		&user.Balance, &user.FrozenBalance, &user.DepositTotal, &user.DepositAvailable,
		&user.PendingBenefitTotal, &user.WithdrawAccountName, &user.WithdrawMethod,
		&user.WithdrawAccount, &user.DeviceFingerprint, &user.RegisterIP, &user.LastLoginIP,
		&user.Status, &user.RiskLevel, &user.RegisteredAt, &user.RealNameVerifiedAt,
		&user.ActivatedAt, &user.InvalidAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	query := `UPDATE users SET username=?, phone=?, phone_verified=?, real_name=?, id_card=?, 
		role=?, level=?, inviter_user_id=?, parent_user_id=?, team_path=?, balance=?, 
		frozen_balance=?, deposit_total=?, deposit_available=?, pending_benefit_total=?, 
		withdraw_account_name=?, withdraw_method=?, withdraw_account=?, device_fingerprint=?, 
		register_ip=?, last_login_ip=?, status=?, risk_level=?, registered_at=?, 
		real_name_verified_at=?, activated_at=?, invalid_at=? WHERE id=?`

	_, err := database.DB.ExecContext(ctx, query,
		user.Username, user.Phone, user.PhoneVerified, user.RealName, user.IDCard,
		user.Role, user.Level, user.InviterUserID, user.ParentUserID, user.TeamPath,
		user.Balance, user.FrozenBalance, user.DepositTotal, user.DepositAvailable,
		user.PendingBenefitTotal, user.WithdrawAccountName, user.WithdrawMethod,
		user.WithdrawAccount, user.DeviceFingerprint, user.RegisterIP, user.LastLoginIP,
		user.Status, user.RiskLevel, user.RegisteredAt, user.RealNameVerifiedAt,
		user.ActivatedAt, user.InvalidAt, user.ID)
	return err
}

func (r *UserRepository) UpdateBalance(ctx context.Context, tx *sql.Tx, userID uint64, newBalance float64) error {
	query := `UPDATE users SET balance=? WHERE id=?`
	_, err := tx.ExecContext(ctx, query, newBalance, userID)
	return err
}

func (r *UserRepository) ListUsers(ctx context.Context, keyword, role, status, riskLevel string, page, pageSize int) ([]model.User, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if keyword != "" {
		where += " AND (username LIKE ? OR phone LIKE ? OR real_name LIKE ?)"
		args = append(args, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if role != "" {
		where += " AND role=?"
		args = append(args, role)
	}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	if riskLevel != "" {
		where += " AND risk_level=?"
		args = append(args, riskLevel)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, username, phone, phone_verified, real_name, id_card, 
		role, level, balance, frozen_balance, deposit_total, deposit_available, 
		pending_benefit_total, status, risk_level, registered_at, created_at, updated_at 
		FROM users %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.Username, &u.Phone, &u.PhoneVerified, &u.RealName, &u.IDCard,
			&u.Role, &u.Level, &u.Balance, &u.FrozenBalance, &u.DepositTotal, &u.DepositAvailable,
			&u.PendingBenefitTotal, &u.Status, &u.RiskLevel, &u.RegisteredAt, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}

	return users, total, nil
}

func (r *UserRepository) CheckDeviceExists(ctx context.Context, fingerprint string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE device_fingerprint = ? AND status != 'deleted'`
	var count int
	err := database.DB.QueryRowContext(ctx, query, fingerprint).Scan(&count)
	return count > 0, err
}

func (r *UserRepository) CheckPhoneExists(ctx context.Context, phone string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE phone = ? AND status != 'deleted'`
	var count int
	err := database.DB.QueryRowContext(ctx, query, phone).Scan(&count)
	return count > 0, err
}

func (r *UserRepository) CheckRealNameExists(ctx context.Context, realName string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE real_name = ? AND status != 'deleted'`
	var count int
	err := database.DB.QueryRowContext(ctx, query, realName).Scan(&count)
	return count > 0, err
}

type AdminUserRepository struct{}

func NewAdminUserRepository() *AdminUserRepository {
	return &AdminUserRepository{}
}

func (r *AdminUserRepository) GetByUsername(ctx context.Context, username string) (*model.AdminUser, error) {
	query := `SELECT id, username, password_hash, real_name, role, status, last_login_ip, 
		last_login_at, created_at, updated_at FROM admin_users WHERE username = ?`

	admin := &model.AdminUser{}
	err := database.DB.QueryRowContext(ctx, query, username).Scan(
		&admin.ID, &admin.Username, &admin.PasswordHash, &admin.RealName, &admin.Role,
		&admin.Status, &admin.LastLoginIP, &admin.LastLoginAt, &admin.CreatedAt, &admin.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return admin, nil
}

func (r *AdminUserRepository) UpdateLastLogin(ctx context.Context, adminID uint64, ip string) error {
	query := `UPDATE admin_users SET last_login_ip=?, last_login_at=? WHERE id=?`
	_, err := database.DB.ExecContext(ctx, query, ip, time.Now(), adminID)
	return err
}

type PositionRepository struct{}

func NewPositionRepository() *PositionRepository {
	return &PositionRepository{}
}

func (r *PositionRepository) Create(ctx context.Context, tx *sql.Tx, position *model.Position) error {
	query := `INSERT INTO positions (user_id, parent_position_id, inviter_user_id, cycle_no, level, 
		status, join_time, recharge_time, expected_team_size, current_team_size, 
		direct_completed_count, wait_until, completed_at, invalid_at, invalid_reason, 
		inherited_from_position_id, config_snapshot) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		position.UserID, position.ParentPositionID, position.InviterUserID, position.CycleNo,
		position.Level, position.Status, position.JoinTime, position.RechargeTime,
		position.ExpectedTeamSize, position.CurrentTeamSize, position.DirectCompletedCount,
		position.WaitUntil, position.CompletedAt, position.InvalidAt, position.InvalidReason,
		position.InheritedFromPosID, position.ConfigSnapshot)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	position.ID = uint64(id)
	return nil
}

func (r *PositionRepository) GetByID(ctx context.Context, id uint64) (*model.Position, error) {
	query := `SELECT id, user_id, parent_position_id, inviter_user_id, cycle_no, level, status, 
		join_time, recharge_time, expected_team_size, current_team_size, direct_completed_count, 
		wait_until, completed_at, invalid_at, invalid_reason, inherited_from_position_id, 
		config_snapshot, created_at, updated_at FROM positions WHERE id = ?`

	position := &model.Position{}
	err := database.DB.QueryRowContext(ctx, query, id).Scan(
		&position.ID, &position.UserID, &position.ParentPositionID, &position.InviterUserID,
		&position.CycleNo, &position.Level, &position.Status, &position.JoinTime,
		&position.RechargeTime, &position.ExpectedTeamSize, &position.CurrentTeamSize,
		&position.DirectCompletedCount, &position.WaitUntil, &position.CompletedAt,
		&position.InvalidAt, &position.InvalidReason, &position.InheritedFromPosID,
		&position.ConfigSnapshot, &position.CreatedAt, &position.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return position, nil
}

func (r *PositionRepository) GetByUserID(ctx context.Context, userID uint64, status string) (*model.Position, error) {
	query := `SELECT id, user_id, parent_position_id, inviter_user_id, cycle_no, level, status, 
		join_time, recharge_time, expected_team_size, current_team_size, direct_completed_count, 
		wait_until, completed_at, invalid_at, invalid_reason, inherited_from_position_id, 
		config_snapshot, created_at, updated_at FROM positions WHERE user_id = ?`
	
	args := []interface{}{userID}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	query += " ORDER BY id DESC LIMIT 1"

	position := &model.Position{}
	err := database.DB.QueryRowContext(ctx, query, args...).Scan(
		&position.ID, &position.UserID, &position.ParentPositionID, &position.InviterUserID,
		&position.CycleNo, &position.Level, &position.Status, &position.JoinTime,
		&position.RechargeTime, &position.ExpectedTeamSize, &position.CurrentTeamSize,
		&position.DirectCompletedCount, &position.WaitUntil, &position.CompletedAt,
		&position.InvalidAt, &position.InvalidReason, &position.InheritedFromPosID,
		&position.ConfigSnapshot, &position.CreatedAt, &position.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return position, nil
}

func (r *PositionRepository) Update(ctx context.Context, tx *sql.Tx, position *model.Position) error {
	query := `UPDATE positions SET user_id=?, parent_position_id=?, inviter_user_id=?, cycle_no=?, 
		level=?, status=?, join_time=?, recharge_time=?, expected_team_size=?, current_team_size=?, 
		direct_completed_count=?, wait_until=?, completed_at=?, invalid_at=?, invalid_reason=?, 
		inherited_from_position_id=?, config_snapshot=? WHERE id=?`

	_, err := tx.ExecContext(ctx, query,
		position.UserID, position.ParentPositionID, position.InviterUserID, position.CycleNo,
		position.Level, position.Status, position.JoinTime, position.RechargeTime,
		position.ExpectedTeamSize, position.CurrentTeamSize, position.DirectCompletedCount,
		position.WaitUntil, position.CompletedAt, position.InvalidAt, position.InvalidReason,
		position.InheritedFromPosID, position.ConfigSnapshot, position.ID)
	return err
}

func (r *PositionRepository) GetChildren(ctx context.Context, positionID uint64) ([]model.Position, error) {
	query := `SELECT id, user_id, parent_position_id, inviter_user_id, cycle_no, level, status, 
		join_time, recharge_time, expected_team_size, current_team_size, direct_completed_count, 
		wait_until, completed_at, invalid_at, invalid_reason, inherited_from_position_id, 
		config_snapshot, created_at, updated_at FROM positions WHERE parent_position_id = ? AND status = 'active'`

	rows, err := database.DB.QueryContext(ctx, query, positionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []model.Position
	for rows.Next() {
		var p model.Position
		err := rows.Scan(&p.ID, &p.UserID, &p.ParentPositionID, &p.InviterUserID, &p.CycleNo,
			&p.Level, &p.Status, &p.JoinTime, &p.RechargeTime, &p.ExpectedTeamSize,
			&p.CurrentTeamSize, &p.DirectCompletedCount, &p.WaitUntil, &p.CompletedAt,
			&p.InvalidAt, &p.InvalidReason, &p.InheritedFromPosID, &p.ConfigSnapshot,
			&p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		positions = append(positions, p)
	}

	return positions, nil
}

func (r *PositionRepository) GetDescendants(ctx context.Context, positionID uint64, depth int) ([]model.Position, error) {
	query := `SELECT p.id, p.user_id, p.parent_position_id, p.inviter_user_id, p.cycle_no, p.level, p.status, 
		p.join_time, p.recharge_time, p.expected_team_size, p.current_team_size, p.direct_completed_count, 
		p.wait_until, p.completed_at, p.invalid_at, p.invalid_reason, p.inherited_from_position_id, 
		p.config_snapshot, p.created_at, p.updated_at 
		FROM positions p
		INNER JOIN position_closure c ON p.id = c.descendant_position_id
		WHERE c.ancestor_position_id = ? AND c.depth <= ? AND p.status = 'active'`

	rows, err := database.DB.QueryContext(ctx, query, positionID, depth)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []model.Position
	for rows.Next() {
		var p model.Position
		err := rows.Scan(&p.ID, &p.UserID, &p.ParentPositionID, &p.InviterUserID, &p.CycleNo,
			&p.Level, &p.Status, &p.JoinTime, &p.RechargeTime, &p.ExpectedTeamSize,
			&p.CurrentTeamSize, &p.DirectCompletedCount, &p.WaitUntil, &p.CompletedAt,
			&p.InvalidAt, &p.InvalidReason, &p.InheritedFromPosID, &p.ConfigSnapshot,
			&p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		positions = append(positions, p)
	}

	return positions, nil
}

func (r *PositionRepository) AddClosure(ctx context.Context, tx *sql.Tx, ancestorID, descendantID uint64, depth int) error {
	query := `INSERT INTO position_closure (ancestor_position_id, descendant_position_id, depth) VALUES (?, ?, ?)`
	_, err := tx.ExecContext(ctx, query, ancestorID, descendantID, depth)
	return err
}

func (r *PositionRepository) RemoveClosures(ctx context.Context, tx *sql.Tx, positionID uint64) error {
	query := `DELETE FROM position_closure WHERE descendant_position_id = ?`
	_, err := tx.ExecContext(ctx, query, positionID)
	return err
}

type RechargeOrderRepository struct{}

func NewRechargeOrderRepository() *RechargeOrderRepository {
	return &RechargeOrderRepository{}
}

func (r *RechargeOrderRepository) Create(ctx context.Context, tx *sql.Tx, order *model.RechargeOrder) error {
	query := `INSERT INTO recharge_orders (order_no, user_id, amount, pay_method, status, 
		callback_data, config_snapshot, reviewed_by, reviewed_at, paid_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		order.OrderNo, order.UserID, order.Amount, order.PayMethod, order.Status,
		order.CallbackData, order.ConfigSnapshot, order.ReviewedBy, order.ReviewedAt, order.PaidAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	order.ID = uint64(id)
	return nil
}

func (r *RechargeOrderRepository) GetByOrderNo(ctx context.Context, orderNo string) (*model.RechargeOrder, error) {
	query := `SELECT id, order_no, user_id, amount, pay_method, status, callback_data, 
		config_snapshot, reviewed_by, reviewed_at, paid_at, created_at, updated_at 
		FROM recharge_orders WHERE order_no = ?`

	order := &model.RechargeOrder{}
	err := database.DB.QueryRowContext(ctx, query, orderNo).Scan(
		&order.ID, &order.OrderNo, &order.UserID, &order.Amount, &order.PayMethod, &order.Status,
		&order.CallbackData, &order.ConfigSnapshot, &order.ReviewedBy, &order.ReviewedAt,
		&order.PaidAt, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *RechargeOrderRepository) UpdateStatus(ctx context.Context, tx *sql.Tx, orderNo, status string, paidAt *time.Time) error {
	query := `UPDATE recharge_orders SET status=?, paid_at=? WHERE order_no=?`
	_, err := tx.ExecContext(ctx, query, status, paidAt, orderNo)
	return err
}

func (r *RechargeOrderRepository) ListOrders(ctx context.Context, orderNo string, userID uint64, status, payMethod string, page, pageSize int) ([]model.RechargeOrder, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if orderNo != "" {
		where += " AND order_no LIKE ?"
		args = append(args, "%"+orderNo+"%")
	}
	if userID > 0 {
		where += " AND user_id=?"
		args = append(args, userID)
	}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	if payMethod != "" {
		where += " AND pay_method=?"
		args = append(args, payMethod)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM recharge_orders %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, order_no, user_id, amount, pay_method, status, callback_data, 
		config_snapshot, reviewed_by, reviewed_at, paid_at, created_at, updated_at 
		FROM recharge_orders %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.RechargeOrder
	for rows.Next() {
		var o model.RechargeOrder
		err := rows.Scan(&o.ID, &o.OrderNo, &o.UserID, &o.Amount, &o.PayMethod, &o.Status,
			&o.CallbackData, &o.ConfigSnapshot, &o.ReviewedBy, &o.ReviewedAt, &o.PaidAt,
			&o.CreatedAt, &o.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, o)
	}

	return orders, total, nil
}

type WithdrawRequestRepository struct{}

func NewWithdrawRequestRepository() *WithdrawRequestRepository {
	return &WithdrawRequestRepository{}
}

func (r *WithdrawRequestRepository) Create(ctx context.Context, tx *sql.Tx, req *model.WithdrawRequest) error {
	query := `INSERT INTO withdraw_requests (request_no, user_id, pending_benefit_id, withdraw_method, 
		account_name, account_no, amount, fee_type, fee_value, fee_amount, deposit_amount, 
		actual_amount, status, review_remark, reviewed_by, reviewed_at, paid_at, config_snapshot) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		req.RequestNo, req.UserID, req.PendingBenefitID, req.WithdrawMethod,
		req.AccountName, req.AccountNo, req.Amount, req.FeeType, req.FeeValue, req.FeeAmount,
		req.DepositAmount, req.ActualAmount, req.Status, req.ReviewRemark, req.ReviewedBy,
		req.ReviewedAt, req.PaidAt, req.ConfigSnapshot)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	req.ID = uint64(id)
	return nil
}

func (r *WithdrawRequestRepository) GetByRequestNo(ctx context.Context, requestNo string) (*model.WithdrawRequest, error) {
	query := `SELECT id, request_no, user_id, pending_benefit_id, withdraw_method, account_name, 
		account_no, amount, fee_type, fee_value, fee_amount, deposit_amount, actual_amount, 
		status, review_remark, reviewed_by, reviewed_at, paid_at, config_snapshot, 
		created_at, updated_at FROM withdraw_requests WHERE request_no = ?`

	req := &model.WithdrawRequest{}
	err := database.DB.QueryRowContext(ctx, query, requestNo).Scan(
		&req.ID, &req.RequestNo, &req.UserID, &req.PendingBenefitID, &req.WithdrawMethod,
		&req.AccountName, &req.AccountNo, &req.Amount, &req.FeeType, &req.FeeValue,
		&req.FeeAmount, &req.DepositAmount, &req.ActualAmount, &req.Status, &req.ReviewRemark,
		&req.ReviewedBy, &req.ReviewedAt, &req.PaidAt, &req.ConfigSnapshot,
		&req.CreatedAt, &req.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return req, nil
}

func (r *WithdrawRequestRepository) UpdateStatus(ctx context.Context, tx *sql.Tx, requestNo, status string, adminID uint64, remark string) error {
	query := `UPDATE withdraw_requests SET status=?, reviewed_by=?, reviewed_at=?, review_remark=? WHERE request_no=?`
	_, err := tx.ExecContext(ctx, query, status, adminID, time.Now(), remark, requestNo)
	return err
}

func (r *WithdrawRequestRepository) ListRequests(ctx context.Context, requestNo string, userID uint64, status string, page, pageSize int) ([]model.WithdrawRequest, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if requestNo != "" {
		where += " AND request_no LIKE ?"
		args = append(args, "%"+requestNo+"%")
	}
	if userID > 0 {
		where += " AND user_id=?"
		args = append(args, userID)
	}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM withdraw_requests %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, request_no, user_id, pending_benefit_id, withdraw_method, 
		account_name, account_no, amount, fee_type, fee_value, fee_amount, deposit_amount, 
		actual_amount, status, review_remark, reviewed_by, reviewed_at, paid_at, config_snapshot, 
		created_at, updated_at FROM withdraw_requests %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var requests []model.WithdrawRequest
	for rows.Next() {
		var r model.WithdrawRequest
		err := rows.Scan(&r.ID, &r.RequestNo, &r.UserID, &r.PendingBenefitID, &r.WithdrawMethod,
			&r.AccountName, &r.AccountNo, &r.Amount, &r.FeeType, &r.FeeValue, &r.FeeAmount,
			&r.DepositAmount, &r.ActualAmount, &r.Status, &r.ReviewRemark, &r.ReviewedBy,
			&r.ReviewedAt, &r.PaidAt, &r.ConfigSnapshot, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		requests = append(requests, r)
	}

	return requests, total, nil
}

type TransactionFlowRepository struct{}

func NewTransactionFlowRepository() *TransactionFlowRepository {
	return &TransactionFlowRepository{}
}

func (r *TransactionFlowRepository) Create(ctx context.Context, tx *sql.Tx, flow *model.TransactionFlow) error {
	query := `INSERT INTO transaction_flows (flow_no, user_id, type, amount, balance_before, 
		balance_after, deposit_before, deposit_after, related_order_type, related_order_id, 
		related_order_no, related_user_id, related_position_id, config_snapshot, remark, status) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		flow.FlowNo, flow.UserID, flow.Type, flow.Amount, flow.BalanceBefore, flow.BalanceAfter,
		flow.DepositBefore, flow.DepositAfter, flow.RelatedOrderType, flow.RelatedOrderID,
		flow.RelatedOrderNo, flow.RelatedUserID, flow.RelatedPositionID, flow.ConfigSnapshot,
		flow.Remark, flow.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	flow.ID = uint64(id)
	return nil
}

func (r *TransactionFlowRepository) ListFlows(ctx context.Context, userID uint64, flowType string, page, pageSize int) ([]model.TransactionFlow, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if userID > 0 {
		where += " AND user_id=?"
		args = append(args, userID)
	}
	if flowType != "" {
		where += " AND type=?"
		args = append(args, flowType)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM transaction_flows %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, flow_no, user_id, type, amount, balance_before, balance_after, 
		deposit_before, deposit_after, related_order_type, related_order_id, related_order_no, 
		related_user_id, related_position_id, config_snapshot, remark, status, created_at 
		FROM transaction_flows %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var flows []model.TransactionFlow
	for rows.Next() {
		var f model.TransactionFlow
		err := rows.Scan(&f.ID, &f.FlowNo, &f.UserID, &f.Type, &f.Amount, &f.BalanceBefore,
			&f.BalanceAfter, &f.DepositBefore, &f.DepositAfter, &f.RelatedOrderType,
			&f.RelatedOrderID, &f.RelatedOrderNo, &f.RelatedUserID, &f.RelatedPositionID,
			&f.ConfigSnapshot, &f.Remark, &f.Status, &f.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		flows = append(flows, f)
	}

	return flows, total, nil
}

type CommissionPoolRepository struct{}

func NewCommissionPoolRepository() *CommissionPoolRepository {
	return &CommissionPoolRepository{}
}

func (r *CommissionPoolRepository) GetPool(ctx context.Context, poolID uint64) (*model.CommissionPoolAccount, error) {
	query := `SELECT id, pool_name, balance, total_in, total_out, allow_overdraft, status, 
		created_at, updated_at FROM commission_pool_accounts WHERE id = ?`

	pool := &model.CommissionPoolAccount{}
	err := database.DB.QueryRowContext(ctx, query, poolID).Scan(
		&pool.ID, &pool.PoolName, &pool.Balance, &pool.TotalIn, &pool.TotalOut,
		&pool.AllowOverdraft, &pool.Status, &pool.CreatedAt, &pool.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func (r *CommissionPoolRepository) GetDefaultPool(ctx context.Context) (*model.CommissionPoolAccount, error) {
	query := `SELECT id, pool_name, balance, total_in, total_out, allow_overdraft, status, 
		created_at, updated_at FROM commission_pool_accounts WHERE status = 'active' LIMIT 1`

	pool := &model.CommissionPoolAccount{}
	err := database.DB.QueryRowContext(ctx, query).Scan(
		&pool.ID, &pool.PoolName, &pool.Balance, &pool.TotalIn, &pool.TotalOut,
		&pool.AllowOverdraft, &pool.Status, &pool.CreatedAt, &pool.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func (r *CommissionPoolRepository) UpdateBalance(ctx context.Context, tx *sql.Tx, poolID uint64, balance, totalIn, totalOut float64) error {
	query := `UPDATE commission_pool_accounts SET balance=?, total_in=?, total_out=? WHERE id=?`
	_, err := tx.ExecContext(ctx, query, balance, totalIn, totalOut, poolID)
	return err
}

func (r *CommissionPoolRepository) CreateFlow(ctx context.Context, tx *sql.Tx, flow *model.CommissionPoolFlow) error {
	query := `INSERT INTO commission_pool_flows (flow_no, pool_id, direction, source_type, amount, 
		balance_before, balance_after, related_user_id, related_position_id, related_order_type, 
		related_order_id, operator_admin_id, voucher_no, voucher_url, remark) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		flow.FlowNo, flow.PoolID, flow.Direction, flow.SourceType, flow.Amount,
		flow.BalanceBefore, flow.BalanceAfter, flow.RelatedUserID, flow.RelatedPositionID,
		flow.RelatedOrderType, flow.RelatedOrderID, flow.OperatorAdminID, flow.VoucherNo,
		flow.VoucherURL, flow.Remark)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	flow.ID = uint64(id)
	return nil
}

func (r *CommissionPoolRepository) ListFlows(ctx context.Context, poolID uint64, sourceType, direction string, page, pageSize int) ([]model.CommissionPoolFlow, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if poolID > 0 {
		where += " AND pool_id=?"
		args = append(args, poolID)
	}
	if sourceType != "" {
		where += " AND source_type=?"
		args = append(args, sourceType)
	}
	if direction != "" {
		where += " AND direction=?"
		args = append(args, direction)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM commission_pool_flows %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, flow_no, pool_id, direction, source_type, amount, 
		balance_before, balance_after, related_user_id, related_position_id, related_order_type, 
		related_order_id, operator_admin_id, voucher_no, voucher_url, remark, created_at 
		FROM commission_pool_flows %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var flows []model.CommissionPoolFlow
	for rows.Next() {
		var f model.CommissionPoolFlow
		err := rows.Scan(&f.ID, &f.FlowNo, &f.PoolID, &f.Direction, &f.SourceType, &f.Amount,
			&f.BalanceBefore, &f.BalanceAfter, &f.RelatedUserID, &f.RelatedPositionID,
			&f.RelatedOrderType, &f.RelatedOrderID, &f.OperatorAdminID, &f.VoucherNo,
			&f.VoucherURL, &f.Remark, &f.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		flows = append(flows, f)
	}

	return flows, total, nil
}

type CommissionRecordRepository struct{}

func NewCommissionRecordRepository() *CommissionRecordRepository {
	return &CommissionRecordRepository{}
}

func (r *CommissionRecordRepository) Create(ctx context.Context, tx *sql.Tx, record *model.CommissionRecord) error {
	query := `INSERT INTO commission_records (commission_no, volunteer_user_id, invited_user_id, 
		trigger_type, amount, status, pool_id, pool_flow_id, transaction_flow_id, 
		pool_allow_overdraft, pool_balance_snapshot, reviewed_by, reviewed_at, remark) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		record.CommissionNo, record.VolunteerUserID, record.InvitedUserID, record.TriggerType,
		record.Amount, record.Status, record.PoolID, record.PoolFlowID, record.TransactionFlowID,
		record.PoolAllowOverdraft, record.PoolBalanceSnapshot, record.ReviewedBy,
		record.ReviewedAt, record.Remark)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = uint64(id)
	return nil
}

func (r *CommissionRecordRepository) UpdateStatus(ctx context.Context, tx *sql.Tx, commissionNo, status string) error {
	query := `UPDATE commission_records SET status=? WHERE commission_no=?`
	_, err := tx.ExecContext(ctx, query, status, commissionNo)
	return err
}

func (r *CommissionRecordRepository) ListCommissions(ctx context.Context, volunteerUserID, invitedUserID uint64, status string, page, pageSize int) ([]model.CommissionRecord, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if volunteerUserID > 0 {
		where += " AND volunteer_user_id=?"
		args = append(args, volunteerUserID)
	}
	if invitedUserID > 0 {
		where += " AND invited_user_id=?"
		args = append(args, invitedUserID)
	}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM commission_records %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, commission_no, volunteer_user_id, invited_user_id, 
		trigger_type, amount, status, pool_id, pool_flow_id, transaction_flow_id, 
		pool_allow_overdraft, pool_balance_snapshot, reviewed_by, reviewed_at, remark, 
		created_at, updated_at FROM commission_records %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []model.CommissionRecord
	for rows.Next() {
		var rec model.CommissionRecord
		err := rows.Scan(&rec.ID, &rec.CommissionNo, &rec.VolunteerUserID, &rec.InvitedUserID,
			&rec.TriggerType, &rec.Amount, &rec.Status, &rec.PoolID, &rec.PoolFlowID,
			&rec.TransactionFlowID, &rec.PoolAllowOverdraft, &rec.PoolBalanceSnapshot,
			&rec.ReviewedBy, &rec.ReviewedAt, &rec.Remark, &rec.CreatedAt, &rec.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, rec)
	}

	return records, total, nil
}

func (r *CommissionRecordRepository) GetPendingCommissions(ctx context.Context, limit int) ([]model.CommissionRecord, error) {
	query := `SELECT id, commission_no, volunteer_user_id, invited_user_id, trigger_type, amount, 
		status, pool_id, pool_flow_id, transaction_flow_id, pool_allow_overdraft, 
		pool_balance_snapshot, reviewed_by, reviewed_at, remark, created_at, updated_at 
		FROM commission_records WHERE status = 'pending' ORDER BY id ASC LIMIT ?`

	rows, err := database.DB.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.CommissionRecord
	for rows.Next() {
		var rec model.CommissionRecord
		err := rows.Scan(&rec.ID, &rec.CommissionNo, &rec.VolunteerUserID, &rec.InvitedUserID,
			&rec.TriggerType, &rec.Amount, &rec.Status, &rec.PoolID, &rec.PoolFlowID,
			&rec.TransactionFlowID, &rec.PoolAllowOverdraft, &rec.PoolBalanceSnapshot,
			&rec.ReviewedBy, &rec.ReviewedAt, &rec.Remark, &rec.CreatedAt, &rec.UpdatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}

	return records, nil
}

type PendingBenefitRepository struct{}

func NewPendingBenefitRepository() *PendingBenefitRepository {
	return &PendingBenefitRepository{}
}

func (r *PendingBenefitRepository) Create(ctx context.Context, tx *sql.Tx, benefit *model.PendingBenefit) error {
	query := `INSERT INTO pending_benefits (benefit_no, user_id, position_id, amount, status, 
		target_bonus, platform_fee_type, platform_fee_value, platform_fee_amount, deposit_amount, 
		actual_amount, config_snapshot, generated_at, reviewed_by, reviewed_at, paid_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		benefit.BenefitNo, benefit.UserID, benefit.PositionID, benefit.Amount, benefit.Status,
		benefit.TargetBonus, benefit.PlatformFeeType, benefit.PlatformFeeValue,
		benefit.PlatformFeeAmount, benefit.DepositAmount, benefit.ActualAmount,
		benefit.ConfigSnapshot, benefit.GeneratedAt, benefit.ReviewedBy, benefit.ReviewedAt,
		benefit.PaidAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	benefit.ID = uint64(id)
	return nil
}

func (r *PendingBenefitRepository) GetByBenefitNo(ctx context.Context, benefitNo string) (*model.PendingBenefit, error) {
	query := `SELECT id, benefit_no, user_id, position_id, amount, status, target_bonus, 
		platform_fee_type, platform_fee_value, platform_fee_amount, deposit_amount, actual_amount, 
		config_snapshot, generated_at, reviewed_by, reviewed_at, paid_at, created_at, updated_at 
		FROM pending_benefits WHERE benefit_no = ?`

	benefit := &model.PendingBenefit{}
	err := database.DB.QueryRowContext(ctx, query, benefitNo).Scan(
		&benefit.ID, &benefit.BenefitNo, &benefit.UserID, &benefit.PositionID, &benefit.Amount,
		&benefit.Status, &benefit.TargetBonus, &benefit.PlatformFeeType, &benefit.PlatformFeeValue,
		&benefit.PlatformFeeAmount, &benefit.DepositAmount, &benefit.ActualAmount,
		&benefit.ConfigSnapshot, &benefit.GeneratedAt, &benefit.ReviewedBy, &benefit.ReviewedAt,
		&benefit.PaidAt, &benefit.CreatedAt, &benefit.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return benefit, nil
}

func (r *PendingBenefitRepository) ListBenefits(ctx context.Context, userID uint64, status, benefitNo string, page, pageSize int) ([]model.PendingBenefit, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if userID > 0 {
		where += " AND user_id=?"
		args = append(args, userID)
	}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	if benefitNo != "" {
		where += " AND benefit_no LIKE ?"
		args = append(args, "%"+benefitNo+"%")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM pending_benefits %s", where)
	var total int64
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	args = append(args, offset, pageSize)

	query := fmt.Sprintf(`SELECT id, benefit_no, user_id, position_id, amount, status, target_bonus, 
		platform_fee_type, platform_fee_value, platform_fee_amount, deposit_amount, actual_amount, 
		config_snapshot, generated_at, reviewed_by, reviewed_at, paid_at, created_at, updated_at 
		FROM pending_benefits %s ORDER BY id DESC LIMIT ?, ?`, where)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var benefits []model.PendingBenefit
	for rows.Next() {
		var b model.PendingBenefit
		err := rows.Scan(&b.ID, &b.BenefitNo, &b.UserID, &b.PositionID, &b.Amount, &b.Status,
			&b.TargetBonus, &b.PlatformFeeType, &b.PlatformFeeValue, &b.PlatformFeeAmount,
			&b.DepositAmount, &b.ActualAmount, &b.ConfigSnapshot, &b.GeneratedAt, &b.ReviewedBy,
			&b.ReviewedAt, &b.PaidAt, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		benefits = append(benefits, b)
	}

	return benefits, total, nil
}

type DepositTaskRepository struct{}

func NewDepositTaskRepository() *DepositTaskRepository {
	return &DepositTaskRepository{}
}

func (r *DepositTaskRepository) Create(ctx context.Context, tx *sql.Tx, task *model.DepositTask) error {
	query := `INSERT INTO deposit_tasks (task_no, user_id, position_id, total_deposit, 
		remaining_deposit, required_invites, completed_invites, refund_required_invites, 
		refunded_invites, refund_amount_per_invite, next_check_date, deadline, status, config_snapshot) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		task.TaskNo, task.UserID, task.PositionID, task.TotalDeposit, task.RemainingDeposit,
		task.RequiredInvites, task.CompletedInvites, task.RefundRequiredInvites,
		task.RefundedInvites, task.RefundAmountPerInvite, task.NextCheckDate, task.Deadline,
		task.Status, task.ConfigSnapshot)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	task.ID = uint64(id)
	return nil
}

func (r *DepositTaskRepository) GetByTaskNo(ctx context.Context, taskNo string) (*model.DepositTask, error) {
	query := `SELECT id, task_no, user_id, position_id, total_deposit, remaining_deposit, 
		required_invites, completed_invites, refund_required_invites, refunded_invites, 
		refund_amount_per_invite, next_check_date, deadline, status, config_snapshot, 
		created_at, updated_at FROM deposit_tasks WHERE task_no = ?`

	task := &model.DepositTask{}
	err := database.DB.QueryRowContext(ctx, query, taskNo).Scan(
		&task.ID, &task.TaskNo, &task.UserID, &task.PositionID, &task.TotalDeposit,
		&task.RemainingDeposit, &task.RequiredInvites, &task.CompletedInvites,
		&task.RefundRequiredInvites, &task.RefundedInvites, &task.RefundAmountPerInvite,
		&task.NextCheckDate, &task.Deadline, &task.Status, &task.ConfigSnapshot,
		&task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *DepositTaskRepository) GetByUserID(ctx context.Context, userID uint64, status string) (*model.DepositTask, error) {
	query := `SELECT id, task_no, user_id, position_id, total_deposit, remaining_deposit, 
		required_invites, completed_invites, refund_required_invites, refunded_invites, 
		refund_amount_per_invite, next_check_date, deadline, status, config_snapshot, 
		created_at, updated_at FROM deposit_tasks WHERE user_id = ?`
	
	args := []interface{}{userID}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	query += " ORDER BY id DESC LIMIT 1"

	task := &model.DepositTask{}
	err := database.DB.QueryRowContext(ctx, query, args...).Scan(
		&task.ID, &task.TaskNo, &task.UserID, &task.PositionID, &task.TotalDeposit,
		&task.RemainingDeposit, &task.RequiredInvites, &task.CompletedInvites,
		&task.RefundRequiredInvites, &task.RefundedInvites, &task.RefundAmountPerInvite,
		&task.NextCheckDate, &task.Deadline, &task.Status, &task.ConfigSnapshot,
		&task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *DepositTaskRepository) Update(ctx context.Context, tx *sql.Tx, task *model.DepositTask) error {
	query := `UPDATE deposit_tasks SET user_id=?, position_id=?, total_deposit=?, 
		remaining_deposit=?, required_invites=?, completed_invites=?, refund_required_invites=?, 
		refunded_invites=?, refund_amount_per_invite=?, next_check_date=?, deadline=?, 
		status=?, config_snapshot=? WHERE id=?`

	_, err := tx.ExecContext(ctx, query,
		task.UserID, task.PositionID, task.TotalDeposit, task.RemainingDeposit,
		task.RequiredInvites, task.CompletedInvites, task.RefundRequiredInvites,
		task.RefundedInvites, task.RefundAmountPerInvite, task.NextCheckDate, task.Deadline,
		task.Status, task.ConfigSnapshot, task.ID)
	return err
}

func (r *DepositTaskRepository) GetInProgressTasks(ctx context.Context) ([]model.DepositTask, error) {
	query := `SELECT id, task_no, user_id, position_id, total_deposit, remaining_deposit, 
		required_invites, completed_invites, refund_required_invites, refunded_invites, 
		refund_amount_per_invite, next_check_date, deadline, status, config_snapshot, 
		created_at, updated_at FROM deposit_tasks WHERE status = 'in_progress' ORDER BY id ASC`

	rows, err := database.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.DepositTask
	for rows.Next() {
		var t model.DepositTask
		err := rows.Scan(&t.ID, &t.TaskNo, &t.UserID, &t.PositionID, &t.TotalDeposit,
			&t.RemainingDeposit, &t.RequiredInvites, &t.CompletedInvites,
			&t.RefundRequiredInvites, &t.RefundedInvites, &t.RefundAmountPerInvite,
			&t.NextCheckDate, &t.Deadline, &t.Status, &t.ConfigSnapshot,
			&t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

type DepositTaskStageRepository struct{}

func NewDepositTaskStageRepository() *DepositTaskStageRepository {
	return &DepositTaskStageRepository{}
}

func (r *DepositTaskStageRepository) Create(ctx context.Context, tx *sql.Tx, stage *model.DepositTaskStage) error {
	query := `INSERT INTO deposit_task_stages (stage_no, task_id, period_start, period_end, 
		required_invites, completed_invites, deducted_amount, status) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		stage.StageNo, stage.TaskID, stage.PeriodStart, stage.PeriodEnd,
		stage.RequiredInvites, stage.CompletedInvites, stage.DeductedAmount, stage.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	stage.ID = uint64(id)
	return nil
}

func (r *DepositTaskStageRepository) GetByTaskID(ctx context.Context, taskID uint64) ([]model.DepositTaskStage, error) {
	query := `SELECT id, stage_no, task_id, period_start, period_end, required_invites, 
		completed_invites, deducted_amount, status, created_at, updated_at 
		FROM deposit_task_stages WHERE task_id = ? ORDER BY stage_no ASC`

	rows, err := database.DB.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stages []model.DepositTaskStage
	for rows.Next() {
		var s model.DepositTaskStage
		err := rows.Scan(&s.ID, &s.StageNo, &s.TaskID, &s.PeriodStart, &s.PeriodEnd,
			&s.RequiredInvites, &s.CompletedInvites, &s.DeductedAmount, &s.Status,
			&s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		stages = append(stages, s)
	}

	return stages, nil
}

func (r *DepositTaskStageRepository) Update(ctx context.Context, tx *sql.Tx, stage *model.DepositTaskStage) error {
	query := `UPDATE deposit_task_stages SET stage_no=?, task_id=?, period_start=?, period_end=?, 
		required_invites=?, completed_invites=?, deducted_amount=?, status=? WHERE id=?`

	_, err := tx.ExecContext(ctx, query,
		stage.StageNo, stage.TaskID, stage.PeriodStart, stage.PeriodEnd,
		stage.RequiredInvites, stage.CompletedInvites, stage.DeductedAmount, stage.Status, stage.ID)
	return err
}

type InheritanceQueueRepository struct{}

func NewInheritanceQueueRepository() *InheritanceQueueRepository {
	return &InheritanceQueueRepository{}
}

func (r *InheritanceQueueRepository) Create(ctx context.Context, tx *sql.Tx, queue *model.InheritanceQueue) error {
	query := `INSERT INTO inheritance_queue (original_position_id, original_user_id, 
		parent_position_id, level, invalid_time, queue_time, available_after, status, 
		assigned_user_id, assigned_position_id, assigned_at, remark) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		queue.OriginalPositionID, queue.OriginalUserID, queue.ParentPositionID, queue.Level,
		queue.InvalidTime, queue.QueueTime, queue.AvailableAfter, queue.Status,
		queue.AssignedUserID, queue.AssignedPositionID, queue.AssignedAt, queue.Remark)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	queue.ID = uint64(id)
	return nil
}

func (r *InheritanceQueueRepository) GetByID(ctx context.Context, id uint64) (*model.InheritanceQueue, error) {
	query := `SELECT id, original_position_id, original_user_id, parent_position_id, level, 
		invalid_time, queue_time, available_after, status, assigned_user_id, 
		assigned_position_id, assigned_at, remark, created_at, updated_at 
		FROM inheritance_queue WHERE id = ?`

	queue := &model.InheritanceQueue{}
	err := database.DB.QueryRowContext(ctx, query, id).Scan(
		&queue.ID, &queue.OriginalPositionID, &queue.OriginalUserID, &queue.ParentPositionID,
		&queue.Level, &queue.InvalidTime, &queue.QueueTime, &queue.AvailableAfter, &queue.Status,
		&queue.AssignedUserID, &queue.AssignedPositionID, &queue.AssignedAt, &queue.Remark,
		&queue.CreatedAt, &queue.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return queue, nil
}

func (r *InheritanceQueueRepository) GetWaitingQueues(ctx context.Context) ([]model.InheritanceQueue, error) {
	query := `SELECT id, original_position_id, original_user_id, parent_position_id, level, 
		invalid_time, queue_time, available_after, status, assigned_user_id, 
		assigned_position_id, assigned_at, remark, created_at, updated_at 
		FROM inheritance_queue WHERE status = 'waiting' AND available_after <= NOW() 
		ORDER BY queue_time ASC`

	rows, err := database.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var queues []model.InheritanceQueue
	for rows.Next() {
		var q model.InheritanceQueue
		err := rows.Scan(&q.ID, &q.OriginalPositionID, &q.OriginalUserID, &q.ParentPositionID,
			&q.Level, &q.InvalidTime, &q.QueueTime, &q.AvailableAfter, &q.Status,
			&q.AssignedUserID, &q.AssignedPositionID, &q.AssignedAt, &q.Remark,
			&q.CreatedAt, &q.UpdatedAt)
		if err != nil {
			return nil, err
		}
		queues = append(queues, q)
	}

	return queues, nil
}

func (r *InheritanceQueueRepository) Update(ctx context.Context, tx *sql.Tx, queue *model.InheritanceQueue) error {
	query := `UPDATE inheritance_queue SET original_position_id=?, original_user_id=?, 
		parent_position_id=?, level=?, invalid_time=?, queue_time=?, available_after=?, 
		status=?, assigned_user_id=?, assigned_position_id=?, assigned_at=?, remark=? WHERE id=?`

	_, err := tx.ExecContext(ctx, query,
		queue.OriginalPositionID, queue.OriginalUserID, queue.ParentPositionID, queue.Level,
		queue.InvalidTime, queue.QueueTime, queue.AvailableAfter, queue.Status,
		queue.AssignedUserID, queue.AssignedPositionID, queue.AssignedAt, queue.Remark, queue.ID)
	return err
}

type SystemConfigRepository struct{}

func NewSystemConfigRepository() *SystemConfigRepository {
	return &SystemConfigRepository{}
}

func (r *SystemConfigRepository) GetByKey(ctx context.Context, key string) (*model.SystemConfig, error) {
	query := `SELECT id, config_key, config_value, value_type, description, is_public, 
		updated_by, created_at, updated_at FROM system_configs WHERE config_key = ?`

	config := &model.SystemConfig{}
	err := database.DB.QueryRowContext(ctx, query, key).Scan(
		&config.ID, &config.ConfigKey, &config.ConfigValue, &config.ValueType,
		&config.Description, &config.IsPublic, &config.UpdatedBy, &config.CreatedAt, &config.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func (r *SystemConfigRepository) GetAllConfigs(ctx context.Context) ([]model.SystemConfig, error) {
	query := `SELECT id, config_key, config_value, value_type, description, is_public, 
		updated_by, created_at, updated_at FROM system_configs ORDER BY config_key ASC`

	rows, err := database.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []model.SystemConfig
	for rows.Next() {
		var c model.SystemConfig
		err := rows.Scan(&c.ID, &c.ConfigKey, &c.ConfigValue, &c.ValueType, &c.Description,
			&c.IsPublic, &c.UpdatedBy, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		configs = append(configs, c)
	}

	return configs, nil
}

func (r *SystemConfigRepository) Update(ctx context.Context, tx *sql.Tx, key, value string, adminID uint64) error {
	query := `UPDATE system_configs SET config_value=?, updated_by=? WHERE config_key=?`
	_, err := tx.ExecContext(ctx, query, value, adminID, key)
	return err
}

type UserRiskRecordRepository struct{}

func NewUserRiskRecordRepository() *UserRiskRecordRepository {
	return &UserRiskRecordRepository{}
}

func (r *UserRiskRecordRepository) Create(ctx context.Context, tx *sql.Tx, record *model.UserRiskRecord) error {
	query := `INSERT INTO user_risk_records (user_id, risk_type, evidence, status, review_action, 
		reviewed_by, reviewed_at, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		record.UserID, record.RiskType, record.Evidence, record.Status, record.ReviewAction,
		record.ReviewedBy, record.ReviewedAt, record.Remark)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = uint64(id)
	return nil
}

func (r *UserRiskRecordRepository) UpdateReview(ctx context.Context, tx *sql.Tx, id uint64, action string, adminID uint64, remark string) error {
	query := `UPDATE user_risk_records SET status=?, review_action=?, reviewed_by=?, reviewed_at=?, remark=? WHERE id=?`
	_, err := tx.ExecContext(ctx, query, "confirmed", action, adminID, time.Now(), remark, id)
	return err
}
