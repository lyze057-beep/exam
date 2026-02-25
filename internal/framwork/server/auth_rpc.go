package server

import (
	"context"
	"time"

	pb "6/work/exam/api/rpc"
	"6/work/exam/internal/basic/application"
)

// AuthRPCServer gRPC 认证服务实现
type AuthRPCServer struct {
	authService *application.AuthService
	pb.UnimplementedAuthServiceServer
}

// NewAuthRPCServer 创建 gRPC 认证服务
func NewAuthRPCServer(authService *application.AuthService) *AuthRPCServer {
	return &AuthRPCServer{
		authService: authService,
	}
}

// SendSMSCode 发送短信验证码
func (s *AuthRPCServer) SendSMSCode(ctx context.Context, req *pb.SendSMSCodeRequest) (*pb.SendSMSCodeResponse, error) {
	if err := s.authService.SendSMSCode(ctx, req.PhoneNumber, req.Purpose); err != nil {
		return &pb.SendSMSCodeResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &pb.SendSMSCodeResponse{
		Code:      0,
		Message:   "SMS code sent successfully",
		ExpiresIn: 600, // 10 分钟
	}, nil
}

// Register 用户注册
func (s *AuthRPCServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	user, err := s.authService.Register(ctx, req.PhoneNumber, req.Code, req.Password, req.UserType)
	if err != nil {
		return &pb.RegisterResponse{
			Code:    400,
			Message: err.Error(),
		}, nil
	}

	return &pb.RegisterResponse{
		Code:    0,
		Message: "Register successfully",
		User:    s.userToPB(user),
	}, nil
}

// Login 用户登录（密码）
func (s *AuthRPCServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	session, user, err := s.authService.Login(ctx, req.PhoneNumber, req.Password)
	if err != nil {
		return &pb.LoginResponse{
			Code:    400,
			Message: err.Error(),
		}, nil
	}

	return &pb.LoginResponse{
		Code:      0,
		Message:   "Login successfully",
		Token:     session.Token,
		ExpiresIn: int32(time.Until(session.ExpiresAt).Seconds()),
		User:      s.userToPB(user),
	}, nil
}

// LoginWithSMSCode 短信验证码登录
func (s *AuthRPCServer) LoginWithSMSCode(ctx context.Context, req *pb.LoginWithSMSCodeRequest) (*pb.LoginResponse, error) {
	session, user, err := s.authService.LoginWithSMSCode(ctx, req.PhoneNumber, req.Code)
	if err != nil {
		return &pb.LoginResponse{
			Code:    400,
			Message: err.Error(),
		}, nil
	}

	return &pb.LoginResponse{
		Code:      0,
		Message:   "Login successfully",
		Token:     session.Token,
		ExpiresIn: int32(time.Until(session.ExpiresAt).Seconds()),
		User:      s.userToPB(user),
	}, nil
}

// Logout 用户登出
func (s *AuthRPCServer) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	if err := s.authService.Logout(ctx, req.Token); err != nil {
		return &pb.LogoutResponse{
			Code:    400,
			Message: err.Error(),
		}, nil
	}

	return &pb.LogoutResponse{
		Code:    0,
		Message: "Logout successfully",
	}, nil
}

// VerifyToken 验证 token
func (s *AuthRPCServer) VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error) {
	_, user, err := s.authService.VerifyToken(ctx, req.Token)
	if err != nil {
		return &pb.VerifyTokenResponse{
			Code:    401,
			Message: err.Error(),
			Valid:   false,
		}, nil
	}

	return &pb.VerifyTokenResponse{
		Code:    0,
		Message: "Token is valid",
		Valid:   true,
		User:    s.userToPB(user),
	}, nil
}

// GetUserInfo 获取用户信息
func (s *AuthRPCServer) GetUserInfo(ctx context.Context, req *pb.GetUserInfoRequest) (*pb.GetUserInfoResponse, error) {
	_, user, err := s.authService.VerifyToken(ctx, req.Token)
	if err != nil {
		return &pb.GetUserInfoResponse{
			Code:    401,
			Message: "Unauthorized",
		}, nil
	}

	return &pb.GetUserInfoResponse{
		Code:    0,
		Message: "Success",
		User:    s.userToPB(user),
	}, nil
}

