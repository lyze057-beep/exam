package notification

import (
	"context"
	"fmt"
	"sync"
	"time"

	"6/work/exam/internal/basic/application"
)

// AliyunSMSProvider 阿里云短信服务提供者
type AliyunSMSProvider struct {
	accessKeyID     string
	accessKeySecret string
	signName        string
	// 模拟存储验证码
	codeStore map[string]codeInfo
	mu        sync.RWMutex
}

type codeInfo struct {
	code     string
	purpose  string
	expireAt time.Time
}

// NewAliyunSMSProvider 创建阿里云短信提供者
func NewAliyunSMSProvider(accessKeyID, accessKeySecret, signName string) application.NotificationSMSProvider {
	return &AliyunSMSProvider{
		accessKeyID:     accessKeyID,
		accessKeySecret: accessKeySecret,
		signName:        signName,
		codeStore:       make(map[string]codeInfo),
	}
}

// SendSMS 发送短信
func (p *AliyunSMSProvider) SendSMS(ctx context.Context, phoneNumber, content string) error {
	// 模拟发送短信
	fmt.Printf("[SMS] Sending to %s: %s\n", phoneNumber, content)
	// 实际项目中调用阿里云SMS API
	// https://dysmsapi.aliyuncs.com/
	return nil
}

// SendSMSWithTemplate 使用模板发送短信
func (p *AliyunSMSProvider) SendSMSWithTemplate(ctx context.Context, phoneNumber, templateID string, data map[string]string) error {
	// 模拟使用模板发送
	fmt.Printf("[SMS] Sending template %s to %s with data: %v\n", templateID, phoneNumber, data)
	return nil
}

// VerifySMSCode 验证短信验证码
func (p *AliyunSMSProvider) VerifySMSCode(ctx context.Context, phoneNumber, code string) (bool, error) {
	p.mu.RLock()
	info, exists := p.codeStore[phoneNumber]
	p.mu.RUnlock()

	if !exists {
		return false, fmt.Errorf("verification code not found")
	}

	if time.Now().After(info.expireAt) {
		// 删除过期验证码
		p.mu.Lock()
		delete(p.codeStore, phoneNumber)
		p.mu.Unlock()
		return false, fmt.Errorf("verification code expired")
	}

	if info.code != code {
		return false, nil
	}

	// 验证成功，删除验证码
	p.mu.Lock()
	delete(p.codeStore, phoneNumber)
	p.mu.Unlock()

	return true, nil
}

// StoreVerificationCode 存储验证码（内部使用）
func (p *AliyunSMSProvider) StoreVerificationCode(phoneNumber, code, purpose string, expireMinutes int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.codeStore[phoneNumber] = codeInfo{
		code:     code,
		purpose:  purpose,
		expireAt: time.Now().Add(time.Duration(expireMinutes) * time.Minute),
	}
}

// TencentSMSProvider 腾讯云短信服务提供者
type TencentSMSProvider struct {
	secretID  string
	secretKey string
	signName  string
	sdkAppID  string
}

// NewTencentSMSProvider 创建腾讯云短信提供者
func NewTencentSMSProvider(secretID, secretKey, signName, sdkAppID string) application.NotificationSMSProvider {
	return &TencentSMSProvider{
		secretID:  secretID,
		secretKey: secretKey,
		signName:  signName,
		sdkAppID:  sdkAppID,
	}
}

// SendSMS 发送短信
func (p *TencentSMSProvider) SendSMS(ctx context.Context, phoneNumber, content string) error {
	fmt.Printf("[Tencent SMS] Sending to %s: %s\n", phoneNumber, content)
	return nil
}

// SendSMSWithTemplate 使用模板发送短信
func (p *TencentSMSProvider) SendSMSWithTemplate(ctx context.Context, phoneNumber, templateID string, data map[string]string) error {
	fmt.Printf("[Tencent SMS] Sending template %s to %s with data: %v\n", templateID, phoneNumber, data)
	return nil
}

// VerifySMSCode 验证短信验证码
func (p *TencentSMSProvider) VerifySMSCode(ctx context.Context, phoneNumber, code string) (bool, error) {
	// 简化实现
	return true, nil
}
