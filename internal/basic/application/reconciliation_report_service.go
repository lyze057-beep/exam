package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// ReconciliationReportService 对账报表服务
type ReconciliationReportService struct {
	reconciliationRepo domain.ReconciliationRepository
	paymentRepo        PaymentRepository
}

// NewReconciliationReportService 创建对账报表服务
func NewReconciliationReportService(
	reconciliationRepo domain.ReconciliationRepository,
	paymentRepo PaymentRepository,
) *ReconciliationReportService {
	return &ReconciliationReportService{
		reconciliationRepo: reconciliationRepo,
		paymentRepo:        paymentRepo,
	}
}

// DailyReconciliationReport 每日对账报表
type DailyReconciliationReport struct {
	Date          string  `json:"date"`
	Channel       string  `json:"channel"`
	TotalOrders   int64   `json:"total_orders"`
	TotalAmount   float64 `json:"total_amount"`
	SuccessCount  int64   `json:"success_count"`
	SuccessAmount float64 `json:"success_amount"`
	RefundCount   int64   `json:"refund_count"`
	RefundAmount  float64 `json:"refund_amount"`
	FeeAmount     float64 `json:"fee_amount"`
	NetAmount     float64 `json:"net_amount"`
	MatchCount    int64   `json:"match_count"`
	MismatchCount int64   `json:"mismatch_count"`
	MissingCount  int64   `json:"missing_count"`
	ExtraCount    int64   `json:"extra_count"`
	Status        string  `json:"status"`
}

// PaymentChannelSummary 支付渠道汇总
type PaymentChannelSummary struct {
	Channel       string  `json:"channel"`
	TotalOrders   int64   `json:"total_orders"`
	TotalAmount   float64 `json:"total_amount"`
	SuccessCount  int64   `json:"success_count"`
	SuccessAmount float64 `json:"success_amount"`
	RefundCount   int64   `json:"refund_count"`
	RefundAmount  float64 `json:"refund_amount"`
}

// ReconciliationTrend 对账趋势
type ReconciliationTrend struct {
	Date          string  `json:"date"`
	TotalAmount   float64 `json:"total_amount"`
	SuccessAmount float64 `json:"success_amount"`
	RefundAmount  float64 `json:"refund_amount"`
	MismatchCount int64   `json:"mismatch_count"`
}

// MismatchDetail 不匹配明细
type MismatchDetail struct {
	ID             int64   `json:"id"`
	PaymentNo      string  `json:"payment_no"`
	OrderNo        string  `json:"order_no"`
	PlatformAmount float64 `json:"platform_amount"`
	ChannelAmount  float64 `json:"channel_amount"`
	Difference     float64 `json:"difference"`
	PlatformStatus string  `json:"platform_status"`
	ChannelStatus  string  `json:"channel_status"`
	MismatchType   string  `json:"mismatch_type"`
	CreatedAt      string  `json:"created_at"`
}

// GetDailyReport 获取每日对账报表
func (s *ReconciliationReportService) GetDailyReport(ctx context.Context, date string, channel string) (*DailyReconciliationReport, error) {
	reconciliation, err := s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
	if err != nil {
		return nil, err
	}

	return &DailyReconciliationReport{
		Date:          reconciliation.Date,
		Channel:       reconciliation.Channel,
		TotalOrders:   reconciliation.TotalOrders,
		TotalAmount:   float64(reconciliation.TotalAmount) / 100,
		SuccessCount:  reconciliation.SuccessCount,
		SuccessAmount: float64(reconciliation.SuccessAmount) / 100,
		RefundCount:   reconciliation.RefundCount,
		RefundAmount:  float64(reconciliation.RefundAmount) / 100,
		FeeAmount:     float64(reconciliation.FeeAmount) / 100,
		NetAmount:     float64(reconciliation.NetAmount) / 100,
		MatchCount:    reconciliation.MatchCount,
		MismatchCount: reconciliation.MismatchCount,
		MissingCount:  reconciliation.MissingCount,
		ExtraCount:    reconciliation.ExtraCount,
		Status:        reconciliation.Status,
	}, nil
}