// userToPB 转换用户为 protobuf
func (s *AuthRPCServer) userToPB(user *application.User) *pb.UserInfo {
	if user == nil {
		return nil
	}

	pbUser := &pb.UserInfo{
		Id:          user.ID,
		PhoneNumber: maskPhoneNumber(user.PhoneNumber),
		NickName:    user.NickName,
		Avatar:      user.Avatar,
		UserType:    user.UserType,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt.Unix(),
	}

	if user.LastLoginAt != nil {
		pbUser.LastLoginAt = user.LastLoginAt.Unix()
	}

	return pbUser
}

// maskPhoneNumber 手机号脱敏
func maskPhoneNumber(phone string) string {
	if len(phone) < 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}

// HTTPAuthHandler HTTP 路由处理器（用于 REST API）
type HTTPAuthHandler struct {
	authService *application.AuthService
}

// NewHTTPAuthHandler 创建 HTTP 处理器
func NewHTTPAuthHandler(authService *application.AuthService) *HTTPAuthHandler {
	return &HTTPAuthHandler{
		authService: authService,
	}
}

// SendSMSCodeHandler 发送短信验证码（HTTP）
func (h *HTTPAuthHandler) SendSMSCodeHandler(phoneNumber string, purpose string) (map[string]interface{}, error) {
	err := h.authService.SendSMSCode(context.Background(), phoneNumber, purpose)
	if err != nil {
		return map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		}, nil
	}

	return map[string]interface{}{
		"code":       0,
		"message":    "SMS code sent successfully",
		"expires_in": 600,
	}, nil
}

// RegisterHandler 用户注册（HTTP）
func (h *HTTPAuthHandler) RegisterHandler(phoneNumber string, code string, password string, userType string) (map[string]interface{}, error) {
	user, err := h.authService.Register(context.Background(), phoneNumber, code, password, userType)
	if err != nil {
		return map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		}, nil
	}

	return map[string]interface{}{
		"code":    0,
		"message": "Register successfully",
		"user": map[string]interface{}{
			"id":           user.ID,
			"phone_number": maskPhoneNumber(user.PhoneNumber),
			"nick_name":    user.NickName,
			"user_type":    user.UserType,
			"status":       user.Status,
			"created_at":   user.CreatedAt.Unix(),
		},
	}, nil
}

// LoginHandler 用户登录（HTTP）
func (h *HTTPAuthHandler) LoginHandler(phoneNumber string, password string) (map[string]interface{}, error) {
	session, user, err := h.authService.Login(context.Background(), phoneNumber, password)
	if err != nil {
		return map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		}, nil
	}

	return map[string]interface{}{
		"code":       0,
		"message":    "Login successfully",
		"token":      session.Token,
		"expires_in": int(time.Until(session.ExpiresAt).Seconds()),
		"user": map[string]interface{}{
			"id":           user.ID,
			"phone_number": maskPhoneNumber(user.PhoneNumber),
			"nick_name":    user.NickName,
			"user_type":    user.UserType,
			"status":       user.Status,
		},
	}, nil
}

// LoginWithSMSCodeHandler 短信验证码登录（HTTP）
func (h *HTTPAuthHandler) LoginWithSMSCodeHandler(phoneNumber string, code string) (map[string]interface{}, error) {
	session, user, err := h.authService.LoginWithSMSCode(context.Background(), phoneNumber, code)
	if err != nil {
		return map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		}, nil
	}

	return map[string]interface{}{
		"code":       0,
		"message":    "Login successfully",
		"token":      session.Token,
		"expires_in": int(time.Until(session.ExpiresAt).Seconds()),
		"user": map[string]interface{}{
			"id":           user.ID,
			"phone_number": maskPhoneNumber(user.PhoneNumber),
			"nick_name":    user.NickName,
			"user_type":    user.UserType,
			"status":       user.Status,
		},
	}, nil
}

// VerifyTokenHandler 验证 token（HTTP）
func (h *HTTPAuthHandler) VerifyTokenHandler(token string) (map[string]interface{}, error) {
	_, user, err := h.authService.VerifyToken(context.Background(), token)
	if err != nil {
		return map[string]interface{}{
			"code":    401,
			"message": "Invalid token",
			"valid":   false,
		}, nil
	}

	return map[string]interface{}{
		"code":    0,
		"message": "Token is valid",
		"valid":   true,
		"user": map[string]interface{}{
			"id":           user.ID,
			"phone_number": maskPhoneNumber(user.PhoneNumber),
			"nick_name":    user.NickName,
			"user_type":    user.UserType,
		},
	}, nil
}
