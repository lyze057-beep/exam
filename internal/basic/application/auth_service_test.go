package application

import (
	"context"
	"testing"
	"time"
)

// MockUserRepository Mock 用户仓储
type MockUserRepository struct {
	users map[int64]*User
	idSeq int64
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[int64]*User),
		idSeq: 1,
	}
}

func (m *MockUserRepository) SaveUser(ctx context.Context, user *User) error {
	m.idSeq++
	user.ID = m.idSeq
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) GetUserByID(ctx context.Context, userID int64) (*User, error) {
	return m.users[userID], nil
}

func (m *MockUserRepository) GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*User, error) {
	for _, user := range m.users {
		if user.PhoneNumber == phoneNumber {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) UpdateUser(ctx context.Context, user *User) error {
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) DeleteUser(ctx context.Context, userID int64) error {
	delete(m.users, userID)
	return nil
}

// MockSMSCodeRepository Mock 短信码仓储
type MockSMSCodeRepository struct {
	codes []*SMSVerifyCode
}

func NewMockSMSCodeRepository() *MockSMSCodeRepository {
	return &MockSMSCodeRepository{
		codes: make([]*SMSVerifyCode, 0),
	}
}

func (m *MockSMSCodeRepository) SaveCode(ctx context.Context, code *SMSVerifyCode) error {
	code.ID = int64(len(m.codes)) + 1
	m.codes = append(m.codes, code)
	return nil
}

func (m *MockSMSCodeRepository) GetLatestCode(ctx context.Context, phoneNumber string, purpose string) (*SMSVerifyCode, error) {
	var latest *SMSVerifyCode
	for _, code := range m.codes {
		if code.PhoneNumber == phoneNumber && code.Purpose == purpose {
			if latest == nil || code.CreatedAt.After(latest.CreatedAt) {
				latest = code
			}
		}
	}
	return latest, nil
}

func (m *MockSMSCodeRepository) UpdateCode(ctx context.Context, code *SMSVerifyCode) error {
	for i, c := range m.codes {
		if c.ID == code.ID {
			m.codes[i] = code
		}
	}
	return nil
}

func (m *MockSMSCodeRepository) DeleteExpiredCodes(ctx context.Context) error {
	var filtered []*SMSVerifyCode
	for _, code := range m.codes {
		if time.Now().Before(code.ExpiresAt) && !code.IsUsed {
			filtered = append(filtered, code)
		}
	}
	m.codes = filtered
	return nil
}

// MockSessionRepository Mock 会话仓储
type MockSessionRepository struct {
	sessions map[string]*Session
}

func NewMockSessionRepository() *MockSessionRepository {
	return &MockSessionRepository{
		sessions: make(map[string]*Session),
	}
}

func (m *MockSessionRepository) SaveSession(ctx context.Context, session *Session) error {
	m.sessions[session.Token] = session
	return nil
}

func (m *MockSessionRepository) GetSession(ctx context.Context, token string) (*Session, error) {
	session := m.sessions[token]
	if session != nil && time.Now().Before(session.ExpiresAt) {
		return session, nil
	}
	return nil, nil
}

func (m *MockSessionRepository) DeleteSession(ctx context.Context, token string) error {
	delete(m.sessions, token)
	return nil
}

func (m *MockSessionRepository) DeleteExpiredSessions(ctx context.Context) error {
	for token, session := range m.sessions {
		if time.Now().After(session.ExpiresAt) {
			delete(m.sessions, token)
		}
	}
	return nil
}

// MockSMSProvider Mock 短信提供商
type MockSMSProvider struct {
	sentCodes map[string]string
}

func NewMockSMSProvider() *MockSMSProvider {
	return &MockSMSProvider{
		sentCodes: make(map[string]string),
	}
}

func (m *MockSMSProvider) SendSMS(ctx context.Context, phoneNumber string, code string) (bool, error) {
	m.sentCodes[phoneNumber] = code
	return true, nil
}

// 测试用例

func TestRegisterWithSMSCode(t *testing.T) {
	userRepo := NewMockUserRepository()
	codeRepo := NewMockSMSCodeRepository()
	sessionRepo := NewMockSessionRepository()
	smsProvider := NewMockSMSProvider()

	authService := NewAuthService(userRepo, codeRepo, sessionRepo, smsProvider)

	ctx := context.Background()
	phoneNumber := "13800000001"
	password := "password123"

	// 1. 发送短信验证码
	err := authService.SendSMSCode(ctx, phoneNumber, "register")
	if err != nil {
		t.Fatalf("SendSMSCode failed: %v", err)
	}

	// 验证短信是否发送
	code, ok := smsProvider.sentCodes[phoneNumber]
	if !ok {
		t.Fatal("SMS not sent")
	}

	// 2. 用户注册
	user, err := authService.Register(ctx, phoneNumber, code, password, "passenger")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if user.ID == 0 {
		t.Fatal("User ID should not be 0")
	}

	if user.PhoneNumber != phoneNumber {
		t.Fatalf("Phone number mismatch: %s != %s", user.PhoneNumber, phoneNumber)
	}

	if user.UserType != "passenger" {
		t.Fatalf("User type mismatch: %s != passenger", user.UserType)
	}

	// 3. 验证用户已保存
	savedUser, _ := userRepo.GetUserByPhoneNumber(ctx, phoneNumber)
	if savedUser == nil {
		t.Fatal("User not found in repository")
	}

	// 4. 验证验证码已标记为已使用
	latestCode, _ := codeRepo.GetLatestCode(ctx, phoneNumber, "register")
	if !latestCode.IsUsed {
		t.Fatal("Code should be marked as used")
	}
}

func TestLoginWithSMSCode(t *testing.T) {
	userRepo := NewMockUserRepository()
	codeRepo := NewMockSMSCodeRepository()
	sessionRepo := NewMockSessionRepository()
	smsProvider := NewMockSMSProvider()

	authService := NewAuthService(userRepo, codeRepo, sessionRepo, smsProvider)

	ctx := context.Background()
	phoneNumber := "13800000002"

	// 1. 发送登录验证码
	err := authService.SendSMSCode(ctx, phoneNumber, "login")
	if err != nil {
		t.Fatalf("SendSMSCode failed: %v", err)
	}

	code := smsProvider.sentCodes[phoneNumber]

	// 2. 使用短信验证码登录（应该自动注册）
	session, user, err := authService.LoginWithSMSCode(ctx, phoneNumber, code)
	if err != nil {
		t.Fatalf("LoginWithSMSCode failed: %v", err)
	}

	if session == nil || session.Token == "" {
		t.Fatal("Session token should not be empty")
	}

	if user == nil || user.ID == 0 {
		t.Fatal("User should be created")
	}

	// 3. 验证 token
	verifiedSession, verifiedUser, err := authService.VerifyToken(ctx, session.Token)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}

	if verifiedUser.ID != user.ID {
		t.Fatalf("User ID mismatch: %d != %d", verifiedUser.ID, user.ID)
	}

	// 4. 登出
	err = authService.Logout(ctx, session.Token)
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	// 5. 验证登出后 token 无效
	_, _, err = authService.VerifyToken(ctx, session.Token)
	if err == nil {
		t.Fatal("Token should be invalid after logout")
	}
}

func TestPasswordLogin(t *testing.T) {
	userRepo := NewMockUserRepository()
	codeRepo := NewMockSMSCodeRepository()
	sessionRepo := NewMockSessionRepository()
	smsProvider := NewMockSMSProvider()

	authService := NewAuthService(userRepo, codeRepo, sessionRepo, smsProvider)

	ctx := context.Background()
	phoneNumber := "13800000003"
	password := "mypassword123"

	// 1. 注册用户
	err := authService.SendSMSCode(ctx, phoneNumber, "register")
	if err != nil {
		t.Fatalf("SendSMSCode failed: %v", err)
	}

	code := smsProvider.sentCodes[phoneNumber]
	registeredUser, err := authService.Register(ctx, phoneNumber, code, password, "passenger")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// 2. 密码登录
	session, loginUser, err := authService.Login(ctx, phoneNumber, password)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if loginUser.ID != registeredUser.ID {
		t.Fatalf("User ID mismatch: %d != %d", loginUser.ID, registeredUser.ID)
	}

	if session.Token == "" {
		t.Fatal("Session token should not be empty")
	}
}

func TestSMSCodeExpiration(t *testing.T) {
	userRepo := NewMockUserRepository()
	codeRepo := NewMockSMSCodeRepository()
	sessionRepo := NewMockSessionRepository()
	smsProvider := NewMockSMSProvider()

	authService := NewAuthService(userRepo, codeRepo, sessionRepo, smsProvider)

	ctx := context.Background()
	phoneNumber := "13800000004"

	// 1. 发送验证码
	err := authService.SendSMSCode(ctx, phoneNumber, "register")
	if err != nil {
		t.Fatalf("SendSMSCode failed: %v", err)
	}

	// 2. 手动设置验证码为过期
	code, _ := codeRepo.GetLatestCode(ctx, phoneNumber, "register")
	code.ExpiresAt = time.Now().Add(-1 * time.Minute)
	codeRepo.UpdateCode(ctx, code)

	// 3. 尝试使用过期验证码注册
	_, err = authService.Register(ctx, phoneNumber, code.Code, "password123", "passenger")
	if err == nil {
		t.Fatal("Register should fail with expired code")
	}
}

func TestDuplicatePhoneNumber(t *testing.T) {
	userRepo := NewMockUserRepository()
	codeRepo := NewMockSMSCodeRepository()
	sessionRepo := NewMockSessionRepository()
	smsProvider := NewMockSMSProvider()

	authService := NewAuthService(userRepo, codeRepo, sessionRepo, smsProvider)

	ctx := context.Background()
	phoneNumber := "13800000005"
	password := "password123"

	// 1. 第一次注册
	err := authService.SendSMSCode(ctx, phoneNumber, "register")
	code1 := smsProvider.sentCodes[phoneNumber]
	_, err = authService.Register(ctx, phoneNumber, code1, password, "passenger")
	if err != nil {
		t.Fatalf("First register failed: %v", err)
	}

	// 2. 第二次注册相同手机号
	err = authService.SendSMSCode(ctx, phoneNumber, "register")
	code2 := smsProvider.sentCodes[phoneNumber]
	_, err = authService.Register(ctx, phoneNumber, code2, password, "passenger")
	if err == nil {
		t.Fatal("Register should fail for duplicate phone number")
	}
}
