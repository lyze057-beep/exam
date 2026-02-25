package application

import (
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"6/work/exam/internal/basic/domain"
)

// ReconciliationService 对账服务
type ReconciliationService struct {
	reconciliationRepo ReconciliationRepository
	paymentRepo        PaymentRepository
	gateway            PaymentGateway
}

// NewReconciliationService 创建对账服务
func NewReconciliationService(
	reconciliationRepo ReconciliationRepository,
	paymentRepo PaymentRepository,
	gateway PaymentGateway,
) *ReconciliationService {
	return &ReconciliationService{
		reconciliationRepo: reconciliationRepo,
		paymentRepo:        paymentRepo,
		gateway:            gateway,
	}
}

// Reconcile 执行对账
func (s *ReconciliationService) Reconcile(ctx context.Context, date string, channel string) (*domain.Reconciliation, error) {
	// 检查是否已对账
	existing, err := s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
	if err == nil && existing != nil {
		return existing, nil
	}

	// 创建对账记录
	reconciliation := &domain.Reconciliation{
		Date:      date,
		Channel:   channel,
		Status:    "processing",
		StartedAt: time.Now(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.reconciliationRepo.Save(ctx, reconciliation); err != nil {
		return nil, err
	}

	// 获取平台支付数据
	platformPayments, err := s.paymentRepo.GetPaymentsByDate(ctx, date, channel)
	if err != nil {
		reconciliation.Status = "failed"
		reconciliation.ErrorMsg = err.Error()
		s.reconciliationRepo.Update(ctx, reconciliation)
		return nil, err
	}

	// 下载渠道对账单
	billResult, err := s.gateway.DownloadBill(ctx, date)
	if err != nil {
		reconciliation.Status = "failed"
		reconciliation.ErrorMsg = err.Error()
		s.reconciliationRepo.Update(ctx, reconciliation)
		return nil, err
	}

	// 解析渠道对账单
	channelPayments, err := s.parseBill(billResult.FileContent)
	if err != nil {
		reconciliation.Status = "failed"
		reconciliation.ErrorMsg = err.Error()
		s.reconciliationRepo.Update(ctx, reconciliation)
		return nil, err
	}

	// 执行对账
	result := s.doReconcile(platformPayments, channelPayments)

	// 更新对账结果
	reconciliation.TotalOrders = result.TotalOrders
	reconciliation.TotalAmount = result.TotalAmount
	reconciliation.SuccessCount = result.SuccessCount
	reconciliation.SuccessAmount = result.SuccessAmount
	reconciliation.RefundCount = result.RefundCount
	reconciliation.RefundAmount = result.RefundAmount
	reconciliation.FeeAmount = result.FeeAmount
	reconciliation.NetAmount = result.NetAmount
	reconciliation.MatchCount = result.MatchCount
	reconciliation.MismatchCount = result.MismatchCount
	reconciliation.MissingCount = result.MissingCount
	reconciliation.ExtraCount = result.ExtraCount
	reconciliation.Status = result.Status
	reconciliation.FileURL = billResult.FileURL
	now := time.Now()
	reconciliation.CompletedAt = &now
	reconciliation.UpdatedAt = now

	if err := s.reconciliationRepo.Update(ctx, reconciliation); err != nil {
		return nil, err
	}

	// 保存对账明细
	for _, detail := range result.Details {
		detail.ReconciliationID = reconciliation.ID
		if err := s.reconciliationRepo.SaveDetail(ctx, detail); err != nil {
			// 记录错误但继续
			continue
		}
	}

	return reconciliation, nil
}

// ReconcileResult 对账结果
type ReconcileResult struct {
	TotalOrders   int64
	TotalAmount   int64
	SuccessCount  int64
	SuccessAmount int64
	RefundCount   int64
	RefundAmount  int64
	FeeAmount     int64
	NetAmount     int64
	MatchCount    int64
	MismatchCount int64
	MissingCount  int64
	ExtraCount    int64
	Status        string
	Details       []*domain.ReconciliationDetail
}

// ChannelPayment 渠道支付记录
type ChannelPayment struct {
	ThirdPartyNo string
	PaymentNo    string
	OrderID      int64
	Amount       int64
	Status       string
	PaidAt       time.Time
	Fee          int64
}

// parseBill 解析对账单
func (s *ReconciliationService) parseBill(content []byte) ([]*ChannelPayment, error) {
	// 简化实现，实际应该根据渠道格式解析
	// 这里假设是CSV格式
	reader := csv.NewReader(strings.NewReader(string(content)))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var payments []*ChannelPayment
	// 跳过表头
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) < 5 {
			continue
		}

		amount, _ := strconv.ParseInt(record[3], 10, 64)
		fee, _ := strconv.ParseInt(record[5], 10, 64)

		payments = append(payments, &ChannelPayment{
			ThirdPartyNo: record[0],
			PaymentNo:    record[1],
			OrderID:      0, // 需要从记录中解析
			Amount:       amount,
			Status:       record[4],
			Fee:          fee,
		})
	}

	return payments, nil
}

