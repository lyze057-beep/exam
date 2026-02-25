package notification

import (
	"context"
	"fmt"

	"6/work/exam/internal/basic/application"
)

// SMTPProvider SMTP邮件服务提供者
type SMTPProvider struct {
	host     string
	port     int
	username string
	password string
	from     string
}

// NewSMTPProvider 创建SMTP邮件提供者
func NewSMTPProvider(host string, port int, username, password, from string) application.NotificationEmailProvider {
	return &SMTPProvider{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

// SendEmail 发送邮件
func (p *SMTPProvider) SendEmail(ctx context.Context, to, subject, body string, isHTML bool) error {
	// 模拟发送邮件
	contentType := "text/plain"
	if isHTML {
		contentType = "text/html"
	}
	fmt.Printf("[Email] Sending to %s: %s (%s)\n", to, subject, contentType)
	// 实际项目中使用gopkg.in/gomail.v2或其他SMTP库
	return nil
}

// SendGridProvider SendGrid邮件服务提供者
type SendGridProvider struct {
	apiKey string
	from   string
}

// NewSendGridProvider 创建SendGrid邮件提供者
func NewSendGridProvider(apiKey, from string) application.NotificationEmailProvider {
	return &SendGridProvider{
		apiKey: apiKey,
		from:   from,
	}
}

// SendEmail 发送邮件
func (p *SendGridProvider) SendEmail(ctx context.Context, to, subject, body string, isHTML bool) error {
	fmt.Printf("[SendGrid] Sending to %s: %s\n", to, subject)
	// 实际项目中使用github.com/sendgrid/sendgrid-go
	return nil
}
