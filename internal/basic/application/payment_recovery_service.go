package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// PaymentRecoveryService 支付恢复服务
type PaymentRecoveryService struct {
	paymentRepo    PaymentRepository
	gateway        PaymentGateway
	eventPublisher EventPublisher
}

// NewPaymentRecoveryService 创建支付恢复服务
func NewPaymentRecoveryService(
	paymentRepo PaymentRepository,
	gateway PaymentGateway,
	eventPublisher EventPublisher,
) *PaymentRecoveryService {
	return &PaymentRecoveryService{
		paymentRepo:    paymentRepo,
		gateway:        gateway,
		eventPublisher: eventPublisher,
	}
}

// RecoveryTask 恢复任务
type RecoveryTask struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	PaymentID     int64     `json:"payment_id" gorm:"index"`
	PaymentNo     string    `json:"payment_no"`
	TaskType      string    `json:"task_type"`      // 任务类型: query, retry, close
	Status        string    `json:"status"`         // 状态: pending, processing, success, failed
	MaxAttempts   int       `json:"max_attempts"`   // 最大尝试次数
	AttemptCount  int       `json:"attempt_count"`  // 已尝试次数
	LastError     string    `json:"last_error"`     // 最后一次错误
	NextAttemptAt *time.Time `json:"next_attempt_at"` // 下次尝试时间
	CompletedAt   *time.Time `json:"completed_at"`   // 完成时间
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 表名
func (RecoveryTask) TableName() string {
	return "payment_recovery_tasks"
}

// RecoveryResult 恢复结果
type RecoveryResult struct {
	Success     bool   `json:"success"`
	PaymentID   int64  `json:"payment_id"`
	PaymentNo   string `json:"payment_no"`
	OldStatus   string `json:"old_status"`
	NewStatus   string `json:"new_status"`
	Action      string `json:"action"`
	Message     string `json:"message"`
}

// CreateQueryTask 创建查询任务
func (s *PaymentRecoveryService) CreateQueryTask(ctx context.Context, paymentID int64, paymentNo string) error {
	task := &RecoveryTask{
		PaymentID:     paymentID,
		PaymentNo:     paymentNo,
		TaskType:      "query",
		Status:        "pending",
		MaxAttempts:   5,
		AttemptCount:  0,
		NextAttemptAt: nil,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// 这里应该保存到数据库，简化处理
	_ = task
	return nil
}

// CreateRetryTask 创建重试任务
func (s *PaymentRecoveryService) CreateRetryTask(ctx context.Context, paymentID int64, paymentNo string) error {
	nextAttempt := time.Now().Add(5 * time.Minute)
	task := &RecoveryTask{
		PaymentID:     paymentID,
		PaymentNo:     paymentNo,
		TaskType:      "retry",
		Status:        "pending",
		MaxAttempts:   3,
		AttemptCount:  0,
		NextAttemptAt: &nextAttempt,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	_ = task
	return nil
}

// ProcessPendingTasks 处理待处理的任务
func (s *PaymentRecoveryService) ProcessPendingTasks(ctx context.Context, batchSize int) ([]*RecoveryResult, error) {
	if batchSize <= 0 {
		batchSize = 10
	}

	// 获取待处理的支付记录（状态为 pending 或 processing 且超过一定时间）
	pendingPayments, err := s.paymentRepo.ListByStatus(ctx, domain.PaymentStatusPending, batchSize)
	if err != nil {
		return nil, err
	}

	results := make([]*RecoveryResult, 0, len(pendingPayments))

	for _, payment := range pendingPayments {
		// 检查支付是否超时（超过30分钟）
		if time.Since(payment.CreatedAt) > 30*time.Minute {
			result := s.handlePendingPayment(ctx, payment)
			results = append(results, result)
		}
	}

	return results, nil
}

// RecoverPayment 恢复单个支付
func (s *PaymentRecoveryService) RecoverPayment(ctx context.Context, paymentID int64) (*RecoveryResult, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	result := s.handlePendingPayment(ctx, payment)
	return result, nil
}

// handlePendingPayment 处理待支付订单
func (s *PaymentRecoveryService) handlePendingPayment(ctx context.Context, payment *domain.Payment) *RecoveryResult {
	result := &RecoveryResult{
		PaymentID: payment.ID,
		PaymentNo: payment.PaymentNo,
		OldStatus: string(payment.Status),
	}

	// 1. 先查询支付状态
	queryResult, err := s.gateway.QueryPayment(ctx, payment.PaymentNo)
	if err != nil {
		result.Success = false
		result.Message = fmt.Sprintf("查询支付状态失败: %v", err)
		return result
	}

	switch queryResult.Status {
	case "success":
		// 支付已成功，更新状态
		payment.MarkAsPaid(queryResult.ThirdPartyNo)
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			result.Success = false
			result.Message = fmt.Sprintf("更新支付状态失败: %v", err)
			return result
		}

		// 发布支付完成事件
		if s.eventPublisher != nil {
			_ = s.eventPublisher.PublishPaymentCompleted(ctx, payment.OrderNo, payment.PaymentNo, float64(payment.Amount)/100, string(payment.PaymentMethod))
		}

		result.Success = true
		result.NewStatus = string(domain.PaymentStatusPaid)
		result.Action = "mark_as_paid"
		result.Message = "支付已成功，状态已更新"

	case "closed", "cancelled":
		// 支付已关闭，更新状态
		payment.Status = domain.PaymentStatusClosed
		payment.UpdatedAt = time.Now()
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			result.Success = false
			result.Message = fmt.Sprintf("更新支付状态失败: %v", err)
			return result
		}

		result.Success = true
		result.NewStatus = string(domain.PaymentStatusClosed)
		result.Action = "mark_as_closed"
		result.Message = "支付已关闭，状态已更新"

	case "pending":
		// 支付仍在处理中，检查是否超时
		if time.Since(payment.CreatedAt) > 60*time.Minute {
			// 超过1小时，关闭支付
			if err := s.gateway.ClosePayment(ctx, payment.PaymentNo); err != nil {
				result.Success = false
				result.Message = fmt.Sprintf("关闭支付失败: %v", err)
				return result
			}

			payment.Status = domain.PaymentStatusClosed
			payment.UpdatedAt = time.Now()
			if err := s.paymentRepo.Update(ctx, payment); err != nil {
				result.Success = false
				result.Message = fmt.Sprintf("更新支付状态失败: %v", err)
				return result
			}

			result.Success = true
			result.NewStatus = string(domain.PaymentStatusClosed)
			result.Action = "close_timeout_payment"
			result.Message = "支付超时已关闭"
		} else {
			result.Success = true
			result.NewStatus = string(domain.PaymentStatusPending)
			result.Action = "keep_pending"
			result.Message = "支付仍在处理中，继续等待"
		}

	default:
		result.Success = false
		result.Message = fmt.Sprintf("未知的支付状态: %s", queryResult.Status)
	}

	return result
}

