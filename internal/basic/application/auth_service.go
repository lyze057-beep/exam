package application

import (
	"context"
	"crypto/md5"
	"fmt"
	"regexp"
	"time"
)

// User 用户信息
type User struct {
	ID          int64      `json:"id"`
	PhoneNumber string     `json:"phone_number"`
	Password    string     `json:"password,omitempty"` // 不返回给客户端
	NickName    string     `json:"nick_name"`
	Avatar      string     `json:"avatar"`
	UserType    string     `json:"user_type"` // passenger, driver
	Status      string     `json:"status"`    // active, frozen, banned
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

// SMSVerifyCode 短信验证码
type SMSVerifyCode struct {
	ID          int64      `json:"id"`
	PhoneNumber string     `json:"phone_number"`
	Code        string     `json:"code"`
	Purpose     string     `json:"purpose"` // register, login, reset_password
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	ExpiresAt   time.Time  `json:"expires_at"`
	IsUsed      bool       `json:"is_used"`
	UsedAt      *time.Time `json:"used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Session 用户会话
type Session struct {
	ID         string    `json:"id"`
	UserID     int64     `json:"user_id"`
	Token      string    `json:"token"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
}

// UserRepository 用户仓储接口
type UserRepository interface {
	SaveUser(ctx context.Context, user *User) error
	GetUserByID(ctx context.Context, userID int64) (*User, error)
	GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, userID int64) error
}

// SMSCodeRepository 短信码仓储接口
type SMSCodeRepository interface {
	SaveCode(ctx context.Context, code *SMSVerifyCode) error
	GetLatestCode(ctx context.Context, phoneNumber string, purpose string) (*SMSVerifyCode, error)
	UpdateCode(ctx context.Context, code *SMSVerifyCode) error
	DeleteExpiredCodes(ctx context.Context) error
}

// SessionRepository 会话仓储接口
type SessionRepository interface {
	SaveSession(ctx context.Context, session *Session) error
	GetSession(ctx context.Context, token string) (*Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteExpiredSessions(ctx context.Context) error
}

// SMSProvider 短信服务提供商接口
type SMSProvider interface {
	SendSMS(ctx context.Context, phoneNumber string, code string) (success bool, err error)
}

// AuthService 认证服务
type AuthService struct {
	userRepo    UserRepository
	codeRepo    SMSCodeRepository
	sessionRepo SessionRepository
	smsProvider SMSProvider
}

// NewAuthService 创建认证服务
func NewAuthService(
	userRepo UserRepository,
	codeRepo SMSCodeRepository,
	sessionRepo SessionRepository,
	smsProvider SMSProvider,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		codeRepo:    codeRepo,
		sessionRepo: sessionRepo,
		smsProvider: smsProvider,
	}
}

// SendSMSCode 发送短信验证码
func (as *AuthService) SendSMSCode(ctx context.Context, phoneNumber string, purpose string) error {
	// 验证手机号格式
	if !isValidPhoneNumber(phoneNumber) {
		return &ValidationError{Field: "phone_number", Message: "invalid phone number format"}
	}

	// 检查是否在 1 分钟内重复发送
	lastCode, err := as.codeRepo.GetLatestCode(ctx, phoneNumber, purpose)
	if err == nil && lastCode != nil && time.Since(lastCode.CreatedAt) < 1*time.Minute {
		return &BusinessError{Code: 400, Message: "SMS code already sent, please try again after 1 minute"}
	}

	// 生成 6 位随机验证码
	code := generateVerifyCode(6)

	// 发送短信
	success, err := as.smsProvider.SendSMS(ctx, phoneNumber, code)
	if !success || err != nil {
		return &ServiceError{Service: "sms", Message: "failed to send SMS"}
	}

	// 保存验证码到数据库
	verifyCode := &SMSVerifyCode{
		PhoneNumber: phoneNumber,
		Code:        code,
		Purpose:     purpose,
		Attempts:    0,
		MaxAttempts: 5,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
		IsUsed:      false,
		CreatedAt:   time.Now(),
	}

	return as.codeRepo.SaveCode(ctx, verifyCode)
}

