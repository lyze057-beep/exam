package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// DriverComplaintAppService 司机举报应用服务
type DriverComplaintAppService struct {
	complaintRepo  domain.DriverComplaintRepository
	orderRepo      domain.OrderRepository
	paymentApp     *PaymentAppService // 注意：将来可能需要注入PaymentRepository
	walletApp      *WalletAppService  // 注意：将来可能需要注入WalletRepository
	eventPublisher EventPublisher
}

// NewDriverComplaintAppService 创建司机举报应用服务
func NewDriverComplaintAppService(
	complaintRepo domain.DriverComplaintRepository,
	orderRepo domain.OrderRepository,
	paymentApp *PaymentAppService,
	walletApp *WalletAppService,
	eventPublisher EventPublisher,
) *DriverComplaintAppService {
	return &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		paymentApp:     paymentApp,
		walletApp:      walletApp,
		eventPublisher: eventPublisher,
	}
}

// CreateComplaintRequest 创建举报请求
type CreateComplaintRequest struct {
	OrderID       int64  `json:"order_id"`       // 订单ID
	PassengerID   int64  `json:"passenger_id"`   // 乘客ID
	ComplaintType string `json:"complaint_type"` // 举报类型
	Reason        string `json:"reason"`         // 举报原因
	Evidence      string `json:"evidence"`       // 证据（URL逗号分隔）
	RefundAmount  int64  `json:"refund_amount"`  // 申请退款金额（分）
}

// ApproveComplaintRequest 批准举报请求
type ApproveComplaintRequest struct {
	ComplaintID    int64  `json:"complaint_id"`    // 举报ID
	ReviewerID     int64  `json:"reviewer_id"`     // 审核人ID
	ApprovedAmount int64  `json:"approved_amount"` // 批准退款金额（分）
	ReviewReason   string `json:"review_reason"`   // 审核意见
}

// RefundComplaintRequest 执行退款请求
type RefundComplaintRequest struct {
	ComplaintID int64  `json:"complaint_id"` // 举报ID
	RefundNo    string `json:"refund_no"`    // 退款单号
	Reason      string `json:"reason"`       // 退款原因
}

// ComplaintDTO 举报DTO
type ComplaintDTO struct {
	ID              int64      `json:"id"`
	ComplaintNo     string     `json:"complaint_no"`
	OrderID         int64      `json:"order_id"`
	OrderNo         string     `json:"order_no"`
	PassengerID     int64      `json:"passenger_id"`
	DriverID        int64      `json:"driver_id"`
	ComplaintType   string     `json:"complaint_type"`
	Reason          string     `json:"reason"`
	Evidence        string     `json:"evidence"`
	RefundAmount    float64    `json:"refund_amount"`   // 元
	ApprovedAmount  float64    `json:"approved_amount"` // 元
	RefundedAmount  float64    `json:"refunded_amount"` // 元
	Status          string     `json:"status"`
	Priority        string     `json:"priority"`
	ReviewedBy      int64      `json:"reviewed_by"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	ReviewReason    string     `json:"review_reason"`
	RefundPaymentNo string     `json:"refund_payment_no"`
	RefundedAt      *time.Time `json:"refunded_at"`
	Remarks         string     `json:"remarks"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CreateComplaint 创建举报
// 返回举报信息，包括生成的举报编号
func (s *DriverComplaintAppService) CreateComplaint(ctx context.Context, req *CreateComplaintRequest) (*ComplaintDTO, error) {
	// 参数验证
	if req.OrderID == 0 || req.PassengerID == 0 {
		return nil, errors.New("invalid parameters: order_id and passenger_id required")
	}
	if req.ComplaintType == "" || req.Reason == "" {
		return nil, errors.New("invalid parameters: complaint_type and reason required")
	}
	if req.RefundAmount <= 0 {
		return nil, errors.New("invalid parameters: refund_amount must be greater than 0")
	}

	// 获取订单，验证订单和乘客信息
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return nil, errors.New("order not found")
	}
	if order.PassengerID != req.PassengerID {
		return nil, errors.New("permission denied: not your order")
	}
	// 只允许已完成或已取消的订单创建举报
	if order.Status != domain.OrderStatusCompleted && order.Status != domain.OrderStatusCancelled {
		return nil, errors.New("complaint can only be created for completed or cancelled orders")
	}

	// 检查是否已存在该订单的举报
	existingComplaints, err := s.complaintRepo.ListByOrderID(ctx, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing complaints: %w", err)
	}
	for _, c := range existingComplaints {
		// 同一订单同一状态只能有一个待审核的举报
		if c.Status == domain.ComplaintStatusPending {
			return nil, domain.ErrComplaintAlreadyExists
		}
	}

	// 验证举报金额不超过订单费用
	if req.RefundAmount > order.FareCents {
		return nil, errors.New("refund amount cannot exceed order fare")
	}

	// 创建举报
	now := time.Now()
	complaintNo := generateComplaintNo()
	complaint := &domain.DriverComplaint{
		ComplaintNo:   complaintNo,
		OrderID:       req.OrderID,
		OrderNo:       order.OrderNo,
		PassengerID:   req.PassengerID,
		DriverID:      order.DriverID,
		ComplaintType: req.ComplaintType,
		Reason:        req.Reason,
		Evidence:      req.Evidence,
		RefundAmount:  req.RefundAmount,
		Status:        domain.ComplaintStatusPending,
		Priority:      "normal", // 默认优先级
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.complaintRepo.Save(ctx, complaint); err != nil {
		return nil, fmt.Errorf("failed to save complaint: %w", err)
	}

	// 发布举报创建事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishDriverComplaintCreated(ctx, complaint.ID, complaintNo, req.OrderID, req.PassengerID, order.DriverID, req.RefundAmount)
	}

	return s.toComplaintDTO(complaint), nil
}

