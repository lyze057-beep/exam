package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// NotificationAppService 通知应用服务
type NotificationAppService struct {
	notificationRepo NotificationRepository
	templateRepo     NotificationTemplateRepository
	preferenceRepo   NotificationPreferenceRepository
	smsProvider      NotificationSMSProvider
	pushProvider     NotificationPushProvider
	emailProvider    NotificationEmailProvider
	maxRetries       int
}

// NotificationRepository 通知仓储接口
type NotificationRepository interface {
	Save(ctx context.Context, notification *domain.Notification) error
	Update(ctx context.Context, notification *domain.Notification) error
	GetByID(ctx context.Context, id int64) (*domain.Notification, error)
	GetPendingNotifications(ctx context.Context, limit int) ([]*domain.Notification, error)
	GetUserNotifications(ctx context.Context, userID int64, status string, limit, offset int) ([]*domain.Notification, error)
	MarkAsRead(ctx context.Context, notificationID int64) error
	GetUnreadCount(ctx context.Context, userID int64) (int64, error)
}

// NotificationTemplateRepository 通知模板仓储接口
type NotificationTemplateRepository interface {
	GetByID(ctx context.Context, id string) (*domain.NotificationTemplate, error)
	GetByChannel(ctx context.Context, channel string) ([]*domain.NotificationTemplate, error)
}

// NotificationPreferenceRepository 通知偏好仓储接口
type NotificationPreferenceRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*domain.NotificationPreference, error)
	Save(ctx context.Context, preference *domain.NotificationPreference) error
}

// NotificationSMSProvider 短信服务提供者接口（通知专用）
type NotificationSMSProvider interface {
	SendSMS(ctx context.Context, phoneNumber, content string) error
	SendSMSWithTemplate(ctx context.Context, phoneNumber, templateID string, data map[string]string) error
	VerifySMSCode(ctx context.Context, phoneNumber, code string) (bool, error)
}

// NotificationPushProvider 推送服务提供者接口（通知专用）
type NotificationPushProvider interface {
	SendPush(ctx context.Context, deviceTokens []string, title, content string, extras map[string]string) error
	SendPushToUser(ctx context.Context, userID int64, title, content string, extras map[string]string) error
	Broadcast(ctx context.Context, title, content string, extras map[string]string) error
}

// NotificationEmailProvider 邮件服务提供者接口（通知专用）
type NotificationEmailProvider interface {
	SendEmail(ctx context.Context, to, subject, body string, isHTML bool) error
}

// NewNotificationAppService 创建通知应用服务
func NewNotificationAppService(
	notificationRepo NotificationRepository,
	templateRepo NotificationTemplateRepository,
	preferenceRepo NotificationPreferenceRepository,
	smsProvider NotificationSMSProvider,
	pushProvider NotificationPushProvider,
	emailProvider NotificationEmailProvider,
) *NotificationAppService {
	return &NotificationAppService{
		notificationRepo: notificationRepo,
		templateRepo:     templateRepo,
		preferenceRepo:   preferenceRepo,
		smsProvider:      smsProvider,
		pushProvider:     pushProvider,
		emailProvider:    emailProvider,
		maxRetries:       3,
	}
}