// GetChannelSummary 获取支付渠道汇总
func (s *ReconciliationReportService) GetChannelSummary(ctx context.Context, startDate, endDate string) ([]*PaymentChannelSummary, error) {
	// 获取所有支付渠道
	channels := []string{"alipay", "wechat", "unionpay"}

	summaries := make([]*PaymentChannelSummary, 0, len(channels))
	for _, channel := range channels {
		summary, err := s.calculateChannelSummary(ctx, channel, startDate, endDate)
		if err != nil {
			continue
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// GetReconciliationTrend 获取对账趋势
func (s *ReconciliationReportService) GetReconciliationTrend(ctx context.Context, channel string, days int) ([]*ReconciliationTrend, error) {
	if days <= 0 {
		days = 30
	}
	if days > 90 {
		days = 90
	}

	trends := make([]*ReconciliationTrend, 0, days)
	endDate := time.Now()

	for i := 0; i < days; i++ {
		date := endDate.AddDate(0, 0, -i).Format("2006-01-02")

		reconciliation, err := s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
		if err != nil {
			// 如果没有对账记录，填充零值
			trends = append(trends, &ReconciliationTrend{
				Date:          date,
				TotalAmount:   0,
				SuccessAmount: 0,
				RefundAmount:  0,
				MismatchCount: 0,
			})
			continue
		}

		trends = append(trends, &ReconciliationTrend{
			Date:          reconciliation.Date,
			TotalAmount:   float64(reconciliation.TotalAmount) / 100,
			SuccessAmount: float64(reconciliation.SuccessAmount) / 100,
			RefundAmount:  float64(reconciliation.RefundAmount) / 100,
			MismatchCount: reconciliation.MismatchCount,
		})
	}

	// 反转顺序，从旧到新
	for i, j := 0, len(trends)-1; i < j; i, j = i+1, j-1 {
		trends[i], trends[j] = trends[j], trends[i]
	}

	return trends, nil
}

// GetMismatchDetails 获取不匹配明细
func (s *ReconciliationReportService) GetMismatchDetails(ctx context.Context, date string, channel string, page, size int) ([]*MismatchDetail, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	// 获取对账记录
	reconciliation, err := s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
	if err != nil {
		return nil, 0, err
	}

	// 获取对账明细
	details, err := s.reconciliationRepo.GetDetailsByReconciliationID(ctx, reconciliation.ID, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	// 获取总数
	total, err := s.reconciliationRepo.CountDetailsByReconciliationID(ctx, reconciliation.ID)
	if err != nil {
		return nil, 0, err
	}

	// 只返回不匹配的明细
	mismatchDetails := make([]*MismatchDetail, 0)
	for _, detail := range details {
		if detail.Status == "mismatch" || detail.Status == "missing" || detail.Status == "extra" {
			mismatchDetails = append(mismatchDetails, &MismatchDetail{
				ID:             detail.ID,
				PaymentNo:      detail.PaymentNo,
				OrderNo:        detail.OrderNo,
				PlatformAmount: float64(detail.PlatformAmount) / 100,
				ChannelAmount:  float64(detail.ChannelAmount) / 100,
				Difference:     float64(detail.Difference) / 100,
				PlatformStatus: detail.PlatformStatus,
				ChannelStatus:  detail.ChannelStatus,
				MismatchType:   detail.Status,
				CreatedAt:      detail.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
	}

	return mismatchDetails, total, nil
}

// ExportReconciliationReport 导出对账报表
func (s *ReconciliationReportService) ExportReconciliationReport(ctx context.Context, startDate, endDate, channel string) ([]byte, string, error) {
	// 生成CSV格式的报表
	var csvContent string

	// 表头
	csvContent = "日期,渠道,总订单数,总金额,成功笔数,成功金额,退款笔数,退款金额,手续费,净额,匹配笔数,不匹配笔数,缺失笔数,多余笔数,状态\n"

	// 获取日期范围内的对账记录
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		date := d.Format("2006-01-02")

		reconciliation, err := s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
		if err != nil {
			continue
		}

		csvContent += fmt.Sprintf("%s,%s,%d,%.2f,%d,%.2f,%d,%.2f,%.2f,%.2f,%d,%d,%d,%d,%s\n",
			reconciliation.Date,
			reconciliation.Channel,
			reconciliation.TotalOrders,
			float64(reconciliation.TotalAmount)/100,
			reconciliation.SuccessCount,
			float64(reconciliation.SuccessAmount)/100,
			reconciliation.RefundCount,
			float64(reconciliation.RefundAmount)/100,
			float64(reconciliation.FeeAmount)/100,
			float64(reconciliation.NetAmount)/100,
			reconciliation.MatchCount,
			reconciliation.MismatchCount,
			reconciliation.MissingCount,
			reconciliation.ExtraCount,
			reconciliation.Status,
		)
	}

	filename := fmt.Sprintf("reconciliation_report_%s_%s_%s.csv", channel, startDate, endDate)
	return []byte(csvContent), filename, nil
}

// calculateChannelSummary 计算渠道汇总
func (s *ReconciliationReportService) calculateChannelSummary(ctx context.Context, channel, startDate, endDate string) (*PaymentChannelSummary, error) {
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	summary := &PaymentChannelSummary{
		Channel: channel,
	}

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		date := d.Format("2006-01-02")

		reconciliation, err := s.reconciliationRepo.GetByDateAndChannel(ctx, date, channel)
		if err != nil {
			continue
		}

		summary.TotalOrders += reconciliation.TotalOrders
		summary.TotalAmount += float64(reconciliation.TotalAmount) / 100
		summary.SuccessCount += reconciliation.SuccessCount
		summary.SuccessAmount += float64(reconciliation.SuccessAmount) / 100
		summary.RefundCount += reconciliation.RefundCount
		summary.RefundAmount += float64(reconciliation.RefundAmount) / 100
	}

	return summary, nil
}
