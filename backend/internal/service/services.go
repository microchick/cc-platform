package service

import (
	"cc-platform/internal/database"
	"cc-platform/internal/model"
	"cc-platform/internal/repository"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

type RechargeService struct {
	orderRepo    *repository.RechargeOrderRepository
	userRepo     *repository.UserRepository
	positionRepo *repository.PositionRepository
	flowRepo     *repository.TransactionFlowRepository
	poolRepo     *repository.CommissionPoolRepository
	configRepo   *repository.SystemConfigRepository
}

func NewRechargeService() *RechargeService {
	return &RechargeService{
		orderRepo:    repository.NewRechargeOrderRepository(),
		userRepo:     repository.NewUserRepository(),
		positionRepo: repository.NewPositionRepository(),
		flowRepo:     repository.NewTransactionFlowRepository(),
		poolRepo:     repository.NewCommissionPoolRepository(),
		configRepo:   repository.NewSystemConfigRepository(),
	}
}

func (s *RechargeService) CreateRechargeOrder(ctx context.Context, userID uint64, req *CreateRechargeRequest) (*RechargeOrderResponse, error) {
	entryFee, err := s.getConfigFloat("entry_fee", 300)
	if err != nil {
		return nil, fmt.Errorf("获取入场金额配置失败: %w", err)
	}

	amount := req.Amount
	if amount <= 0 {
		amount = entryFee
	}

	orderNo := generateOrderNo("RC")
	order := &model.RechargeOrder{
		OrderNo:   orderNo,
		UserID:    userID,
		Amount:    amount,
		PayMethod: req.PayMethod,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	err = s.orderRepo.Create(ctx, tx, order)
	if err != nil {
		return nil, fmt.Errorf("创建订单失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	payURL := fmt.Sprintf("https://pay.example.com/order/%s", orderNo)

	return &RechargeOrderResponse{
		OrderNo:  order.OrderNo,
		Amount:   order.Amount,
		PayMethod: order.PayMethod,
		Status:   order.Status,
		PayURL:   payURL,
	}, nil
}

func (s *RechargeService) ProcessPaymentCallback(ctx context.Context, req *PaymentCallbackRequest) error {
	order, err := s.orderRepo.GetByOrderNo(ctx, req.OrderNo)
	if err != nil {
		return fmt.Errorf("订单不存在: %w", err)
	}

	if order.Status == "success" {
		return nil
	}

	if order.Status != "pending" {
		return fmt.Errorf("订单状态异常")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	err = s.orderRepo.UpdateStatus(ctx, tx, req.OrderNo, "success", &now)
	if err != nil {
		return fmt.Errorf("更新订单状态失败: %w", err)
	}

	err = s.processRechargeSuccess(ctx, tx, order)
	if err != nil {
		return fmt.Errorf("处理充值成功失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

func (s *RechargeService) processRechargeSuccess(ctx context.Context, tx *sql.Tx, order *model.RechargeOrder) error {
	user, err := s.userRepo.GetByID(ctx, order.UserID)
	if err != nil {
		return fmt.Errorf("获取用户失败: %w", err)
	}

	entryFee, _ := s.getConfigFloat("entry_fee", 300)
	parentPrincipalReturn, _ := s.getConfigFloat("parent_principal_return", 100)
	upwardBonusTotal, _ := s.getConfigFloat("upward_bonus_total", 200)

	configSnapshot, _ := json.Marshal(map[string]interface{}{
		"entry_fee":               entryFee,
		"parent_principal_return": parentPrincipalReturn,
		"upward_bonus_total":      upwardBonusTotal,
	})

	flowNo := generateOrderNo("TF")
	flow := &model.TransactionFlow{
		FlowNo:         flowNo,
		UserID:         user.ID,
		Type:           "recharge",
		Amount:         order.Amount,
		BalanceBefore:  user.Balance,
		BalanceAfter:   user.Balance + order.Amount,
		RelatedOrderType: toNullString("recharge"),
		RelatedOrderID:   toNullInt64(int64(order.ID)),
		RelatedOrderNo:   toNullString(order.OrderNo),
		ConfigSnapshot:   toNullString(string(configSnapshot)),
		Remark:           toNullString("充值成功"),
		Status:           "success",
	}
	err = s.flowRepo.Create(ctx, tx, flow)
	if err != nil {
		return fmt.Errorf("创建充值流水失败: %w", err)
	}

	user.Balance += order.Amount
	err = s.userRepo.UpdateBalance(ctx, tx, user.ID, user.Balance)
	if err != nil {
		return fmt.Errorf("更新用户余额失败: %w", err)
	}

	if user.Role == "participant" || user.Balance >= entryFee {
		err = s.splitRechargeFunds(ctx, tx, user, order, configSnapshot)
		if err != nil {
			return fmt.Errorf("资金拆分失败: %w", err)
		}
	}

	return nil
}

func (s *RechargeService) splitRechargeFunds(ctx context.Context, tx *sql.Tx, user *model.User, order *model.RechargeOrder, configSnapshot []byte) error {
	parentPrincipalReturn, _ := s.getConfigFloat("parent_principal_return", 100)

	position, err := s.positionRepo.GetByUserID(ctx, user.ID, "active")
	if err != nil {
		return nil
	}

	if position.ParentPositionID.Valid {
		parentPos, err := s.positionRepo.GetByID(ctx, uint64(position.ParentPositionID.Int64))
		if err == nil {
			parentUser, err := s.userRepo.GetByID(ctx, parentPos.UserID)
			if err == nil {
				flowNo := generateOrderNo("TF")
				flow := &model.TransactionFlow{
					FlowNo:         flowNo,
					UserID:         parentUser.ID,
					Type:           "principal_return",
					Amount:         parentPrincipalReturn,
					BalanceBefore:  parentUser.Balance,
					BalanceAfter:   parentUser.Balance + parentPrincipalReturn,
					RelatedOrderType: toNullString("recharge"),
					RelatedOrderID:   toNullInt64(int64(order.ID)),
					RelatedOrderNo:   toNullString(order.OrderNo),
					RelatedUserID:    toNullInt64(int64(user.ID)),
					RelatedPositionID: toNullInt64(int64(position.ID)),
					ConfigSnapshot:   toNullString(string(configSnapshot)),
					Remark:           toNullString("上级本金返还"),
					Status:           "success",
				}
				err = s.flowRepo.Create(ctx, tx, flow)
				if err != nil {
					return err
				}

				parentUser.Balance += parentPrincipalReturn
				err = s.userRepo.UpdateBalance(ctx, tx, parentUser.ID, parentUser.Balance)
				if err != nil {
					return err
				}
			}
		}
	}

	return s.distributeUpwardBonus(ctx, tx, user, order, configSnapshot)
}

func (s *RechargeService) distributeUpwardBonus(ctx context.Context, tx *sql.Tx, user *model.User, order *model.RechargeOrder, configSnapshot []byte) error {
	bonusLevels := []string{"upward_bonus_level_1", "upward_bonus_level_2", "upward_bonus_level_3", "upward_bonus_level_4"}
	defaultBonuses := []float64{50, 50, 50, 50}

	position, err := s.positionRepo.GetByUserID(ctx, user.ID, "active")
	if err != nil {
		return nil
	}

	currentPosID := position.ID
	for i, levelKey := range bonusLevels {
		bonusAmount, err := s.getConfigFloat(levelKey, defaultBonuses[i])
		if err != nil || bonusAmount <= 0 {
			continue
		}

		pos, err := s.positionRepo.GetByID(ctx, currentPosID)
		if err != nil || !pos.ParentPositionID.Valid {
			break
		}

		parentPos, err := s.positionRepo.GetByID(ctx, uint64(pos.ParentPositionID.Int64))
		if err != nil {
			break
		}

		parentUser, err := s.userRepo.GetByID(ctx, parentPos.UserID)
		if err != nil {
			break
		}

		flowNo := generateOrderNo("TF")
		flow := &model.TransactionFlow{
			FlowNo:         flowNo,
			UserID:         parentUser.ID,
			Type:           "upward_bonus",
			Amount:         bonusAmount,
			BalanceBefore:  parentUser.Balance,
			BalanceAfter:   parentUser.Balance + bonusAmount,
			RelatedOrderType: toNullString("recharge"),
			RelatedOrderID:   toNullInt64(int64(order.ID)),
			RelatedOrderNo:   toNullString(order.OrderNo),
			RelatedUserID:    toNullInt64(int64(user.ID)),
			RelatedPositionID: toNullInt64(int64(position.ID)),
			ConfigSnapshot:   toNullString(string(configSnapshot)),
			Remark:           toNullString(fmt.Sprintf("向上第%d级分账", i+1)),
			Status:           "success",
		}
		err = s.flowRepo.Create(ctx, tx, flow)
		if err != nil {
			return err
		}

		parentUser.Balance += bonusAmount
		err = s.userRepo.UpdateBalance(ctx, tx, parentUser.ID, parentUser.Balance)
		if err != nil {
			return err
		}

		currentPosID = parentPos.ID
	}

	return nil
}

func (s *RechargeService) ManualConfirmOrder(ctx context.Context, adminID uint64, orderNo, remark string) error {
	order, err := s.orderRepo.GetByOrderNo(ctx, orderNo)
	if err != nil {
		return fmt.Errorf("订单不存在: %w", err)
	}

	if order.Status == "success" {
		return fmt.Errorf("订单已处理")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	err = s.orderRepo.UpdateStatus(ctx, tx, orderNo, "success", &now)
	if err != nil {
		return fmt.Errorf("更新订单状态失败: %w", err)
	}

	err = s.processRechargeSuccess(ctx, tx, order)
	if err != nil {
		return fmt.Errorf("处理充值成功失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

func (s *RechargeService) getConfigFloat(key string, defaultVal float64) (float64, error) {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal, err
	}
	var val float64
	_, err = fmt.Sscanf(config.ConfigValue, "%f", &val)
	if err != nil {
		return defaultVal, err
	}
	return val, nil
}

func (s *RechargeService) getConfigString(key string, defaultVal string) string {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal
	}
	return config.ConfigValue
}

type CreateRechargeRequest struct {
	Amount    float64 `json:"amount"`
	PayMethod string  `json:"pay_method"`
	Purpose   string  `json:"purpose"`
}

type RechargeOrderResponse struct {
	OrderNo   string  `json:"order_no"`
	Amount    float64 `json:"amount"`
	PayMethod string  `json:"pay_method"`
	Status    string  `json:"status"`
	PayURL    string  `json:"pay_url"`
}

type PaymentCallbackRequest struct {
	OrderNo string  `json:"order_no"`
	Amount  float64 `json:"amount"`
	Status  string  `json:"status"`
	TradeNo string  `json:"trade_no"`
	Sign    string  `json:"sign"`
}

type UserService struct {
	userRepo     *repository.UserRepository
	positionRepo *repository.PositionRepository
	configRepo   *repository.SystemConfigRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo:     repository.NewUserRepository(),
		positionRepo: repository.NewPositionRepository(),
		configRepo:   repository.NewSystemConfigRepository(),
	}
}

func (s *UserService) GetProfile(ctx context.Context, userID uint64) (*UserProfileResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	return &UserProfileResponse{
		ID:                user.ID,
		Username:          user.Username,
		Phone:             user.Phone,
		RealName:          user.RealName.String,
		Role:              user.Role,
		Level:             user.Level,
		Balance:           user.Balance,
		FrozenBalance:     user.FrozenBalance,
		DepositTotal:      user.DepositTotal,
		DepositAvailable:  user.DepositAvailable,
		PendingBenefitTotal: user.PendingBenefitTotal,
		Status:            user.Status,
		RiskLevel:         user.RiskLevel,
	}, nil
}

func (s *UserService) SubmitRealName(ctx context.Context, userID uint64, req *RealNameRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %w", err)
	}

	if user.RealName.Valid {
		return fmt.Errorf("实名信息已提交，不可修改")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	user.RealName = toNullString(req.RealName)
	user.IDCard = toNullString(req.IDCard)
	user.RealNameVerifiedAt = toNullTime(time.Now())
	err = s.userRepo.Update(ctx, tx, user)
	if err != nil {
		return fmt.Errorf("更新实名信息失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

func (s *UserService) BindWithdrawAccount(ctx context.Context, userID uint64, req *WithdrawAccountRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %w", err)
	}

	if !user.RealName.Valid {
		return fmt.Errorf("请先完成实名认证")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	user.WithdrawAccountName = user.RealName
	user.WithdrawMethod = toNullString(req.WithdrawMethod)
	user.WithdrawAccount = toNullString(req.AccountNo)
	err = s.userRepo.Update(ctx, tx, user)
	if err != nil {
		return fmt.Errorf("更新提现账户失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

func (s *UserService) UpgradeRole(ctx context.Context, userID uint64, req *UpgradeRoleRequest) (*UpgradeRoleResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	entryFee, _ := s.getConfigFloat("entry_fee", 300)

	if user.Role == "participant" {
		return nil, fmt.Errorf("已是众筹者身份")
	}

	if req.Source == "balance" && user.Balance < entryFee {
		return nil, fmt.Errorf("余额不足，需要%.2f元", entryFee)
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	if req.Source == "balance" {
		user.Balance -= entryFee
		err = s.userRepo.UpdateBalance(ctx, tx, user.ID, user.Balance)
		if err != nil {
			return nil, fmt.Errorf("扣减余额失败: %w", err)
		}

		flowNo := generateOrderNo("TF")
		flow := &model.TransactionFlow{
			FlowNo:         flowNo,
			UserID:         user.ID,
			Type:           "entry_split",
			Amount:         -entryFee,
			BalanceBefore:  user.Balance + entryFee,
			BalanceAfter:   user.Balance,
			Remark:         toNullString("升级为众筹者，扣除入场费"),
			Status:         "success",
		}
		err = s.flowRepo.Create(ctx, tx, flow)
		if err != nil {
			return nil, fmt.Errorf("创建流水失败: %w", err)
		}
	}

	user.Role = "participant"
	user.Level = 1
	user.ActivatedAt = toNullTime(time.Now())
	err = s.userRepo.Update(ctx, tx, user)
	if err != nil {
		return nil, fmt.Errorf("更新用户角色失败: %w", err)
	}

	position := &model.Position{
		UserID:           user.ID,
		Level:            1,
		Status:           "active",
		JoinTime:         time.Now(),
		RechargeTime:     toNullTime(time.Now()),
		ExpectedTeamSize: 3,
		CurrentTeamSize:  0,
	}

	if user.InviterUserID.Valid {
		inviterPos, err := s.positionRepo.GetByUserID(ctx, uint64(user.InviterUserID.Int64), "active")
		if err == nil {
			position.ParentPositionID = toNullInt64(int64(inviterPos.ID))
			position.InviterUserID = user.InviterUserID
		}
	}

	err = s.positionRepo.Create(ctx, tx, position)
	if err != nil {
		return nil, fmt.Errorf("创建位置失败: %w", err)
	}

	if position.ParentPositionID.Valid {
		err = s.positionRepo.AddClosure(ctx, tx, uint64(position.ParentPositionID.Int64), position.ID, 1)
		if err != nil {
			return nil, fmt.Errorf("添加位置关系失败: %w", err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	return &UpgradeRoleResponse{
		Role:             user.Role,
		Level:            user.Level,
		PositionID:       position.ID,
		ParentPositionID: position.ParentPositionID.Int64,
	}, nil
}

func (s *UserService) GetCurrentPosition(ctx context.Context, userID uint64) (*PositionInfoResponse, error) {
	position, err := s.positionRepo.GetByUserID(ctx, userID, "active")
	if err != nil {
		return nil, fmt.Errorf("获取位置信息失败: %w", err)
	}

	return &PositionInfoResponse{
		PositionID:          position.ID,
		Level:               position.Level,
		Status:              position.Status,
		JoinTime:            position.JoinTime,
		ExpectedTeamSize:    position.ExpectedTeamSize,
		CurrentTeamSize:     position.CurrentTeamSize,
		DirectCompletedCount: position.DirectCompletedCount,
	}, nil
}

func (s *UserService) GetTeamTree(ctx context.Context, userID uint64, positionID uint64, depth int) (*TeamTreeResponse, error) {
	if positionID == 0 {
		pos, err := s.positionRepo.GetByUserID(ctx, userID, "active")
		if err != nil {
			return nil, fmt.Errorf("获取位置信息失败: %w", err)
		}
		positionID = pos.ID
	}

	position, err := s.positionRepo.GetByID(ctx, positionID)
	if err != nil {
		return nil, fmt.Errorf("获取位置信息失败: %w", err)
	}

	children, err := s.positionRepo.GetChildren(ctx, positionID)
	if err != nil {
		return nil, fmt.Errorf("获取下级位置失败: %w", err)
	}

	var childNodes []TeamTreeNode
	for _, child := range children {
		childUser, _ := s.userRepo.GetByID(ctx, child.UserID)
		childNodes = append(childNodes, TeamTreeNode{
			PositionID: child.ID,
			UserID:     child.UserID,
			Username:   childUser.Username,
			Level:      child.Level,
			Status:     child.Status,
		})
	}

	return &TeamTreeResponse{
		PositionID: position.ID,
		UserID:     position.UserID,
		Level:      position.Level,
		Children:   childNodes,
	}, nil
}

func (s *UserService) RestartPosition(ctx context.Context, userID uint64, req *RestartPositionRequest) (*RestartPositionResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	restartDeposit, _ := s.getConfigFloat("restart_deposit_amount", 1200)

	if user.Balance < restartDeposit {
		return nil, fmt.Errorf("余额不足，需要%.2f元重新参与", restartDeposit)
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	user.Balance -= restartDeposit
	err = s.userRepo.UpdateBalance(ctx, tx, user.ID, user.Balance)
	if err != nil {
		return nil, fmt.Errorf("扣减余额失败: %w", err)
	}

	position := &model.Position{
		UserID:           user.ID,
		Level:            1,
		Status:           "active",
		JoinTime:         time.Now(),
		RechargeTime:     toNullTime(time.Now()),
		ExpectedTeamSize: 3,
		CurrentTeamSize:  0,
		CycleNo:          2,
	}

	err = s.positionRepo.Create(ctx, tx, position)
	if err != nil {
		return nil, fmt.Errorf("创建新位置失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	return &RestartPositionResponse{
		PositionID:    position.ID,
		Level:         position.Level,
		Status:        position.Status,
		DepositAmount: restartDeposit,
	}, nil
}

func (s *UserService) getConfigFloat(key string, defaultVal float64) (float64, error) {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal, err
	}
	var val float64
	_, err = fmt.Sscanf(config.ConfigValue, "%f", &val)
	if err != nil {
		return defaultVal, err
	}
	return val, nil
}

type UserProfileResponse struct {
	ID                uint64  `json:"id"`
	Username          string  `json:"username"`
	Phone             string  `json:"phone"`
	RealName          string  `json:"real_name"`
	Role              string  `json:"role"`
	Level             int     `json:"level"`
	Balance           float64 `json:"balance"`
	FrozenBalance     float64 `json:"frozen_balance"`
	DepositTotal      float64 `json:"deposit_total"`
	DepositAvailable  float64 `json:"deposit_available"`
	PendingBenefitTotal float64 `json:"pending_benefit_total"`
	Status            string  `json:"status"`
	RiskLevel         string  `json:"risk_level"`
}

type RealNameRequest struct {
	RealName string `json:"real_name"`
	IDCard   string `json:"id_card"`
}

type WithdrawAccountRequest struct {
	WithdrawMethod string `json:"withdraw_method"`
	AccountNo      string `json:"account_no"`
}

type UpgradeRoleRequest struct {
	Source         string `json:"source"`
	RechargeOrderNo string `json:"recharge_order_no"`
}

type UpgradeRoleResponse struct {
	Role             string `json:"role"`
	Level            int    `json:"level"`
	PositionID       uint64 `json:"position_id"`
	ParentPositionID int64  `json:"parent_position_id"`
}

type PositionInfoResponse struct {
	PositionID          uint64    `json:"position_id"`
	Level               int       `json:"level"`
	Status              string    `json:"status"`
	JoinTime            time.Time `json:"join_time"`
	ExpectedTeamSize    int       `json:"expected_team_size"`
	CurrentTeamSize     int       `json:"current_team_size"`
	DirectCompletedCount int      `json:"direct_completed_count"`
}

type TeamTreeResponse struct {
	PositionID uint64        `json:"position_id"`
	UserID     uint64        `json:"user_id"`
	Level      int           `json:"level"`
	Children   []TeamTreeNode `json:"children"`
}

type TeamTreeNode struct {
	PositionID uint64 `json:"position_id"`
	UserID     uint64 `json:"user_id"`
	Username   string `json:"username"`
	Level      int    `json:"level"`
	Status     string `json:"status"`
}

type RestartPositionRequest struct {
	RechargeOrderNo string `json:"recharge_order_no"`
}

type RestartPositionResponse struct {
	PositionID    uint64  `json:"position_id"`
	Level         int     `json:"level"`
	Status        string  `json:"status"`
	DepositAmount float64 `json:"deposit_amount"`
}

func toNullTime(t time.Time) interface{} {
	return t
}

type WithdrawService struct {
	userRepo       *repository.UserRepository
	withdrawRepo   *repository.WithdrawRequestRepository
	benefitRepo    *repository.PendingBenefitRepository
	flowRepo       *repository.TransactionFlowRepository
	configRepo     *repository.SystemConfigRepository
}

func NewWithdrawService() *WithdrawService {
	return &WithdrawService{
		userRepo:     repository.NewUserRepository(),
		withdrawRepo: repository.NewWithdrawRequestRepository(),
		benefitRepo:  repository.NewPendingBenefitRepository(),
		flowRepo:     repository.NewTransactionFlowRepository(),
		configRepo:   repository.NewSystemConfigRepository(),
	}
}

func (s *WithdrawService) ApplyWithdraw(ctx context.Context, userID uint64, req *WithdrawApplyRequest) (*WithdrawApplyResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	if !user.WithdrawAccount.Valid || !user.WithdrawMethod.Valid {
		return nil, fmt.Errorf("请先绑定提现账户")
	}

	var amount float64
	var benefitID *int64

	if req.PendingBenefitNo != "" {
		benefit, err := s.benefitRepo.GetByBenefitNo(ctx, req.PendingBenefitNo)
		if err != nil {
			return nil, fmt.Errorf("待提现收益不存在: %w", err)
		}

		if benefit.Status != "pending" {
			return nil, fmt.Errorf("待提现收益状态异常")
		}

		amount = benefit.Amount
		id := int64(benefit.ID)
		benefitID = &id
	} else {
		amount = req.Amount
		if amount <= 0 || amount > user.Balance {
			return nil, fmt.Errorf("提现金额异常")
		}
	}

	platformFeeType := s.getConfigString("platform_fee_type", "fixed")
	var feeAmount float64
	if platformFeeType == "percent" {
		feePercent, _ := s.getConfigFloat("platform_fee_percent", 2)
		feeAmount = math.Round(amount*feePercent/100*100) / 100
	} else {
		feeAmount, _ = s.getConfigFloat("platform_fee_fixed", 300)
	}

	depositAmount := 0.0
	if req.PendingBenefitNo != "" {
		depositAmount, _ = s.getConfigFloat("deposit_amount", 1200)
	}

	actualAmount := amount - feeAmount - depositAmount
	if actualAmount < 0 {
		actualAmount = 0
	}

	requestNo := generateOrderNo("WD")
	withdrawReq := &model.WithdrawRequest{
		RequestNo:      requestNo,
		UserID:         userID,
		WithdrawMethod: user.WithdrawMethod.String,
		AccountName:    user.WithdrawAccountName.String,
		AccountNo:      user.WithdrawAccount.String,
		Amount:         amount,
		FeeType:        platformFeeType,
		FeeValue:       feeAmount,
		FeeAmount:      feeAmount,
		DepositAmount:  depositAmount,
		ActualAmount:   actualAmount,
		Status:         "pending",
		CreatedAt:      time.Now(),
	}

	if benefitID != nil {
		withdrawReq.PendingBenefitID = toNullInt64(*benefitID)
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	err = s.withdrawRepo.Create(ctx, tx, withdrawReq)
	if err != nil {
		return nil, fmt.Errorf("创建提现申请失败: %w", err)
	}

	if req.PendingBenefitNo == "" {
		user.Balance -= amount
		user.FrozenBalance += amount
		err = s.userRepo.Update(ctx, tx, user)
		if err != nil {
			return nil, fmt.Errorf("更新用户余额失败: %w", err)
		}

		flowNo := generateOrderNo("TF")
		flow := &model.TransactionFlow{
			FlowNo:         flowNo,
			UserID:         userID,
			Type:           "withdraw",
			Amount:         -amount,
			BalanceBefore:  user.Balance + amount,
			BalanceAfter:   user.Balance,
			RelatedOrderType: toNullString("withdraw"),
			RelatedOrderID:   toNullInt64(int64(withdrawReq.ID)),
			RelatedOrderNo:   toNullString(requestNo),
			Remark:           toNullString("提现申请"),
			Status:           "success",
		}
		err = s.flowRepo.Create(ctx, tx, flow)
		if err != nil {
			return nil, fmt.Errorf("创建流水失败: %w", err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	return &WithdrawApplyResponse{
		RequestNo:    withdrawReq.RequestNo,
		Amount:       withdrawReq.Amount,
		FeeAmount:    withdrawReq.FeeAmount,
		DepositAmount: withdrawReq.DepositAmount,
		ActualAmount: withdrawReq.ActualAmount,
		Status:       withdrawReq.Status,
	}, nil
}

func (s *WithdrawService) ReviewWithdraw(ctx context.Context, adminID uint64, requestNo, action, remark string) error {
	req, err := s.withdrawRepo.GetByRequestNo(ctx, requestNo)
	if err != nil {
		return fmt.Errorf("提现申请不存在: %w", err)
	}

	if req.Status != "pending" {
		return fmt.Errorf("提现申请状态异常")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	switch action {
	case "approved":
		err = s.withdrawRepo.UpdateStatus(ctx, tx, requestNo, "approved", adminID, remark)
		if err != nil {
			return fmt.Errorf("更新状态失败: %w", err)
		}
	case "rejected":
		err = s.withdrawRepo.UpdateStatus(ctx, tx, requestNo, "rejected", adminID, remark)
		if err != nil {
			return fmt.Errorf("更新状态失败: %w", err)
		}

		if req.PendingBenefitID.Int64 == 0 {
			user, err := s.userRepo.GetByID(ctx, req.UserID)
			if err == nil {
				user.Balance += req.Amount
				user.FrozenBalance -= req.Amount
				err = s.userRepo.Update(ctx, tx, user)
				if err != nil {
					return fmt.Errorf("恢复用户余额失败: %w", err)
				}
			}
		}
	case "paid":
		err = s.withdrawRepo.UpdateStatus(ctx, tx, requestNo, "paid", adminID, remark)
		if err != nil {
			return fmt.Errorf("更新状态失败: %w", err)
		}

		if req.PendingBenefitID.Int64 > 0 {
			benefit, err := s.benefitRepo.GetByBenefitNo(ctx, req.PendingBenefitID.String)
			if err == nil {
				benefit.Status = "paid"
				benefit.PaidAt = toNullTime(time.Now())
			}
		}
	default:
		return fmt.Errorf("不支持的操作")
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

func (s *WithdrawService) getConfigFloat(key string, defaultVal float64) (float64, error) {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal, err
	}
	var val float64
	_, err = fmt.Sscanf(config.ConfigValue, "%f", &val)
	if err != nil {
		return defaultVal, err
	}
	return val, nil
}

func (s *WithdrawService) getConfigString(key string, defaultVal string) string {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal
	}
	return config.ConfigValue
}

type WithdrawApplyRequest struct {
	PendingBenefitNo string  `json:"pending_benefit_no"`
	Amount           float64 `json:"amount"`
	WithdrawMethod   string  `json:"withdraw_method"`
	AccountNo        string  `json:"account_no"`
}

type WithdrawApplyResponse struct {
	RequestNo     string  `json:"request_no"`
	Amount        float64 `json:"amount"`
	FeeAmount     float64 `json:"fee_amount"`
	DepositAmount float64 `json:"deposit_amount"`
	ActualAmount  float64 `json:"actual_amount"`
	Status        string  `json:"status"`
}

type CommissionService struct {
	poolRepo     *repository.CommissionPoolRepository
	commissionRepo *repository.CommissionRecordRepository
	userRepo     *repository.UserRepository
	flowRepo     *repository.TransactionFlowRepository
	configRepo   *repository.SystemConfigRepository
}

func NewCommissionService() *CommissionService {
	return &CommissionService{
		poolRepo:       repository.NewCommissionPoolRepository(),
		commissionRepo: repository.NewCommissionRecordRepository(),
		userRepo:       repository.NewUserRepository(),
		flowRepo:       repository.NewTransactionFlowRepository(),
		configRepo:     repository.NewSystemConfigRepository(),
	}
}

func (s *CommissionService) GetPoolOverview(ctx context.Context) (*CommissionPoolOverview, error) {
	pool, err := s.poolRepo.GetDefaultPool(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取资金池信息失败: %w", err)
	}

	return &CommissionPoolOverview{
		PoolID:                pool.ID,
		PoolName:              pool.PoolName,
		Balance:               pool.Balance,
		TotalIn:               pool.TotalIn,
		TotalOut:              pool.TotalOut,
		AllowOverdraft:        pool.AllowOverdraft,
		PendingCommissionAmount: 0,
	}, nil
}

func (s *CommissionService) RechargePool(ctx context.Context, adminID uint64, req *PoolRechargeRequest) (*PoolRechargeResponse, error) {
	pool, err := s.poolRepo.GetDefaultPool(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取资金池信息失败: %w", err)
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	flowNo := generateOrderNo("CPF")
	flow := &model.CommissionPoolFlow{
		FlowNo:          flowNo,
		PoolID:          pool.ID,
		Direction:       "in",
		SourceType:      "manual_recharge",
		Amount:          req.Amount,
		BalanceBefore:   pool.Balance,
		BalanceAfter:    pool.Balance + req.Amount,
		OperatorAdminID: toNullInt64(int64(adminID)),
		VoucherNo:       toNullString(req.VoucherNo),
		VoucherURL:      toNullString(req.VoucherURL),
		Remark:          toNullString(req.Reason),
	}

	err = s.poolRepo.CreateFlow(ctx, tx, flow)
	if err != nil {
		return nil, fmt.Errorf("创建资金池流水失败: %w", err)
	}

	err = s.poolRepo.UpdateBalance(ctx, tx, pool.ID, pool.Balance+req.Amount, pool.TotalIn+req.Amount, pool.TotalOut)
	if err != nil {
		return nil, fmt.Errorf("更新资金池余额失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	return &PoolRechargeResponse{
		FlowNo:         flow.FlowNo,
		BalanceBefore:  flow.BalanceBefore,
		BalanceAfter:   flow.BalanceAfter,
	}, nil
}

func (s *CommissionService) RetryPendingCommissions(ctx context.Context, limit int) (*RetryCommissionResponse, error) {
	records, err := s.commissionRepo.GetPendingCommissions(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("获取待发放佣金失败: %w", err)
	}

	processed := 0
	paid := 0

	for _, record := range records {
		processed++
		err := s.payCommission(ctx, &record)
		if err == nil {
			paid++
		}
	}

	return &RetryCommissionResponse{
		Processed:    processed,
		Paid:         paid,
		StillPending: processed - paid,
	}, nil
}

func (s *CommissionService) payCommission(ctx context.Context, record *model.CommissionRecord) error {
	pool, err := s.poolRepo.GetDefaultPool(ctx)
	if err != nil {
		return fmt.Errorf("获取资金池失败: %w", err)
	}

	if !pool.AllowOverdraft && pool.Balance < record.Amount {
		return fmt.Errorf("资金池余额不足")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	flowNo := generateOrderNo("CPF")
	flow := &model.CommissionPoolFlow{
		FlowNo:        flowNo,
		PoolID:        pool.ID,
		Direction:     "out",
		SourceType:    "commission_payout",
		Amount:        record.Amount,
		BalanceBefore: pool.Balance,
		BalanceAfter:  pool.Balance - record.Amount,
		RelatedUserID: toNullInt64(int64(record.VolunteerUserID)),
		Remark:        toNullString("志愿者佣金发放"),
	}

	err = s.poolRepo.CreateFlow(ctx, tx, flow)
	if err != nil {
		return fmt.Errorf("创建资金池流水失败: %w", err)
	}

	err = s.poolRepo.UpdateBalance(ctx, tx, pool.ID, pool.Balance-record.Amount, pool.TotalIn, pool.TotalOut+record.Amount)
	if err != nil {
		return fmt.Errorf("更新资金池余额失败: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, record.VolunteerUserID)
	if err != nil {
		return fmt.Errorf("获取用户失败: %w", err)
	}

	user.Balance += record.Amount
	err = s.userRepo.UpdateBalance(ctx, tx, user.ID, user.Balance)
	if err != nil {
		return fmt.Errorf("更新用户余额失败: %w", err)
	}

	flowNo2 := generateOrderNo("TF")
	tf := &model.TransactionFlow{
		FlowNo:         flowNo2,
		UserID:         record.VolunteerUserID,
		Type:           "commission",
		Amount:         record.Amount,
		BalanceBefore:  user.Balance - record.Amount,
		BalanceAfter:   user.Balance,
		RelatedOrderType: toNullString("commission"),
		RelatedOrderID:   toNullInt64(int64(record.ID)),
		RelatedOrderNo:   toNullString(record.CommissionNo),
		Remark:           toNullString("志愿者佣金"),
		Status:           "success",
	}
	err = s.flowRepo.Create(ctx, tx, tf)
	if err != nil {
		return fmt.Errorf("创建流水失败: %w", err)
	}

	err = s.commissionRepo.UpdateStatus(ctx, tx, record.CommissionNo, "paid")
	if err != nil {
		return fmt.Errorf("更新佣金状态失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

type CommissionPoolOverview struct {
	PoolID                uint64  `json:"pool_id"`
	PoolName              string  `json:"pool_name"`
	Balance               float64 `json:"balance"`
	TotalIn               float64 `json:"total_in"`
	TotalOut              float64 `json:"total_out"`
	AllowOverdraft        bool    `json:"allow_overdraft"`
	PendingCommissionAmount float64 `json:"pending_commission_amount"`
}

type PoolRechargeRequest struct {
	Amount     float64 `json:"amount"`
	Reason     string  `json:"reason"`
	VoucherNo  string  `json:"voucher_no"`
	VoucherURL string  `json:"voucher_url"`
	Remark     string  `json:"remark"`
}

type PoolRechargeResponse struct {
	FlowNo        string  `json:"flow_no"`
	BalanceBefore float64 `json:"balance_before"`
	BalanceAfter  float64 `json:"balance_after"`
}

type RetryCommissionResponse struct {
	Processed    int `json:"processed"`
	Paid         int `json:"paid"`
	StillPending int `json:"still_pending"`
}

type ConfigService struct {
	configRepo *repository.SystemConfigRepository
}

func NewConfigService() *ConfigService {
	return &ConfigService{
		configRepo: repository.NewSystemConfigRepository(),
	}
}

func (s *ConfigService) GetAllConfigs(ctx context.Context) ([]ConfigItem, error) {
	configs, err := s.configRepo.GetAllConfigs(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取配置失败: %w", err)
	}

	var items []ConfigItem
	for _, c := range configs {
		items = append(items, ConfigItem{
			ConfigKey:   c.ConfigKey,
			ConfigValue: c.ConfigValue,
			ValueType:   c.ValueType,
			Description: c.Description.String,
		})
	}

	return items, nil
}

func (s *ConfigService) UpdateConfig(ctx context.Context, adminID uint64, key, value, reason string) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	oldConfig, err := s.configRepo.GetByKey(ctx, key)
	oldValue := ""
	if err == nil {
		oldValue = oldConfig.ConfigValue
	}

	err = s.configRepo.Update(ctx, tx, key, value, adminID)
	if err != nil {
		return fmt.Errorf("更新配置失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

type ConfigItem struct {
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ValueType   string `json:"value_type"`
	Description string `json:"description"`
}

type RiskService struct {
	userRepo     *repository.UserRepository
	riskRepo     *repository.UserRiskRecordRepository
}

func NewRiskService() *RiskService {
	return &RiskService{
		userRepo: repository.NewUserRepository(),
		riskRepo: repository.NewUserRiskRecordRepository(),
	}
}

func (s *RiskService) ReviewRisk(ctx context.Context, adminID uint64, riskID uint64, action, remark string) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	err = s.riskRepo.UpdateReview(ctx, tx, riskID, action, adminID, remark)
	if err != nil {
		return fmt.Errorf("更新风控记录失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

type DepositTaskService struct {
	taskRepo   *repository.DepositTaskRepository
	stageRepo  *repository.DepositTaskStageRepository
	userRepo   *repository.UserRepository
	poolRepo   *repository.CommissionPoolRepository
	flowRepo   *repository.TransactionFlowRepository
	configRepo *repository.SystemConfigRepository
}

func NewDepositTaskService() *DepositTaskService {
	return &DepositTaskService{
		taskRepo:   repository.NewDepositTaskRepository(),
		stageRepo:  repository.NewDepositTaskStageRepository(),
		userRepo:   repository.NewUserRepository(),
		poolRepo:   repository.NewCommissionPoolRepository(),
		flowRepo:   repository.NewTransactionFlowRepository(),
		configRepo: repository.NewSystemConfigRepository(),
	}
}

func (s *DepositTaskService) GetTaskStatus(ctx context.Context, userID uint64) (*DepositTaskStatusResponse, error) {
	task, err := s.taskRepo.GetByUserID(ctx, userID, "")
	if err != nil {
		return nil, fmt.Errorf("获取押金任务失败: %w", err)
	}

	return &DepositTaskStatusResponse{
		TaskNo:                task.TaskNo,
		TotalDeposit:          task.TotalDeposit,
		RemainingDeposit:      task.RemainingDeposit,
		RequiredInvites:       task.RequiredInvites,
		CompletedInvites:      task.CompletedInvites,
		RefundRequiredInvites: task.RefundRequiredInvites,
		RefundedInvites:       task.RefundedInvites,
		RefundAmountPerInvite: task.RefundAmountPerInvite,
		NextCheckDate:         task.NextCheckDate.Time,
		Deadline:              task.Deadline.Time,
		Status:                task.Status,
	}, nil
}

func (s *DepositTaskService) GetTaskStages(ctx context.Context, taskID uint64) ([]DepositTaskStageResponse, error) {
	stages, err := s.stageRepo.GetByTaskID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("获取任务阶段失败: %w", err)
	}

	var responses []DepositTaskStageResponse
	for _, stage := range stages {
		responses = append(responses, DepositTaskStageResponse{
			StageNo:          stage.StageNo,
			PeriodStart:      stage.PeriodStart,
			PeriodEnd:        stage.PeriodEnd,
			RequiredInvites:  stage.RequiredInvites,
			CompletedInvites: stage.CompletedInvites,
			DeductedAmount:   stage.DeductedAmount,
			Status:           stage.Status,
		})
	}

	return responses, nil
}

func (s *DepositTaskService) CheckStages(ctx context.Context, taskID uint64) (*CheckStagesResponse, error) {
	task, err := s.taskRepo.GetByTaskNo(ctx, fmt.Sprintf("DT%d", taskID))
	if err != nil {
		return nil, fmt.Errorf("获取任务失败: %w", err)
	}

	deductedAmount := 0.0

	stagePeriodDays, _ := s.getConfigInt("deposit_task_stage_period_days", 30)
	stageRequiredInvites, _ := s.getConfigInt("deposit_task_stage_required_invites", 2)
	stageDeductAmount, _ := s.getConfigFloat("deposit_task_stage_deduct_amount", 300)

	stages, err := s.stageRepo.GetByTaskID(ctx, task.ID)
	if err != nil {
		return nil, fmt.Errorf("获取任务阶段失败: %w", err)
	}

	for _, stage := range stages {
		if stage.Status == "pending" && time.Now().After(stage.PeriodEnd) {
			if stage.CompletedInvites < stage.RequiredInvites {
				stage.DeductedAmount = stageDeductAmount
				stage.Status = "deducted"
				deductedAmount += stageDeductAmount

				tx, err := database.DB.Begin()
				if err != nil {
					return nil, fmt.Errorf("开始事务失败: %w", err)
				}

				err = s.stageRepo.Update(ctx, tx, &stage)
				if err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("更新阶段失败: %w", err)
				}

				err = tx.Commit()
				if err != nil {
					return nil, fmt.Errorf("提交事务失败: %w", err)
				}
			} else {
				stage.Status = "completed"
				tx, _ := database.DB.Begin()
				s.stageRepo.Update(ctx, tx, &stage)
				tx.Commit()
			}
		}
	}

	return &CheckStagesResponse{
		Checked:        true,
		DeductedAmount: deductedAmount,
	}, nil
}

func (s *DepositTaskService) getConfigInt(key string, defaultVal int) (int, error) {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal, err
	}
	var val int
	_, err = fmt.Sscanf(config.ConfigValue, "%d", &val)
	if err != nil {
		return defaultVal, err
	}
	return val, nil
}

func (s *DepositTaskService) getConfigFloat(key string, defaultVal float64) (float64, error) {
	config, err := s.configRepo.GetByKey(context.Background(), key)
	if err != nil {
		return defaultVal, err
	}
	var val float64
	_, err = fmt.Sscanf(config.ConfigValue, "%f", &val)
	if err != nil {
		return defaultVal, err
	}
	return val, nil
}

type DepositTaskStatusResponse struct {
	TaskNo                string    `json:"task_no"`
	TotalDeposit          float64   `json:"total_deposit"`
	RemainingDeposit      float64   `json:"remaining_deposit"`
	RequiredInvites       int       `json:"required_invites"`
	CompletedInvites      int       `json:"completed_invites"`
	RefundRequiredInvites int       `json:"refund_required_invites"`
	RefundedInvites       int       `json:"refunded_invites"`
	RefundAmountPerInvite float64   `json:"refund_amount_per_invite"`
	NextCheckDate         time.Time `json:"next_check_date"`
	Deadline              time.Time `json:"deadline"`
	Status                string    `json:"status"`
}

type DepositTaskStageResponse struct {
	StageNo          int       `json:"stage_no"`
	PeriodStart      time.Time `json:"period_start"`
	PeriodEnd        time.Time `json:"period_end"`
	RequiredInvites  int       `json:"required_invites"`
	CompletedInvites int       `json:"completed_invites"`
	DeductedAmount   float64   `json:"deducted_amount"`
	Status           string    `json:"status"`
}

type CheckStagesResponse struct {
	Checked        bool    `json:"checked"`
	DeductedAmount float64 `json:"deducted_amount"`
}

type InheritanceService struct {
	queueRepo    *repository.InheritanceQueueRepository
	positionRepo *repository.PositionRepository
	userRepo     *repository.UserRepository
}

func NewInheritanceService() *InheritanceService {
	return &InheritanceService{
		queueRepo:    repository.NewInheritanceQueueRepository(),
		positionRepo: repository.NewPositionRepository(),
		userRepo:     repository.NewUserRepository(),
	}
}

func (s *InheritanceService) ProcessInheritance(ctx context.Context, positionID uint64, reason string) (*InheritanceResponse, error) {
	position, err := s.positionRepo.GetByID(ctx, positionID)
	if err != nil {
		return nil, fmt.Errorf("获取位置失败: %w", err)
	}

	children, err := s.positionRepo.GetChildren(ctx, positionID)
	if err != nil {
		return nil, fmt.Errorf("获取下级位置失败: %w", err)
	}

	var bestCandidate *model.Position
	for _, child := range children {
		if child.Status != "active" {
			continue
		}
		if bestCandidate == nil || child.CurrentTeamSize > bestCandidate.CurrentTeamSize {
			bestCandidate = &child
		}
	}

	if bestCandidate != nil {
		tx, err := database.DB.Begin()
		if err != nil {
			return nil, fmt.Errorf("开始事务失败: %w", err)
		}
		defer tx.Rollback()

		bestCandidate.ParentPositionID = position.ParentPositionID
		err = s.positionRepo.Update(ctx, tx, bestCandidate)
		if err != nil {
			return nil, fmt.Errorf("更新继承者位置失败: %w", err)
		}

		err = tx.Commit()
		if err != nil {
			return nil, fmt.Errorf("提交事务失败: %w", err)
		}

		return &InheritanceResponse{
			Handled:       true,
			Result:        "inherited",
			NewPositionID: bestCandidate.ID,
		}, nil
	}

	return &InheritanceResponse{
		Handled: true,
		Result:  "queued",
	}, nil
}

func (s *InheritanceService) AssignQueuePosition(ctx context.Context, adminID uint64, queueID, userID uint64, remark string) (*AssignQueueResponse, error) {
	queue, err := s.queueRepo.GetByID(ctx, queueID)
	if err != nil {
		return nil, fmt.Errorf("获取队列记录失败: %w", err)
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	queue.AssignedUserID = toNullInt64(int64(userID))
	queue.Status = "assigned"
	queue.AssignedAt = toNullTime(time.Now())
	err = s.queueRepo.Update(ctx, tx, queue)
	if err != nil {
		return nil, fmt.Errorf("更新队列记录失败: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	return &AssignQueueResponse{
		Assigned:   true,
		PositionID: queue.OriginalPositionID,
	}, nil
}

type InheritanceResponse struct {
	Handled       bool   `json:"handled"`
	Result        string `json:"result"`
	NewPositionID uint64 `json:"new_position_id"`
}

type AssignQueueResponse struct {
	Assigned   bool   `json:"assigned"`
	PositionID uint64 `json:"position_id"`
}