// SendSMS 发送短信通知
func (s *NotificationAppService) SendSMS(ctx context.Context, userID int64, phoneNumber, templateID string, data map[string]string) error {
	// 获取模板
	template, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	// 渲染模板
	_, content := template.Render(data)

	// 创建通知记录
	notification := &domain.Notification{
		Type:       domain.NotificationTypeSMS,
		Status:     domain.NotificationStatusPending,
		UserID:     userID,
		Title:      "",
		Content:    content,
		TemplateID: templateID,
		Data:       data,
		Channel:    template.Channel,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.notificationRepo.Save(ctx, notification); err != nil {
		return err
	}

	// 发送短信
	if err := s.smsProvider.SendSMS(ctx, phoneNumber, content); err != nil {
		notification.MarkAsFailed(err.Error())
		s.notificationRepo.Update(ctx, notification)
		return err
	}

	notification.MarkAsSent()
	return s.notificationRepo.Update(ctx, notification)
}

// SendSMSCode 发送短信验证码
func (s *NotificationAppService) SendSMSCode(ctx context.Context, phoneNumber, code, purpose string) error {
	// 创建通知记录
	notification := &domain.Notification{
		Type:       domain.NotificationTypeSMS,
		Status:     domain.NotificationStatusPending,
		UserID:     0, // 可能还未注册
		Title:      "验证码",
		Content:    fmt.Sprintf("您的验证码是：%s，5分钟内有效", code),
		TemplateID: "sms_verification_code",
		Data: map[string]string{
			"code":    code,
			"purpose": purpose,
		},
		Channel:   "aliyun_sms",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.notificationRepo.Save(ctx, notification); err != nil {
		return err
	}

	// 发送短信
	content := fmt.Sprintf("您的验证码是：%s，5分钟内有效", code)
	if err := s.smsProvider.SendSMS(ctx, phoneNumber, content); err != nil {
		notification.MarkAsFailed(err.Error())
		s.notificationRepo.Update(ctx, notification)
		return err
	}

	notification.MarkAsSent()
	return s.notificationRepo.Update(ctx, notification)
}

// SendPush 发送推送通知
func (s *NotificationAppService) SendPush(ctx context.Context, userID int64, title, content string, extras map[string]string) error {
	// 检查用户偏好
	preference, err := s.preferenceRepo.GetByUserID(ctx, userID)
	if err == nil && preference != nil {
		if !preference.IsChannelEnabled("push") {
			return fmt.Errorf("push notification is disabled for user %d", userID)
		}
		if preference.IsInQuietHours() {
			// 免打扰时段，延迟发送或跳过
			return fmt.Errorf("user %d is in quiet hours", userID)
		}
	}

	// 创建通知记录
	notification := &domain.Notification{
		Type:      domain.NotificationTypePush,
		Status:    domain.NotificationStatusPending,
		UserID:    userID,
		Title:     title,
		Content:   content,
		Data:      extras,
		Channel:   "jpush",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.notificationRepo.Save(ctx, notification); err != nil {
		return err
	}

	// 发送推送
	if err := s.pushProvider.SendPushToUser(ctx, userID, title, content, extras); err != nil {
		notification.MarkAsFailed(err.Error())
		s.notificationRepo.Update(ctx, notification)
		return err
	}

	notification.MarkAsSent()
	return s.notificationRepo.Update(ctx, notification)
}

// SendOrderNotification 发送订单相关通知
func (s *NotificationAppService) SendOrderNotification(ctx context.Context, userID int64, orderID int64, orderStatus string) error {
	var title, content string

	switch orderStatus {
	case "created":
		title = "订单已创建"
		content = fmt.Sprintf("您的订单 #%d 已创建成功，正在为您寻找司机", orderID)
	case "driver_assigned":
		title = "司机已接单"
		content = fmt.Sprintf("司机已接单，订单 #%d", orderID)
	case "driver_arrived":
		title = "司机已到达"
		content = "司机已到达上车地点，请尽快上车"
	case "in_progress":
		title = "行程开始"
		content = "行程已开始，祝您一路平安"
	case "completed":
		title = "行程结束"
		content = fmt.Sprintf("行程已结束，订单 #%d 已完成", orderID)
	case "cancelled":
		title = "订单已取消"
		content = fmt.Sprintf("订单 #%d 已取消", orderID)
	default:
		return fmt.Errorf("unknown order status: %s", orderStatus)
	}

	extras := map[string]string{
		"order_id": fmt.Sprintf("%d", orderID),
		"status":   orderStatus,
	}

	return s.SendPush(ctx, userID, title, content, extras)
}

// BroadcastNotification 广播通知
func (s *NotificationAppService) BroadcastNotification(ctx context.Context, title, content string, extras map[string]string) error {
	return s.pushProvider.Broadcast(ctx, title, content, extras)
}

// GetUserNotifications 获取用户通知列表
func (s *NotificationAppService) GetUserNotifications(ctx context.Context, userID int64, status string, page, pageSize int) ([]*domain.Notification, error) {
	offset := (page - 1) * pageSize
	return s.notificationRepo.GetUserNotifications(ctx, userID, status, pageSize, offset)
}

// GetUnreadCount 获取未读通知数量
func (s *NotificationAppService) GetUnreadCount(ctx context.Context, userID int64) (int64, error) {
	return s.notificationRepo.GetUnreadCount(ctx, userID)
}

// MarkAsRead 标记通知为已读
func (s *NotificationAppService) MarkAsRead(ctx context.Context, notificationID int64) error {
	return s.notificationRepo.MarkAsRead(ctx, notificationID)
}

// MarkAllAsRead 标记所有通知为已读
func (s *NotificationAppService) MarkAllAsRead(ctx context.Context, userID int64) error {
	notifications, err := s.notificationRepo.GetUserNotifications(ctx, userID, string(domain.NotificationStatusDelivered), 1000, 0)
	if err != nil {
		return err
	}

	for _, n := range notifications {
		n.MarkAsRead()
		if err := s.notificationRepo.Update(ctx, n); err != nil {
			return err
		}
	}

	return nil
}

// GetNotificationPreference 获取用户通知偏好
func (s *NotificationAppService) GetNotificationPreference(ctx context.Context, userID int64) (*domain.NotificationPreference, error) {
	return s.preferenceRepo.GetByUserID(ctx, userID)
}

// UpdateNotificationPreference 更新用户通知偏好
func (s *NotificationAppService) UpdateNotificationPreference(ctx context.Context, preference *domain.NotificationPreference) error {
	preference.UpdatedAt = time.Now()
	return s.preferenceRepo.Save(ctx, preference)
}

// ProcessPendingNotifications 处理待发送的通知（用于定时任务）
func (s *NotificationAppService) ProcessPendingNotifications(ctx context.Context, batchSize int) error {
	notifications, err := s.notificationRepo.GetPendingNotifications(ctx, batchSize)
	if err != nil {
		return err
	}

	for _, n := range notifications {
		// 根据通知类型发送
		switch n.Type {
		case domain.NotificationTypeSMS:
			// 重新发送短信
			// 需要获取手机号
			// s.smsProvider.SendSMS(ctx, phoneNumber, n.Content)
		case domain.NotificationTypePush:
			// 重新发送推送
			s.pushProvider.SendPushToUser(ctx, n.UserID, n.Title, n.Content, n.Data)
		}
	}

	return nil
}

// RetryFailedNotifications 重试发送失败的通知
func (s *NotificationAppService) RetryFailedNotifications(ctx context.Context, batchSize int) error {
	// 获取发送失败且可以重试的通知
	// 这里简化处理，实际应该查询failed状态的通知
	return nil
}