// GetComplaint 获取举报详情
func (s *DriverComplaintAppService) GetComplaint(ctx context.Context, complaintID int64) (*ComplaintDTO, error) {
	complaint, err := s.complaintRepo.GetByID(ctx, complaintID)
	if err != nil {
		return nil, err
	}
	if complaint == nil {
		return nil, domain.ErrComplaintNotFound
	}
	return s.toComplaintDTO(complaint), nil
}

// GetComplaintByNo 通过举报编号获取举报
func (s *DriverComplaintAppService) GetComplaintByNo(ctx context.Context, complaintNo string) (*ComplaintDTO, error) {
	complaint, err := s.complaintRepo.GetByComplaintNo(ctx, complaintNo)
	if err != nil {
		return nil, err
	}
	if complaint == nil {
		return nil, domain.ErrComplaintNotFound
	}
	return s.toComplaintDTO(complaint), nil
}

// ApproveComplaint 批准举报
// 批准后可以执行退款
func (s *DriverComplaintAppService) ApproveComplaint(ctx context.Context, req *ApproveComplaintRequest) (*ComplaintDTO, error) {
	complaint, err := s.complaintRepo.GetByID(ctx, req.ComplaintID)
	if err != nil {
		return nil, err
	}
	if complaint == nil {
		return nil, domain.ErrComplaintNotFound
	}

	// 调用domain方法进行批准
	if err := complaint.Approve(req.ReviewerID, req.ApprovedAmount, req.ReviewReason); err != nil {
		return nil, err
	}

	// 保存更新
	if err := s.complaintRepo.Update(ctx, complaint); err != nil {
		return nil, fmt.Errorf("failed to update complaint: %w", err)
	}

	// 发布举报批准事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishDriverComplaintApproved(ctx, complaint.ID, complaint.ComplaintNo, req.ApprovedAmount)
	}

	return s.toComplaintDTO(complaint), nil
}

// RejectComplaint 拒绝举报
func (s *DriverComplaintAppService) RejectComplaint(ctx context.Context, complaintID int64, reviewerID int64, reason string) (*ComplaintDTO, error) {
	complaint, err := s.complaintRepo.GetByID(ctx, complaintID)
	if err != nil {
		return nil, err
	}
	if complaint == nil {
		return nil, domain.ErrComplaintNotFound
	}

	// 调用domain方法进行拒绝
	if err := complaint.Reject(reviewerID, reason); err != nil {
		return nil, err
	}

	// 保存更新
	if err := s.complaintRepo.Update(ctx, complaint); err != nil {
		return nil, fmt.Errorf("failed to update complaint: %w", err)
	}

	// 发布举报拒绝事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishDriverComplaintRejected(ctx, complaint.ID, complaint.ComplaintNo)
	}

	return s.toComplaintDTO(complaint), nil
}

