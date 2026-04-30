package service

import (
	"cc-platform/internal/model"
	"cc-platform/internal/repository"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo     *repository.UserRepository
	adminRepo    *repository.AdminUserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo:  repository.NewUserRepository(),
		adminRepo: repository.NewAdminUserRepository(),
	}
}

func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	exists, err := s.userRepo.CheckPhoneExists(ctx, req.Phone)
	if err != nil {
		return nil, fmt.Errorf("检查手机号失败: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("手机号已被注册")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	user := &model.User{
		Username:          req.Username,
		PasswordHash:      string(hashedPassword),
		Phone:             req.Phone,
		PhoneVerified:     false,
		Role:              "volunteer",
		Level:             0,
		Balance:           0,
		FrozenBalance:     0,
		DepositTotal:      0,
		DepositAvailable:  0,
		PendingBenefitTotal: 0,
		DeviceFingerprint: toNullString(req.DeviceFingerprint),
		RegisterIP:        toNullString(req.IP),
		LastLoginIP:       toNullString(req.IP),
		Status:            "active",
		RiskLevel:         "normal",
		RegisteredAt:      time.Now(),
	}

	if req.InviteCode != "" {
		inviter, err := s.getUserByInviteCode(ctx, req.InviteCode)
		if err != nil {
			return nil, fmt.Errorf("邀请码无效: %w", err)
		}
		user.InviterUserID = toNullInt64(int64(inviter.ID))
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	token, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	return &AuthResponse{
		UserID:    user.ID,
		Token:     token,
		Role:      user.Role,
		RiskLevel: user.RiskLevel,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	if user.Status != "active" {
		return nil, fmt.Errorf("账号状态异常: %s", user.Status)
	}

	token, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	return &LoginResponse{
		Token: token,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
			Level:    user.Level,
			Status:   user.Status,
		},
	}, nil
}

func (s *AuthService) AdminLogin(ctx context.Context, req *AdminLoginRequest) (*AdminLoginResponse, error) {
	admin, err := s.adminRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	if admin.Status != "active" {
		return nil, fmt.Errorf("账号已禁用")
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	token, err := s.generateToken(admin.ID, admin.Role)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	s.adminRepo.UpdateLastLogin(ctx, admin.ID, req.IP)

	return &AdminLoginResponse{
		Token: token,
		Admin: AdminInfo{
			ID:       admin.ID,
			Username: admin.Username,
			Role:     admin.Role,
		},
	}, nil
}

func (s *AuthService) generateToken(userID uint64, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte("your-jwt-secret-key-change-in-production"))
}

func (s *AuthService) getUserByInviteCode(ctx context.Context, code string) (*model.User, error) {
	return nil, fmt.Errorf("邀请码功能待实现")
}

type RegisterRequest struct {
	Username          string `json:"username"`
	Password          string `json:"password"`
	Phone             string `json:"phone"`
	InviteCode        string `json:"invite_code"`
	DeviceFingerprint string `json:"device_fingerprint"`
	IP                string `json:"ip"`
	SMSCode           string `json:"sms_code"`
}

type AuthResponse struct {
	UserID    uint64 `json:"user_id"`
	Token     string `json:"token"`
	Role      string `json:"role"`
	RiskLevel string `json:"risk_level"`
}

type LoginRequest struct {
	Username          string `json:"username"`
	Password          string `json:"password"`
	DeviceFingerprint string `json:"device_fingerprint"`
	IP                string `json:"ip"`
}

type LoginResponse struct {
	Token string   `json:"token"`
	User  UserInfo `json:"user"`
}

type UserInfo struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Level    int    `json:"level"`
	Status   string `json:"status"`
}

type AdminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	IP       string `json:"ip"`
}

type AdminLoginResponse struct {
	Token string    `json:"token"`
	Admin AdminInfo `json:"admin"`
}

type AdminInfo struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func toNullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func toNullInt64(i int64) interface{} {
	return i
}

func generateOrderNo(prefix string) string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%s%s%s", prefix, time.Now().Format("20060102150405"), hex.EncodeToString(b)[:8])
}

func generateRandomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func generateUniqueNumber(prefix string) string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%s%s%06d", prefix, time.Now().Format("20060102"), n.Int64())
}
