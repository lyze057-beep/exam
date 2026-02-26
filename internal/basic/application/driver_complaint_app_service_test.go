package application

import (
	"context"
	"fmt"
	"testing"
	"time"

	"6/work/exam/internal/basic/domain"
)

// in-memory complaint repo for tests
type memComplaintRepo struct {
	store map[int64]*domain.DriverComplaint
	next  int64
}

func newMemComplaintRepo() *memComplaintRepo {
	return &memComplaintRepo{store: map[int64]*domain.DriverComplaint{}, next: 1}
}

func (r *memComplaintRepo) Save(ctx context.Context, c *domain.DriverComplaint) error {
	c.ID = r.next
	r.next++
	r.store[c.ID] = c
	return nil
}

func (r *memComplaintRepo) Update(ctx context.Context, c *domain.DriverComplaint) error {
	if _, ok := r.store[c.ID]; !ok {
		return fmt.Errorf("complaint not found")
	}
	r.store[c.ID] = c
	return nil
}

func (r *memComplaintRepo) GetByID(ctx context.Context, id int64) (*domain.DriverComplaint, error) {
	if c, ok := r.store[id]; ok {
		return c, nil
	}
	return nil, nil
}

func (r *memComplaintRepo) GetByComplaintNo(ctx context.Context, complaintNo string) (*domain.DriverComplaint, error) {
	for _, c := range r.store {
		if c.ComplaintNo == complaintNo {
			return c, nil
		}
	}
	return nil, nil
}

func (r *memComplaintRepo) ListByPassenger(ctx context.Context, passengerID int64, offset, limit int) ([]*domain.DriverComplaint, error) {
	var result []*domain.DriverComplaint
	for _, c := range r.store {
		if c.PassengerID == passengerID {
			result = append(result, c)
		}
	}
	// 简化分页
	if offset < len(result) {
		end := offset + limit
		if end > len(result) {
			end = len(result)
		}
		return result[offset:end], nil
	}
	return []*domain.DriverComplaint{}, nil
}

func (r *memComplaintRepo) ListByDriver(ctx context.Context, driverID int64, offset, limit int) ([]*domain.DriverComplaint, error) {
	var result []*domain.DriverComplaint
	for _, c := range r.store {
		if c.DriverID == driverID {
			result = append(result, c)
		}
	}
	if offset < len(result) {
		end := offset + limit
		if end > len(result) {
			end = len(result)
		}
		return result[offset:end], nil
	}
	return []*domain.DriverComplaint{}, nil
}