// VerifyCode 验证短信码
func (as *AuthService) VerifyCode(ctx context.Context, phoneNumber string, code string, purpose string) error {
	// 获取最新的验证码
	verifyCode, err := as.codeRepo.GetLatestCode(ctx, phoneNumber, purpose)
	if err != nil {
		return &NotFoundError{Message: "verification code not found"}
	}

	if verifyCode == nil {
		return &NotFoundError{Message: "verification code not found"}
	}

	// 检查是否过期
	if time.Now().After(verifyCode.ExpiresAt) {
		return &BusinessError{Code: 400, Message: "verification code expired"}
	}

	// 检查是否已使用
	if verifyCode.IsUsed {
		return &BusinessError{Code: 400, Message: "verification code already used"}
	}

	// 检查尝试次数
	if verifyCode.Attempts >= verifyCode.MaxAttempts {
		return &BusinessError{Code: 400, Message: "too many verification attempts"}
	}

	// 验证码对比
	if verifyCode.Code != code {
		verifyCode.Attempts++
		_ = as.codeRepo.UpdateCode(ctx, verifyCode)
		return &BusinessError{Code: 400, Message: "invalid verification code"}
	}

	// 标记为已使用
	now := time.Now()
	verifyCode.IsUsed = true
	verifyCode.UsedAt = &now
	return as.codeRepo.UpdateCode(ctx, verifyCode)
}