// ProcessRefund 处理退款
// 需要批准的举报才能执行退款
// 实际退款金额为批准金额
func (s *DriverComplaintAppService) ProcessRefund(ctx context.Context, req *RefundComplaintRequest) (*ComplaintDTO, error) {
	complaint, err := s.complaintRepo.GetByID(ctx, req.ComplaintID)
	if err != nil {
		return nil, err
	}
	if complaint == nil {
		return nil, domain.ErrComplaintNotFound
	}

	// 检查是否已批准
	if !complaint.CanRefund() {
		return nil, errors.New("complaint must be approved before refunding")
	}

	// 获取订单信息（获取乘客钱包等信息）
	order, err := s.orderRepo.GetByID(ctx, complaint.OrderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return nil, errors.New("order not found")
	}

	// 执行退款
	// 这里将发起一个支付退款或钱包入账
	// 为了简化，我们直接调用钱包服务进行退款
	if s.walletApp != nil {
		refundReq := &WalletRefundRequest{
			UserID:      order.PassengerID,
			Amount:      complaint.ApprovedAmount,
			OrderNo:     order.OrderNo,
			PaymentNo:   req.RefundNo,
			Description: fmt.Sprintf("Driver complaint refund: %s", req.Reason),
		}

		// 执行退款（返回交易信息）
		trans, err := s.walletApp.Refund(ctx, refundReq)
		if err != nil {
			return nil, fmt.Errorf("failed to process refund: %w", err)
		}

		// 更新举报信息
		// 在domain模型中标记为已退款
		if err := complaint.MarkAsRefunded(req.RefundNo, complaint.ApprovedAmount); err != nil {
			return nil, err
		}

		// 记录退款支付ID（如果返回的交易中有）
		if trans != nil && trans.ID > 0 {
			complaint.RefundPaymentID = trans.ID
		}
	} else {
		// 如果没有钱包服务，至少标记为已退款
		if err := complaint.MarkAsRefunded(req.RefundNo, complaint.ApprovedAmount); err != nil {
			return nil, err
		}
	}

	// 保存更新
	if err := s.complaintRepo.Update(ctx, complaint); err != nil {
		return nil, fmt.Errorf("failed to update complaint: %w", err)
	}

	// 发布退款完成事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishDriverComplaintRefunded(ctx, complaint.ID, complaint.ComplaintNo, complaint.ApprovedAmount)
	}

	return s.toComplaintDTO(complaint), nil
}

// CancelComplaint 取消举报
// 只能取消待审核或已拒绝的举报
func (s *DriverComplaintAppService) CancelComplaint(ctx context.Context, complaintID int64, reason string) (*ComplaintDTO, error) {
	complaint, err := s.complaintRepo.GetByID(ctx, complaintID)
	if err != nil {
		return nil, err
	}
	if complaint == nil {
		return nil, domain.ErrComplaintNotFound
	}

	// 调用domain方法进行取消
	if err := complaint.Cancel(reason); err != nil {
		return nil, err
	}

	// 保存更新
	if err := s.complaintRepo.Update(ctx, complaint); err != nil {
		return nil, fmt.Errorf("failed to update complaint: %w", err)
	}

	// 发布举报取消事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishDriverComplaintCancelled(ctx, complaint.ID, complaint.ComplaintNo)
	}

	return s.toComplaintDTO(complaint), nil
}

// ListPassengerComplaints 获取乘客的举报列表
func (s *DriverComplaintAppService) ListPassengerComplaints(ctx context.Context, passengerID int64, page, size int) ([]*ComplaintDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	offset := (page - 1) * size
	complaints, err := s.complaintRepo.ListByPassenger(ctx, passengerID, offset, size)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list complaints: %w", err)
	}

	// 获取总数（用于分页）
	total, err := s.complaintRepo.CountByStatus(ctx, domain.ComplaintStatusPending)
	if err != nil {
		total = 0
	}

	dtos := make([]*ComplaintDTO, 0, len(complaints))
	for _, c := range complaints {
		dtos = append(dtos, s.toComplaintDTO(c))
	}

	return dtos, total, nil
}