// HandleFailedPayment 处理支付失败
func (s *PaymentRecoveryService) HandleFailedPayment(ctx context.Context, paymentID int64, reason string) (*RecoveryResult, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	result := &RecoveryResult{
		PaymentID: payment.ID,
		PaymentNo: payment.PaymentNo,
		OldStatus: string(payment.Status),
	}

	// 标记为失败
	payment.MarkAsFailed(reason)
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		result.Success = false
		result.Message = fmt.Sprintf("更新支付状态失败: %v", err)
		return result, err
	}

	result.Success = true
	result.NewStatus = string(domain.PaymentStatusFailed)
	result.Action = "mark_as_failed"
	result.Message = "支付已标记为失败"

	return result, nil
}

// RetryFailedPayment 重试失败的支付
func (s *PaymentRecoveryService) RetryFailedPayment(ctx context.Context, paymentID int64) (*RecoveryResult, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	result := &RecoveryResult{
		PaymentID: payment.ID,
		PaymentNo: payment.PaymentNo,
		OldStatus: string(payment.Status),
	}

	// 只有失败的支付才能重试
	if payment.Status != domain.PaymentStatusFailed {
		result.Success = false
		result.Message = "只有失败的支付才能重试"
		return result, nil
	}

	// 重置支付状态为待处理
	payment.Status = domain.PaymentStatusPending
	payment.FailureReason = ""
	payment.UpdatedAt = time.Now()

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		result.Success = false
		result.Message = fmt.Sprintf("重置支付状态失败: %v", err)
		return result, err
	}

	result.Success = true
	result.NewStatus = string(domain.PaymentStatusPending)
	result.Action = "retry_payment"
	result.Message = "支付已重置，可以重新发起支付"

	return result, nil
}

// AutoRecovery 自动恢复任务（定时任务调用）
func (s *PaymentRecoveryService) AutoRecovery(ctx context.Context) error {
	// 1. 处理待处理的支付
	_, err := s.ProcessPendingTasks(ctx, 50)
	if err != nil {
		return fmt.Errorf("处理待处理支付失败: %w", err)
	}

	// 2. 检查超时的处理中支付
	processingPayments, err := s.paymentRepo.ListByStatus(ctx, domain.PaymentStatusProcessing, 50)
	if err != nil {
		return fmt.Errorf("获取处理中支付失败: %w", err)
	}

	for _, payment := range processingPayments {
		// 处理超过30分钟的processing状态支付
		if time.Since(payment.CreatedAt) > 30*time.Minute {
			s.handlePendingPayment(ctx, payment)
		}
	}

	return nil
}
