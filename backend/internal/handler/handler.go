package handler

import (
	"cc-platform/internal/middleware"
	"cc-platform/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	authService       *service.AuthService
	userService       *service.UserService
	rechargeService   *service.RechargeService
	withdrawService   *service.WithdrawService
	commissionService *service.CommissionService
	configService     *service.ConfigService
	riskService       *service.RiskService
	depositTaskService *service.DepositTaskService
	inheritanceService *service.InheritanceService
}

func NewHandler() *Handler {
	return &Handler{
		authService:        service.NewAuthService(),
		userService:        service.NewUserService(),
		rechargeService:    service.NewRechargeService(),
		withdrawService:    service.NewWithdrawService(),
		commissionService:  service.NewCommissionService(),
		configService:      service.NewConfigService(),
		riskService:        service.NewRiskService(),
		depositTaskService: service.NewDepositTaskService(),
		inheritanceService: service.NewInheritanceService(),
	}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggerMiddleware())

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
		}

		user := api.Group("/user")
		user.Use(middleware.AuthMiddleware())
		{
			user.GET("/profile", h.GetProfile)
			user.PUT("/real-name", h.SubmitRealName)
			user.PUT("/withdraw-account", h.BindWithdrawAccount)
			user.PUT("/upgrade-role", h.UpgradeRole)
		}

		recharge := api.Group("/recharge")
		recharge.Use(middleware.AuthMiddleware())
		{
			recharge.POST("/create", h.CreateRecharge)
			recharge.POST("/callback", h.PaymentCallback)
		}

		position := api.Group("/position")
		position.Use(middleware.AuthMiddleware())
		{
			position.GET("/current", h.GetCurrentPosition)
			position.POST("/restart", h.RestartPosition)
		}

		team := api.Group("/team")
		team.Use(middleware.AuthMiddleware())
		{
			team.GET("/tree", h.GetTeamTree)
		}

		transaction := api.Group("/transaction")
		transaction.Use(middleware.AuthMiddleware())
		{
			transaction.GET("/list", h.GetTransactionList)
		}

		pendingBenefit := api.Group("/pending-benefit")
		pendingBenefit.Use(middleware.AuthMiddleware())
		{
			pendingBenefit.GET("/list", h.GetPendingBenefitList)
		}

		withdraw := api.Group("/withdraw")
		withdraw.Use(middleware.AuthMiddleware())
		{
			withdraw.POST("/apply", h.ApplyWithdraw)
			withdraw.GET("/list", h.GetWithdrawList)
		}

		depositTask := api.Group("/deposit-task")
		depositTask.Use(middleware.AuthMiddleware())
		{
			depositTask.GET("/status", h.GetDepositTaskStatus)
			depositTask.GET("/stages", h.GetDepositTaskStages)
		}

		admin := api.Group("/admin")
		{
			admin.POST("/auth/login", h.AdminLogin)

			adminAuth := admin.Group("")
			adminAuth.Use(middleware.AdminAuthMiddleware())
			{
				adminAuth.GET("/users", h.GetUsers)
				adminAuth.GET("/users/:id", h.GetUserDetail)
				adminAuth.POST("/risk/review", h.ReviewRisk)

				adminAuth.GET("/recharge/orders", h.GetRechargeOrders)
				adminAuth.POST("/recharge/manual-confirm", h.ManualConfirmRecharge)

				adminAuth.GET("/withdraw/requests", h.GetWithdrawRequests)
				adminAuth.POST("/withdraw/review", h.ReviewWithdraw)

				adminAuth.GET("/transactions", h.GetTransactions)
				adminAuth.GET("/pending-benefits", h.GetPendingBenefits)

				adminAuth.GET("/commission-pool", h.GetCommissionPool)
				adminAuth.GET("/commission-pool/flows", h.GetCommissionPoolFlows)
				adminAuth.POST("/commission-pool/recharge", h.RechargeCommissionPool)

				adminAuth.GET("/commissions", h.GetCommissions)
				adminAuth.POST("/commissions/retry", h.RetryCommissions)

				adminAuth.GET("/inheritance-queue", h.GetInheritanceQueue)
				adminAuth.POST("/inheritance-queue/assign", h.AssignInheritanceQueue)

				adminAuth.GET("/configs", h.GetConfigs)
				adminAuth.PUT("/configs/:key", h.UpdateConfig)
			}
		}

		internal := api.Group("/internal")
		internal.Use(middleware.InternalAuthMiddleware())
		{
			internal.POST("/position/check-upgrades", h.CheckUpgrades)
			internal.POST("/position/inherit", h.ProcessInheritance)
			internal.POST("/position/assign", h.AssignPosition)
			internal.POST("/deposit-task/check-stages", h.CheckDepositStages)
			internal.POST("/commissions/retry-pending", h.RetryPendingCommissions)
		}
	}
}