// ListDriverComplaints 获取对司机的举报列表
func (s *DriverComplaintAppService) ListDriverComplaints(ctx context.Context, driverID int64, page, size int) ([]*ComplaintDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	offset := (page - 1) * size
	complaints, err := s.complaintRepo.ListByDriver(ctx, driverID, offset, size)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list complaints: %w", err)
	}

	dtos := make([]*ComplaintDTO, 0, len(complaints))
	for _, c := range complaints {
		dtos = append(dtos, s.toComplaintDTO(c))
	}

	return dtos, int64(len(dtos)), nil
}

// ListPendingComplaints 获取待审核的举报列表（用于管理后台）
func (s *DriverComplaintAppService) ListPendingComplaints(ctx context.Context, page, size int) ([]*ComplaintDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	offset := (page - 1) * size
	complaints, err := s.complaintRepo.ListPending(ctx, offset, size)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list pending complaints: %w", err)
	}

	total, err := s.complaintRepo.CountByStatus(ctx, domain.ComplaintStatusPending)
	if err != nil {
		total = 0
	}

	dtos := make([]*ComplaintDTO, 0, len(complaints))
	for _, c := range complaints {
		dtos = append(dtos, s.toComplaintDTO(c))
	}

	return dtos, total, nil
}

// GetComplaintStatistics 获取举报统计信息
func (s *DriverComplaintAppService) GetComplaintStatistics(ctx context.Context, driverID int64) (map[string]interface{}, error) {
	// 获取各状态的数量
	pendingCount, _ := s.complaintRepo.CountByStatus(ctx, domain.ComplaintStatusPending)
	approvedCount, _ := s.complaintRepo.CountByStatus(ctx, domain.ComplaintStatusApproved)
	rejectedCount, _ := s.complaintRepo.CountByStatus(ctx, domain.ComplaintStatusRejected)
	refundedCount, _ := s.complaintRepo.CountByStatus(ctx, domain.ComplaintStatusRefunded)

	// 获取对该司机的举报数
	driverPendingCount, _ := s.complaintRepo.CountByDriver(ctx, driverID, domain.ComplaintStatusPending)
	driverRefundedCount, _ := s.complaintRepo.CountByDriver(ctx, driverID, domain.ComplaintStatusRefunded)

	return map[string]interface{}{
		"total_pending":   pendingCount,
		"total_approved":  approvedCount,
		"total_rejected":  rejectedCount,
		"total_refunded":  refundedCount,
		"driver_pending":  driverPendingCount,
		"driver_refunded": driverRefundedCount,
	}, nil
}

// toComplaintDTO 转换为DTO
func (s *DriverComplaintAppService) toComplaintDTO(complaint *domain.DriverComplaint) *ComplaintDTO {
	return &ComplaintDTO{
		ID:              complaint.ID,
		ComplaintNo:     complaint.ComplaintNo,
		OrderID:         complaint.OrderID,
		OrderNo:         complaint.OrderNo,
		PassengerID:     complaint.PassengerID,
		DriverID:        complaint.DriverID,
		ComplaintType:   complaint.ComplaintType,
		Reason:          complaint.Reason,
		Evidence:        complaint.Evidence,
		RefundAmount:    centToYuan(complaint.RefundAmount),
		ApprovedAmount:  centToYuan(complaint.ApprovedAmount),
		RefundedAmount:  centToYuan(complaint.RefundedAmount),
		Status:          complaint.Status.String(),
		Priority:        complaint.Priority,
		ReviewedBy:      complaint.ReviewedBy,
		ReviewedAt:      complaint.ReviewedAt,
		ReviewReason:    complaint.ReviewReason,
		RefundPaymentNo: complaint.RefundPaymentNo,
		RefundedAt:      complaint.RefundedAt,
		Remarks:         complaint.Remarks,
		CreatedAt:       complaint.CreatedAt,
		UpdatedAt:       complaint.UpdatedAt,
	}
}

// 辅助函数：生成举报编号
func generateComplaintNo() string {
	return fmt.Sprintf("CPLNT%v%04d", time.Now().Unix(), time.Now().Nanosecond()%10000)
}

// 辅助函数：分转元
func centToYuan(cent int64) float64 {
	return float64(cent) / 100.0
}