// Register 用户注册
func (as *AuthService) Register(ctx context.Context, phoneNumber string, code string, password string, userType string) (*User, error) {
	// 验证手机号
	if !isValidPhoneNumber(phoneNumber) {
		return nil, &ValidationError{Field: "phone_number", Message: "invalid phone number format"}
	}

	// 验证密码强度
	if !isValidPassword(password) {
		return nil, &ValidationError{Field: "password", Message: "password must be at least 6 characters"}
	}

	// 验证验证码
	if err := as.VerifyCode(ctx, phoneNumber, code, "register"); err != nil {
		return nil, err
	}

	// 检查用户是否已存在
	existingUser, _ := as.userRepo.GetUserByPhoneNumber(ctx, phoneNumber)
	if existingUser != nil {
		return nil, &BusinessError{Code: 400, Message: "user already exists"}
	}

	// 创建新用户
	now := time.Now()
	user := &User{
		PhoneNumber: phoneNumber,
		Password:    hashPassword(password),
		UserType:    userType,
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := as.userRepo.SaveUser(ctx, user); err != nil {
		return nil, err
	}

	// 清理验证码（从数据库删除）
	_ = as.codeRepo.DeleteExpiredCodes(ctx)

	return user, nil
}

// Login 用户登录
func (as *AuthService) Login(ctx context.Context, phoneNumber string, password string) (*Session, *User, error) {
	// 验证手机号
	if !isValidPhoneNumber(phoneNumber) {
		return nil, nil, &ValidationError{Field: "phone_number", Message: "invalid phone number format"}
	}

	// 获取用户
	user, err := as.userRepo.GetUserByPhoneNumber(ctx, phoneNumber)
	if err != nil || user == nil {
		return nil, nil, &NotFoundError{Message: "user not found"}
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, nil, &BusinessError{Code: 403, Message: "user account is " + user.Status}
	}

	// 验证密码
	if !verifyPassword(user.Password, password) {
		return nil, nil, &BusinessError{Code: 400, Message: "invalid password"}
	}

	// 生成 session token
	token := generateToken()
	session := &Session{
		ID:         fmt.Sprintf("session:%d:%d", user.ID, time.Now().Unix()),
		UserID:     user.ID,
		Token:      token,
		ExpiresAt:  time.Now().Add(30 * 24 * time.Hour), // 30 天过期
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
	}

	if err := as.sessionRepo.SaveSession(ctx, session); err != nil {
		return nil, nil, err
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	_ = as.userRepo.UpdateUser(ctx, user)

	return session, user, nil
}

// LoginWithSMSCode 短信验证码登录
func (as *AuthService) LoginWithSMSCode(ctx context.Context, phoneNumber string, code string) (*Session, *User, error) {
	// 验证手机号
	if !isValidPhoneNumber(phoneNumber) {
		return nil, nil, &ValidationError{Field: "phone_number", Message: "invalid phone number format"}
	}

	// 验证验证码
	if err := as.VerifyCode(ctx, phoneNumber, code, "login"); err != nil {
		return nil, nil, err
	}

	// 获取或创建用户
	user, _ := as.userRepo.GetUserByPhoneNumber(ctx, phoneNumber)
	if user == nil {
		// 自动注册
		now := time.Now()
		user = &User{
			PhoneNumber: phoneNumber,
			UserType:    "passenger",
			Status:      "active",
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := as.userRepo.SaveUser(ctx, user); err != nil {
			return nil, nil, err
		}
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, nil, &BusinessError{Code: 403, Message: "user account is " + user.Status}
	}

	// 生成 session token
	token := generateToken()
	session := &Session{
		ID:         fmt.Sprintf("session:%d:%d", user.ID, time.Now().Unix()),
		UserID:     user.ID,
		Token:      token,
		ExpiresAt:  time.Now().Add(30 * 24 * time.Hour),
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
	}

	if err := as.sessionRepo.SaveSession(ctx, session); err != nil {
		return nil, nil, err
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	_ = as.userRepo.UpdateUser(ctx, user)

	return session, user, nil
}

// Logout 用户登出
func (as *AuthService) Logout(ctx context.Context, token string) error {
	return as.sessionRepo.DeleteSession(ctx, token)
}

// VerifyToken 验证 token
func (as *AuthService) VerifyToken(ctx context.Context, token string) (*Session, *User, error) {
	session, err := as.sessionRepo.GetSession(ctx, token)
	if err != nil {
		return nil, nil, &NotFoundError{Message: "session not found"}
	}

	if session == nil {
		return nil, nil, &NotFoundError{Message: "session not found"}
	}

	// 检查是否过期
	if time.Now().After(session.ExpiresAt) {
		_ = as.sessionRepo.DeleteSession(ctx, token)
		return nil, nil, &BusinessError{Code: 401, Message: "session expired"}
	}

	// 获取用户信息
	user, err := as.userRepo.GetUserByID(ctx, session.UserID)
	if err != nil {
		return nil, nil, err
	}

	return session, user, nil
}

// 工具函数

// isValidPhoneNumber 验证手机号格式
func isValidPhoneNumber(phone string) bool {
	pattern := `^1[3-9]\d{9}$`
	match, _ := regexp.MatchString(pattern, phone)
	return match
}

// isValidPassword 验证密码强度
func isValidPassword(password string) bool {
	return len(password) >= 6
}

// hashPassword 密码哈希
func hashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return fmt.Sprintf("%x", hash)
}

// verifyPassword 验证密码
func verifyPassword(hash string, password string) bool {
	return hash == hashPassword(password)
}

// generateVerifyCode 生成验证码
func generateVerifyCode(length int) string {
	const digits = "0123456789"
	code := ""
	for i := 0; i < length; i++ {
		code += string(digits[time.Now().UnixNano()%10])
	}
	return code
}

// generateToken 生成 token
func generateToken() string {
	hash := md5.Sum([]byte(fmt.Sprintf("%d%s", time.Now().UnixNano(), "secret")))
	return fmt.Sprintf("%x", hash)
}

// ServiceError 服务错误
type ServiceError struct {
	Service string
	Message string
}

func (e *ServiceError) Error() string {
	return fmt.Sprintf("service error: %s - %s", e.Service, e.Message)
}