func (r *memComplaintRepo) ListByOrderID(ctx context.Context, orderID int64) ([]*domain.DriverComplaint, error) {
	var result []*domain.DriverComplaint
	for _, c := range r.store {
		if c.OrderID == orderID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (r *memComplaintRepo) ListByStatus(ctx context.Context, status domain.ComplaintStatus, offset, limit int) ([]*domain.DriverComplaint, error) {
	var result []*domain.DriverComplaint
	for _, c := range r.store {
		if c.Status == status {
			result = append(result, c)
		}
	}
	if offset < len(result) {
		end := offset + limit
		if end > len(result) {
			end = len(result)
		}
		return result[offset:end], nil
	}
	return []*domain.DriverComplaint{}, nil
}

func (r *memComplaintRepo) ListPending(ctx context.Context, offset, limit int) ([]*domain.DriverComplaint, error) {
	return r.ListByStatus(ctx, domain.ComplaintStatusPending, offset, limit)
}

func (r *memComplaintRepo) ListByDateRange(ctx context.Context, startDate, endDate time.Time, status domain.ComplaintStatus) ([]*domain.DriverComplaint, error) {
	var result []*domain.DriverComplaint
	for _, c := range r.store {
		if (c.CreatedAt.After(startDate) || c.CreatedAt.Equal(startDate)) &&
			(c.CreatedAt.Before(endDate) || c.CreatedAt.Equal(endDate)) &&
			c.Status == status {
			result = append(result, c)
		}
	}
	return result, nil
}

func (r *memComplaintRepo) CountByStatus(ctx context.Context, status domain.ComplaintStatus) (int64, error) {
	count := 0
	for _, c := range r.store {
		if c.Status == status {
			count++
		}
	}
	return int64(count), nil
}

func (r *memComplaintRepo) CountByDriver(ctx context.Context, driverID int64, status domain.ComplaintStatus) (int64, error) {
	count := 0
	for _, c := range r.store {
		if c.DriverID == driverID && c.Status == status {
			count++
		}
	}
	return int64(count), nil
}

// mock event publisher
type mockEventPublisher struct {
	events []string
}

func newMockEventPublisher() *mockEventPublisher {
	return &mockEventPublisher{events: []string{}}
}

func (m *mockEventPublisher) PublishDriverComplaintCreated(ctx context.Context, complaintID int64, complaintNo string, orderID int64, passengerID int64, driverID int64, refundAmount int64) error {
	m.events = append(m.events, fmt.Sprintf("driver_complaint_created: %s", complaintNo))
	return nil
}

func (m *mockEventPublisher) PublishDriverComplaintApproved(ctx context.Context, complaintID int64, complaintNo string, approvedAmount int64) error {
	m.events = append(m.events, fmt.Sprintf("driver_complaint_approved: %s", complaintNo))
	return nil
}

func (m *mockEventPublisher) PublishDriverComplaintRejected(ctx context.Context, complaintID int64, complaintNo string) error {
	m.events = append(m.events, fmt.Sprintf("driver_complaint_rejected: %s", complaintNo))
	return nil
}

func (m *mockEventPublisher) PublishDriverComplaintRefunded(ctx context.Context, complaintID int64, complaintNo string, refundedAmount int64) error {
	m.events = append(m.events, fmt.Sprintf("driver_complaint_refunded: %s", complaintNo))
	return nil
}

func (m *mockEventPublisher) PublishDriverComplaintCancelled(ctx context.Context, complaintID int64, complaintNo string) error {
	m.events = append(m.events, fmt.Sprintf("driver_complaint_cancelled: %s", complaintNo))
	return nil
}

// TestCreateComplaint_Success 测试成功创建举报
func TestCreateComplaint_Success(t *testing.T) {
	// 准备数据
	orderRepo := newMemRepo()
	complaintRepo := newMemComplaintRepo()
	eventPub := newMockEventPublisher()

	// 创建一个已完成的订单
	ctx := context.Background()
	order, _ := orderRepo.Create(ctx, &domain.Order{
		PassengerID: 11,
		DriverID:    22,
		From:        "A",
		To:          "B",
		FareCents:   5000, // 50元
		Status:      domain.OrderStatusCompleted,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})

	// 创建一个订单用于后续查询（使用memRepo的Create返回值）
	order = &domain.Order{
		ID:          1,
		PassengerID: 11,
		DriverID:    22,
		From:        "A",
		To:          "B",
		FareCents:   5000,
		Status:      domain.OrderStatusCompleted,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	orderRepo.Create(ctx, order)

	// 创建应用服务
	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	// 创建举报
	req := &CreateComplaintRequest{
		OrderID:       1,
		PassengerID:   11,
		ComplaintType: "safety",
		Reason:        "Unsafe driving behavior",
		Evidence:      "https://example.com/video1.mp4",
		RefundAmount:  2000, // 申请20元退款
	}

	result, err := complaintService.CreateComplaint(ctx, req)
	if err != nil {
		t.Fatalf("CreateComplaint failed: %v", err)
	}

	// 验证结果
	if result == nil {
		t.Fatal("result is nil")
	}
	if result.OrderID != 1 {
		t.Errorf("OrderID mismatch: expected 1, got %d", result.OrderID)
	}
	if result.PassengerID != 11 {
		t.Errorf("PassengerID mismatch: expected 11, got %d", result.PassengerID)
	}
	if result.DriverID != 22 {
		t.Errorf("DriverID mismatch: expected 22, got %d", result.DriverID)
	}
	if result.ComplaintType != "safety" {
		t.Errorf("ComplaintType mismatch: expected 'safety', got %s", result.ComplaintType)
	}
	if result.Status != "PENDING" {
		t.Errorf("Status mismatch: expected 'PENDING', got %s", result.Status)
	}
	if result.RefundAmount != 20.0 {
		t.Errorf("RefundAmount mismatch: expected 20.0, got %v", result.RefundAmount)
	}

	// 验证事件发布
	if len(eventPub.events) == 0 {
		t.Fatal("No events published")
	}
	if eventPub.events[0] != fmt.Sprintf("driver_complaint_created: %s", result.ComplaintNo) {
		t.Errorf("Event mismatch: %s", eventPub.events[0])
	}
}

// TestCreateComplaint_InvalidOrder 测试用无效订单创建举报
func TestCreateComplaint_InvalidOrder(t *testing.T) {
	orderRepo := newMemRepo()
	complaintRepo := newMemComplaintRepo()
	eventPub := newMockEventPublisher()

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()
	req := &CreateComplaintRequest{
		OrderID:       999, // 不存在的订单
		PassengerID:   11,
		ComplaintType: "safety",
		Reason:        "Unsafe driving",
		RefundAmount:  2000,
	}

	_, err := complaintService.CreateComplaint(ctx, req)
	if err == nil {
		t.Fatal("Expected error for non-existent order")
	}
}

// TestApproveComplaint_Success 测试成功批准举报
func TestApproveComplaint_Success(t *testing.T) {
	orderRepo := newMemRepo()
	complaintRepo := newMemComplaintRepo()
	eventPub := newMockEventPublisher()

	// 创建订单
	order := &domain.Order{
		ID:          1,
		PassengerID: 11,
		DriverID:    22,
		From:        "A",
		To:          "B",
		FareCents:   5000,
		Status:      domain.OrderStatusCompleted,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	orderRepo.Create(context.Background(), order)

	// 创建举报
	complaint := &domain.DriverComplaint{
		ComplaintNo:   "CPLNT12345",
		OrderID:       1,
		OrderNo:       "ORD001",
		PassengerID:   11,
		DriverID:      22,
		ComplaintType: "safety",
		Reason:        "Unsafe driving",
		RefundAmount:  2000,
		Status:        domain.ComplaintStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	complaintRepo.Save(context.Background(), complaint)

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()
	req := &ApproveComplaintRequest{
		ComplaintID:    complaint.ID,
		ReviewerID:     100,
		ApprovedAmount: 1500, // 批准1500分 (15元)
		ReviewReason:   "Evidence reviewed, approved",
	}

	result, err := complaintService.ApproveComplaint(ctx, req)
	if err != nil {
		t.Fatalf("ApproveComplaint failed: %v", err)
	}

	if result.Status != "APPROVED" {
		t.Errorf("Status mismatch: expected 'APPROVED', got %s", result.Status)
	}
	if result.ApprovedAmount != 15.0 {
		t.Errorf("ApprovedAmount mismatch: expected 15.0, got %v", result.ApprovedAmount)
	}
	if result.ReviewedBy != 100 {
		t.Errorf("ReviewedBy mismatch: expected 100, got %d", result.ReviewedBy)
	}

	// 验证事件
	found := false
	for _, event := range eventPub.events {
		if event == fmt.Sprintf("driver_complaint_approved: %s", complaint.ComplaintNo) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("approval event not published")
	}
}

// TestRejectComplaint_Success 测试成功拒绝举报
func TestRejectComplaint_Success(t *testing.T) {
	orderRepo := newMemRepo()
	complaintRepo := newMemComplaintRepo()
	eventPub := newMockEventPublisher()

	// 创建举报
	complaint := &domain.DriverComplaint{
		ComplaintNo:   "CPLNT12345",
		OrderID:       1,
		PassengerID:   11,
		DriverID:      22,
		ComplaintType: "safety",
		Reason:        "Unsafe driving",
		RefundAmount:  2000,
		Status:        domain.ComplaintStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	complaintRepo.Save(context.Background(), complaint)

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()
	result, err := complaintService.RejectComplaint(ctx, complaint.ID, 100, "Insufficient evidence")
	if err != nil {
		t.Fatalf("RejectComplaint failed: %v", err)
	}

	if result.Status != "REJECTED" {
		t.Errorf("Status mismatch: expected 'REJECTED', got %s", result.Status)
	}
	if result.ReviewReason != "Insufficient evidence" {
		t.Errorf("ReviewReason mismatch: expected 'Insufficient evidence', got %s", result.ReviewReason)
	}
}

// TestCancelComplaint_Success 测试成功取消举报
func TestCancelComplaint_Success(t *testing.T) {
	orderRepo := newMemRepo()
	complaintRepo := newMemComplaintRepo()
	eventPub := newMockEventPublisher()

	// 创建举报
	complaint := &domain.DriverComplaint{
		ComplaintNo:   "CPLNT12345",
		OrderID:       1,
		PassengerID:   11,
		DriverID:      22,
		ComplaintType: "safety",
		Reason:        "Unsafe driving",
		RefundAmount:  2000,
		Status:        domain.ComplaintStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	complaintRepo.Save(context.Background(), complaint)

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()
	result, err := complaintService.CancelComplaint(ctx, complaint.ID, "User requested cancellation")
	if err != nil {
		t.Fatalf("CancelComplaint failed: %v", err)
	}

	if result.Status != "CANCELLED" {
		t.Errorf("Status mismatch: expected 'CANCELLED', got %s", result.Status)
	}
}

// TestGetComplaint_Success 测试获取举报详情
func TestGetComplaint_Success(t *testing.T) {
	complaintRepo := newMemComplaintRepo()
	orderRepo := newMemRepo()
	eventPub := newMockEventPublisher()

	// 创建举报
	complaint := &domain.DriverComplaint{
		ComplaintNo:   "CPLNT12345",
		OrderID:       1,
		OrderNo:       "ORD001",
		PassengerID:   11,
		DriverID:      22,
		ComplaintType: "safety",
		Reason:        "Unsafe driving",
		RefundAmount:  2000,
		Status:        domain.ComplaintStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	complaintRepo.Save(context.Background(), complaint)

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()
	result, err := complaintService.GetComplaint(ctx, complaint.ID)
	if err != nil {
		t.Fatalf("GetComplaint failed: %v", err)
	}

	if result.ID != complaint.ID {
		t.Errorf("ID mismatch: expected %d, got %d", complaint.ID, result.ID)
	}
	if result.ComplaintNo != "CPLNT12345" {
		t.Errorf("ComplaintNo mismatch: expected CPLNT12345, got %s", result.ComplaintNo)
	}
}

// TestListPassengerComplaints 测试列举乘客的举报
func TestListPassengerComplaints(t *testing.T) {
	complaintRepo := newMemComplaintRepo()
	orderRepo := newMemRepo()
	eventPub := newMockEventPublisher()

	// 创建多个举报
	for i := 1; i <= 3; i++ {
		complaint := &domain.DriverComplaint{
			ComplaintNo:   fmt.Sprintf("CPLNT%d", i),
			OrderID:       int64(i),
			PassengerID:   11, // 同一乘客
			DriverID:      int64(20 + i),
			ComplaintType: "safety",
			Reason:        fmt.Sprintf("Issue %d", i),
			RefundAmount:  2000,
			Status:        domain.ComplaintStatusPending,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		complaintRepo.Save(context.Background(), complaint)
	}

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()
	results, count, err := complaintService.ListPassengerComplaints(ctx, 11, 1, 10)
	if err != nil {
		t.Fatalf("ListPassengerComplaints failed: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("Result count mismatch: expected 3, got %d", len(results))
	}

	// 验证都是同一乘客的举报
	for _, result := range results {
		if result.PassengerID != 11 {
			t.Errorf("PassengerID mismatch: expected 11, got %d", result.PassengerID)
		}
	}
}

// TestComplaintWorkflow 集成测试：完整的举报workflow
func TestComplaintWorkflow(t *testing.T) {
	orderRepo := newMemRepo()
	complaintRepo := newMemComplaintRepo()
	eventPub := newMockEventPublisher()

	// 创建订单
	order := &domain.Order{
		ID:          1,
		OrderNo:     "ORD001",
		PassengerID: 11,
		DriverID:    22,
		From:        "A",
		To:          "B",
		FareCents:   5000,
		Status:      domain.OrderStatusCompleted,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	orderRepo.Create(context.Background(), order)

	complaintService := &DriverComplaintAppService{
		complaintRepo:  complaintRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPub,
	}

	ctx := context.Background()

	// Step 1: 创建举报
	createReq := &CreateComplaintRequest{
		OrderID:       1,
		PassengerID:   11,
		ComplaintType: "safety",
		Reason:        "Unsafe driving behavior",
		Evidence:      "https://example.com/video.mp4",
		RefundAmount:  2000,
	}

	complaint, err := complaintService.CreateComplaint(ctx, createReq)
	if err != nil {
		t.Fatalf("CreateComplaint failed: %v", err)
	}
	if complaint.Status != "PENDING" {
		t.Errorf("Initial status should be PENDING, got %s", complaint.Status)
	}

	// Step 2: 批准举报
	approveReq := &ApproveComplaintRequest{
		ComplaintID:    complaint.ID,
		ReviewerID:     100,
		ApprovedAmount: 1500,
		ReviewReason:   "Evidence reviewed",
	}

	approved, err := complaintService.ApproveComplaint(ctx, approveReq)
	if err != nil {
		t.Fatalf("ApproveComplaint failed: %v", err)
	}
	if approved.Status != "APPROVED" {
		t.Errorf("Status should be APPROVED, got %s", approved.Status)
	}
	if approved.ApprovedAmount != 15.0 {
		t.Errorf("ApprovedAmount mismatch: expected 15.0, got %v", approved.ApprovedAmount)
	}

	// Step 3: 执行退款（这里由于没有真实钱包服务，我们跳过）
	// 实际应用中，需要集成钱包服务才能完成退款

	// Step 4: 验证事件发布
	if len(eventPub.events) < 2 {
		t.Errorf("Expected at least 2 events, got %d", len(eventPub.events))
	}
}