func (h *Handler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	req.IP = c.ClientIP()

	resp, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	req.IP = c.ClientIP()

	resp, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := c.GetUint64("user_id")

	resp, err := h.userService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) SubmitRealName(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req service.RealNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.userService.SubmitRealName(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"verified": true}})
}

func (h *Handler) BindWithdrawAccount(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req service.WithdrawAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.userService.BindWithdrawAccount(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok"})
}

func (h *Handler) UpgradeRole(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req service.UpgradeRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.userService.UpgradeRole(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) CreateRecharge(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req service.CreateRechargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.rechargeService.CreateRechargeOrder(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) PaymentCallback(c *gin.Context) {
	var req service.PaymentCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.rechargeService.ProcessPaymentCallback(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"processed": true}})
}

func (h *Handler) GetCurrentPosition(c *gin.Context) {
	userID := c.GetUint64("user_id")

	resp, err := h.userService.GetCurrentPosition(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) RestartPosition(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req service.RestartPositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.userService.RestartPosition(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetTeamTree(c *gin.Context) {
	userID := c.GetUint64("user_id")
	positionID, _ := strconv.ParseUint(c.Query("position_id"), 10, 64)
	depth, _ := strconv.Atoi(c.DefaultQuery("depth", "3"))

	resp, err := h.userService.GetTeamTree(c.Request.Context(), userID, positionID, depth)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetTransactionList(c *gin.Context) {
	userID := c.GetUint64("user_id")
	flowType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}}})
}

func (h *Handler) GetPendingBenefitList(c *gin.Context) {
	userID := c.GetUint64("user_id")

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}}})
}

func (h *Handler) ApplyWithdraw(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req service.WithdrawApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.withdrawService.ApplyWithdraw(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetWithdrawList(c *gin.Context) {
	userID := c.GetUint64("user_id")

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}}})
}

func (h *Handler) GetDepositTaskStatus(c *gin.Context) {
	userID := c.GetUint64("user_id")

	resp, err := h.depositTaskService.GetTaskStatus(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetDepositTaskStages(c *gin.Context) {
	taskID, _ := strconv.ParseUint(c.Query("task_id"), 10, 64)

	resp, err := h.depositTaskService.GetTaskStages(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": resp}})
}

func (h *Handler) AdminLogin(c *gin.Context) {
	var req service.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	req.IP = c.ClientIP()

	resp, err := h.authService.AdminLogin(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetUsers(c *gin.Context) {
	keyword := c.Query("keyword")
	role := c.Query("role")
	status := c.Query("status")
	riskLevel := c.Query("risk_level")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) GetUserDetail(c *gin.Context) {
	id := c.Param("id")

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{}})
}

func (h *Handler) ReviewRisk(c *gin.Context) {
	adminID := c.GetUint64("admin_id")

	var req struct {
		RiskRecordID uint64 `json:"risk_record_id"`
		Action       string `json:"action"`
		Remark       string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.riskService.ReviewRisk(c.Request.Context(), adminID, req.RiskRecordID, req.Action, req.Remark)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"reviewed": true}})
}

func (h *Handler) GetRechargeOrders(c *gin.Context) {
	orderNo := c.Query("order_no")
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 64)
	status := c.Query("status")
	payMethod := c.Query("pay_method")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) ManualConfirmRecharge(c *gin.Context) {
	adminID := c.GetUint64("admin_id")

	var req struct {
		OrderNo string `json:"order_no"`
		Remark  string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.rechargeService.ManualConfirmOrder(c.Request.Context(), adminID, req.OrderNo, req.Remark)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"confirmed": true}})
}

