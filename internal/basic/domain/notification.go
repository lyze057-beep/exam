package domain

import (
	"time"
)

// NotificationType 通知类型
type NotificationType string

const (
	NotificationTypeSMS   NotificationType = "sms"   // 短信通知
	NotificationTypePush  NotificationType = "push"  // 推送通知
	NotificationTypeEmail NotificationType = "email" // 邮件通知
	NotificationTypeInApp NotificationType = "inapp" // 应用内通知
)

// NotificationStatus 通知状态
type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "pending"   // 待发送
	NotificationStatusSent      NotificationStatus = "sent"      // 已发送
	NotificationStatusFailed    NotificationStatus = "failed"    // 发送失败
	NotificationStatusDelivered NotificationStatus = "delivered" // 已送达
	NotificationStatusRead      NotificationStatus = "read"      // 已读
)

// Notification 通知实体
type Notification struct {
	ID         int64              `json:"id"`
	Type       NotificationType   `json:"type"`        // 通知类型
	Status     NotificationStatus `json:"status"`      // 通知状态
	UserID     int64              `json:"user_id"`     // 接收用户ID
	Title      string             `json:"title"`       // 标题
	Content    string             `json:"content"`     // 内容
	TemplateID string             `json:"template_id"` // 模板ID
	Data       map[string]string  `json:"data"`        // 模板数据
	Channel    string             `json:"channel"`     // 发送渠道
	RetryCount int                `json:"retry_count"` // 重试次数
	ErrorMsg   string             `json:"error_msg"`   // 错误信息
	SentAt     *time.Time         `json:"sent_at"`     // 发送时间
	ReadAt     *time.Time         `json:"read_at"`     // 读取时间
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

// IsPending 检查是否待发送
func (n *Notification) IsPending() bool {
	return n.Status == NotificationStatusPending
}

// MarkAsSent 标记为已发送
func (n *Notification) MarkAsSent() {
	now := time.Now()
	n.Status = NotificationStatusSent
	n.SentAt = &now
	n.UpdatedAt = now
}

// MarkAsFailed 标记为发送失败
func (n *Notification) MarkAsFailed(errMsg string) {
	n.Status = NotificationStatusFailed
	n.ErrorMsg = errMsg
	n.RetryCount++
	n.UpdatedAt = time.Now()
}

// MarkAsDelivered 标记为已送达
func (n *Notification) MarkAsDelivered() {
	n.Status = NotificationStatusDelivered
	n.UpdatedAt = time.Now()
}

// MarkAsRead 标记为已读
func (n *Notification) MarkAsRead() {
	now := time.Now()
	n.Status = NotificationStatusRead
	n.ReadAt = &now
	n.UpdatedAt = now
}

// CanRetry 检查是否可以重试
func (n *Notification) CanRetry(maxRetries int) bool {
	return n.Status == NotificationStatusFailed && n.RetryCount < maxRetries
}

// SMSNotification 短信通知
type SMSNotification struct {
	Notification
	PhoneNumber string `json:"phone_number"` // 手机号
	SMSCode     string `json:"sms_code"`       // 短信验证码（如果是验证码短信）
}

// PushNotification 推送通知
type PushNotification struct {
	Notification
	DeviceTokens []string          `json:"device_tokens"` // 设备Token列表
	Platform     string            `json:"platform"`      // 平台：ios, android
	Badge        int               `json:"badge"`         // 角标数字
	Sound        string            `json:"sound"`         // 提示音
	ClickAction  string            `json:"click_action"`  // 点击跳转动作
	Extras       map[string]string `json:"extras"`        // 附加数据
}

// EmailNotification 邮件通知
type EmailNotification struct {
	Notification
	To       string `json:"to"`       // 收件人
	CC       string `json:"cc"`       // 抄送
	BCC      string `json:"bcc"`      // 密送
	Subject  string `json:"subject"`  // 主题
	Body     string `json:"body"`     // 正文
	IsHTML   bool   `json:"is_html"`  // 是否是HTML格式
	AttachID string `json:"attach_id"`// 附件ID
}

// NotificationTemplate 通知模板
type NotificationTemplate struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`         // 模板名称
	Type        NotificationType  `json:"type"`         // 模板类型
	Channel     string            `json:"channel"`      // 渠道
	Title       string            `json:"title"`        // 标题模板
	Content     string            `json:"content"`      // 内容模板
	Variables   []string          `json:"variables"`    // 变量列表
	Status      string            `json:"status"`       // 状态
	Description string            `json:"description"`  // 描述
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Render 渲染模板
func (t *NotificationTemplate) Render(data map[string]string) (title, content string) {
	title = t.Title
	content = t.Content

	for key, value := range data {
		placeholder := "{{" + key + "}}"
		title = replaceAll(title, placeholder, value)
		content = replaceAll(content, placeholder, value)
	}

	return title, content
}

// replaceAll 替换所有匹配项
func replaceAll(s, old, new string) string {
	// 简单实现，实际可以使用strings.ReplaceAll
	result := ""
	for {
		idx := 0
		for i := 0; i <= len(s)-len(old); i++ {
			if s[i:i+len(old)] == old {
				idx = i
				break
			}
		}
		if idx == 0 && (len(s) < len(old) || s[:len(old)] != old) {
			result += s
			break
		}
		result += s[:idx] + new
		s = s[idx+len(old):]
	}
	return result
}

// NotificationPreference 用户通知偏好设置
type NotificationPreference struct {
	UserID            int64             `json:"user_id"`
	Channels          map[string]bool   `json:"channels"`           // 各渠道开关
	QuietHoursStart   int               `json:"quiet_hours_start"`  // 免打扰开始时间（小时）
	QuietHoursEnd     int               `json:"quiet_hours_end"`    // 免打扰结束时间（小时）
	DoNotDisturb      bool              `json:"do_not_disturb"`     // 是否开启免打扰
	UpdatedAt         time.Time         `json:"updated_at"`
}

// IsChannelEnabled 检查渠道是否开启
func (p *NotificationPreference) IsChannelEnabled(channel string) bool {
	enabled, ok := p.Channels[channel]
	return ok && enabled
}

// IsInQuietHours 检查当前是否在免打扰时段
func (p *NotificationPreference) IsInQuietHours() bool {
	if !p.DoNotDisturb {
		return false
	}

	hour := time.Now().Hour()
	if p.QuietHoursStart <= p.QuietHoursEnd {
		return hour >= p.QuietHoursStart && hour < p.QuietHoursEnd
	}
	// 跨午夜的情况
	return hour >= p.QuietHoursStart || hour < p.QuietHoursEnd
}

// NotificationStatistics 通知统计
type NotificationStatistics struct {
	Date          string `json:"date"`
	Type          string `json:"type"`
	Channel       string `json:"channel"`
	TotalSent     int64  `json:"total_sent"`     // 总发送数
	TotalSuccess  int64  `json:"total_success"`  // 成功数
	TotalFailed   int64  `json:"total_failed"`   // 失败数
	TotalDelivered int64 `json:"total_delivered"` // 送达数
	TotalRead     int64  `json:"total_read"`     // 已读数
}