// doReconcile 执行对账逻辑
func (s *ReconciliationService) doReconcile(platformPayments []*domain.Payment, channelPayments []*ChannelPayment) *ReconcileResult {
	result := &ReconcileResult{
		Details: make([]*domain.ReconciliationDetail, 0),
	}

	// 构建平台支付Map
	platformMap := make(map[string]*domain.Payment)
	for _, p := range platformPayments {
		platformMap[p.PaymentNo] = p
		result.TotalOrders++
		result.TotalAmount += p.Amount
		if p.Status == domain.PaymentStatusPaid {
			result.SuccessCount++
			result.SuccessAmount += p.Amount
		}
		if p.Status == domain.PaymentStatusRefunded || p.Status == domain.PaymentStatusPartialRefunded {
			result.RefundCount++
			result.RefundAmount += p.RefundAmount
		}
	}

	// 构建渠道支付Map
	channelMap := make(map[string]*ChannelPayment)
	for _, p := range channelPayments {
		channelMap[p.PaymentNo] = p
		result.FeeAmount += p.Fee
	}

	// 匹配平台数据
	for paymentNo, platformPayment := range platformMap {
		channelPayment, exists := channelMap[paymentNo]
		if !exists {
			// 平台有，渠道没有 - 缺失
			result.MissingCount++
			detail := &domain.ReconciliationDetail{
				PaymentNo:    paymentNo,
				OrderID:      platformPayment.OrderID,
				Amount:       platformPayment.Amount,
				Status:       "missing",
				DiffReason:   "payment exists in platform but not in channel",
				PlatformData: s.paymentToJSON(platformPayment),
				CreatedAt:    time.Now(),
			}
			result.Details = append(result.Details, detail)
			continue
		}

		// 检查金额是否匹配
		if platformPayment.Amount != channelPayment.Amount {
			// 金额不匹配
			result.MismatchCount++
			detail := &domain.ReconciliationDetail{
				PaymentNo:    paymentNo,
				ThirdPartyNo: channelPayment.ThirdPartyNo,
				OrderID:      platformPayment.OrderID,
				Amount:       platformPayment.Amount,
				Status:       "mismatched",
				DiffReason:   fmt.Sprintf("amount mismatch: platform=%d, channel=%d", platformPayment.Amount, channelPayment.Amount),
				PlatformData: s.paymentToJSON(platformPayment),
				ChannelData:  s.channelPaymentToJSON(channelPayment),
				CreatedAt:    time.Now(),
			}
			result.Details = append(result.Details, detail)
		} else {
			// 匹配成功
			result.MatchCount++
			detail := &domain.ReconciliationDetail{
				PaymentNo:    paymentNo,
				ThirdPartyNo: channelPayment.ThirdPartyNo,
				OrderID:      platformPayment.OrderID,
				Amount:       platformPayment.Amount,
				Status:       "matched",
				PlatformData: s.paymentToJSON(platformPayment),
				ChannelData:  s.channelPaymentToJSON(channelPayment),
				CreatedAt:    time.Now(),
			}
			result.Details = append(result.Details, detail)
		}
	}

	// 检查渠道多余数据
	for paymentNo, channelPayment := range channelMap {
		if _, exists := platformMap[paymentNo]; !exists {
			// 渠道有，平台没有 - 多余
			result.ExtraCount++
			detail := &domain.ReconciliationDetail{
				PaymentNo:    paymentNo,
				ThirdPartyNo: channelPayment.ThirdPartyNo,
				Amount:       channelPayment.Amount,
				Status:       "extra",
				DiffReason:   "payment exists in channel but not in platform",
				ChannelData:  s.channelPaymentToJSON(channelPayment),
				CreatedAt:    time.Now(),
			}
			result.Details = append(result.Details, detail)
		}
	}

	// 计算净额
	result.NetAmount = result.SuccessAmount - result.RefundAmount - result.FeeAmount

	// 判断对账状态
	if result.MismatchCount == 0 && result.MissingCount == 0 && result.ExtraCount == 0 {
		result.Status = "success"
	} else {
		result.Status = "partial"
	}

	return result
}

// paymentToJSON 将支付记录转为JSON字符串（简化）
func (s *ReconciliationService) paymentToJSON(p *domain.Payment) string {
	return fmt.Sprintf(`{"id":%d,"payment_no":"%s","amount":%d,"status":"%s"}`,
		p.ID, p.PaymentNo, p.Amount, p.Status)
}

// channelPaymentToJSON 将渠道支付记录转为JSON字符串（简化）
func (s *ReconciliationService) channelPaymentToJSON(p *ChannelPayment) string {
	return fmt.Sprintf(`{"third_party_no":"%s","payment_no":"%s","amount":%d,"status":"%s"}`,
		p.ThirdPartyNo, p.PaymentNo, p.Amount, p.Status)
}

// GetReconciliation 获取对账记录
func (s *ReconciliationService) GetReconciliation(ctx context.Context, id int64) (*domain.Reconciliation, error) {
	return s.reconciliationRepo.GetByID(ctx, id)
}

// GetReconciliationByDate 根据日期获取对账记录
func (s *ReconciliationService) GetReconciliationByDate(ctx context.Context, date, channel string) (*domain.Reconciliation, error) {
	return s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
}

// GetReconciliationStatistics 获取对账统计
func (s *ReconciliationService) GetReconciliationStatistics(ctx context.Context, startDate, endDate string) (*ReconciliationStatistics, error) {
	// 简化实现，实际应该查询数据库
	return &ReconciliationStatistics{}, nil
}

// ReconciliationStatistics 对账统计
type ReconciliationStatistics struct {
	TotalReconciliations int64
	SuccessCount         int64
	PartialCount         int64
	FailedCount          int64
	TotalAmount          int64
	MismatchAmount       int64
}

// AutoReconcile 自动对账（定时任务调用）
func (s *ReconciliationService) AutoReconcile(ctx context.Context) error {
	// 获取昨天的日期
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	// 对账所有渠道
	channels := []string{"wechat", "alipay"}
	for _, channel := range channels {
		_, err := s.Reconcile(ctx, yesterday, channel)
		if err != nil {
			// 记录错误但继续
			continue
		}
	}

	return nil
}