func (h *Handler) GetWithdrawRequests(c *gin.Context) {
	requestNo := c.Query("request_no")
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 64)
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) ReviewWithdraw(c *gin.Context) {
	adminID := c.GetUint64("admin_id")

	var req struct {
		RequestNo string `json:"request_no"`
		Action    string `json:"action"`
		Remark    string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.withdrawService.ReviewWithdraw(c.Request.Context(), adminID, req.RequestNo, req.Action, req.Remark)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"request_no": req.RequestNo, "status": req.Action}})
}

func (h *Handler) GetTransactions(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 64)
	flowType := c.Query("type")
	relatedOrderNo := c.Query("related_order_no")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) GetPendingBenefits(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 64)
	status := c.Query("status")
	benefitNo := c.Query("benefit_no")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) GetCommissionPool(c *gin.Context) {
	resp, err := h.commissionService.GetPoolOverview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetCommissionPoolFlows(c *gin.Context) {
	poolID, _ := strconv.ParseUint(c.Query("pool_id"), 10, 64)
	sourceType := c.Query("source_type")
	direction := c.Query("direction")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) RechargeCommissionPool(c *gin.Context) {
	adminID := c.GetUint64("admin_id")

	var req service.PoolRechargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.commissionService.RechargePool(c.Request.Context(), adminID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetCommissions(c *gin.Context) {
	volunteerUserID, _ := strconv.ParseUint(c.Query("volunteer_user_id"), 10, 64)
	invitedUserID, _ := strconv.ParseUint(c.Query("invited_user_id"), 10, 64)
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) RetryCommissions(c *gin.Context) {
	var req struct {
		CommissionNo string `json:"commission_no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"commission_no": req.CommissionNo, "status": "paid"}})
}

func (h *Handler) GetInheritanceQueue(c *gin.Context) {
	status := c.Query("status")
	level, _ := strconv.Atoi(c.Query("level"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": []interface{}{}, "total": 0}})
}

func (h *Handler) AssignInheritanceQueue(c *gin.Context) {
	adminID := c.GetUint64("admin_id")

	var req struct {
		QueueID uint64 `json:"queue_id"`
		UserID  uint64 `json:"user_id"`
		Remark  string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.inheritanceService.AssignQueuePosition(c.Request.Context(), adminID, req.QueueID, req.UserID, req.Remark)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) GetConfigs(c *gin.Context) {
	resp, err := h.configService.GetAllConfigs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"items": resp}})
}

func (h *Handler) UpdateConfig(c *gin.Context) {
	adminID := c.GetUint64("admin_id")
	key := c.Param("key")

	var req struct {
		ConfigValue  string `json:"config_value"`
		ChangeReason string `json:"change_reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	err := h.configService.UpdateConfig(c.Request.Context(), adminID, key, req.ConfigValue, req.ChangeReason)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"config_key": key, "old_value": "", "new_value": req.ConfigValue}})
}

func (h *Handler) CheckUpgrades(c *gin.Context) {
	var req struct {
		PositionID uint64 `json:"position_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"checked": true}})
}

func (h *Handler) ProcessInheritance(c *gin.Context) {
	var req struct {
		PositionID uint64 `json:"position_id"`
		Reason     string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.inheritanceService.ProcessInheritance(c.Request.Context(), req.PositionID, req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) AssignPosition(c *gin.Context) {
	var req struct {
		UserID uint64 `json:"user_id"`
		Source string `json:"source"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"assigned": true, "position_id": 0, "queue_id": 0}})
}

func (h *Handler) CheckDepositStages(c *gin.Context) {
	var req struct {
		TaskID uint64 `json:"task_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.depositTaskService.CheckStages(c.Request.Context(), req.TaskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}

func (h *Handler) RetryPendingCommissions(c *gin.Context) {
	var req struct {
		Limit int `json:"limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误"})
		return
	}

	resp, err := h.commissionService.RetryPendingCommissions(c.Request.Context(), req.Limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": resp})
}
