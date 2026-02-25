package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// SupportTicketAppService 客服工单应用服务
type SupportTicketAppService struct {
	ticketRepo     domain.SupportTicketRepository
	orderRepo      domain.OrderRepository
	eventPublisher EventPublisher
}

// NewSupportTicketAppService 创建客服工单应用服务
func NewSupportTicketAppService(
	ticketRepo domain.SupportTicketRepository,
	orderRepo domain.OrderRepository,
	eventPublisher EventPublisher,
) *SupportTicketAppService {
	return &SupportTicketAppService{
		ticketRepo:     ticketRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateTicketRequest 创建工单请求
type CreateTicketRequest struct {
	UserID      int64  `json:"user_id"`
	UserType    string `json:"user_type"` // passenger 或 driver
	OrderID     int64  `json:"order_id"`
	Type        string `json:"type"`      // complaint, inquiry, refund_request, other
	Category    string `json:"category"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	Attachments string `json:"attachments"`
	Priority    string `json:"priority"`
}

// TicketDTO 工单DTO
type TicketDTO struct {
	ID           int64      `json:"id"`
	TicketNo     string     `json:"ticket_no"`
	UserID       int64      `json:"user_id"`
	UserType     string     `json:"user_type"`
	OrderID      int64      `json:"order_id"`
	OrderNo      string     `json:"order_no"`
	Type         string     `json:"type"`
	Category     string     `json:"category"`
	Title        string     `json:"title"`
	Content      string     `json:"content"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	AssignedTo   int64      `json:"assigned_to"`
	Resolution   string     `json:"resolution"`
	Solution     string     `json:"solution"`
	Satisfaction int        `json:"satisfaction"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TicketReplyDTO 工单回复DTO
type TicketReplyDTO struct {
	ID         int64     `json:"id"`
	TicketID   int64     `json:"ticket_id"`
	UserID     int64     `json:"user_id"`
	UserType   string    `json:"user_type"`
	Content    string    `json:"content"`
	IsInternal bool      `json:"is_internal"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateTicket 创建工单
func (s *SupportTicketAppService) CreateTicket(ctx context.Context, req *CreateTicketRequest) (*TicketDTO, error) {
	// 生成工单编号
	ticketNo := generateTicketNo()

	ticket := &domain.SupportTicket{
		TicketNo:    ticketNo,
		UserID:      req.UserID,
		UserType:    req.UserType,
		OrderID:     req.OrderID,
		Type:        req.Type,
		Category:    req.Category,
		Title:       req.Title,
		Content:     req.Content,
		Attachments: req.Attachments,
		Status:      "pending",
		Priority:    req.Priority,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 如果有订单ID，获取订单信息
	if req.OrderID > 0 {
		order, err := s.orderRepo.GetByID(ctx, req.OrderID)
		if err == nil && order != nil {
			ticket.OrderNo = order.OrderNo
		}
	}

	// 设置默认优先级
	if ticket.Priority == "" {
		ticket.Priority = "normal"
	}

	if err := s.ticketRepo.Save(ctx, ticket); err != nil {
		return nil, err
	}

	// 发布工单创建事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishSupportTicketCreated(ctx, ticket.ID, ticket.TicketNo, req.UserID, req.Type)
	}

	return s.toTicketDTO(ticket), nil
}

// GetTicket 获取工单详情
func (s *SupportTicketAppService) GetTicket(ctx context.Context, ticketID int64) (*TicketDTO, error) {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	return s.toTicketDTO(ticket), nil
}

// GetTicketByNo 通过编号获取工单
func (s *SupportTicketAppService) GetTicketByNo(ctx context.Context, ticketNo string) (*TicketDTO, error) {
	ticket, err := s.ticketRepo.GetByTicketNo(ctx, ticketNo)
	if err != nil {
		return nil, err
	}
	return s.toTicketDTO(ticket), nil
}

// GetUserTickets 获取用户的工单列表
func (s *SupportTicketAppService) GetUserTickets(ctx context.Context, userID int64, userType string, page, size int) ([]*TicketDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	tickets, err := s.ticketRepo.ListByUserID(ctx, userID, userType, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TicketDTO, len(tickets))
	for i, ticket := range tickets {
		dtos[i] = s.toTicketDTO(ticket)
	}

	return dtos, int64(len(dtos)), nil
}

// GetPendingTickets 获取待处理工单列表
func (s *SupportTicketAppService) GetPendingTickets(ctx context.Context, page, size int) ([]*TicketDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	tickets, err := s.ticketRepo.ListByStatus(ctx, "pending", (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TicketDTO, len(tickets))
	for i, ticket := range tickets {
		dtos[i] = s.toTicketDTO(ticket)
	}

	count, _ := s.ticketRepo.CountByStatus(ctx, "pending")
	return dtos, count, nil
}

// AssignTicket 分配工单给客服
func (s *SupportTicketAppService) AssignTicket(ctx context.Context, ticketID int64, agentID int64) error {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}

	ticket.AssignTo(agentID)
	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return err
	}

	return nil
}

// ReplyTicket 回复工单
func (s *SupportTicketAppService) ReplyTicket(ctx context.Context, ticketID int64, userID int64, userType string, content string, isInternal bool) (*TicketReplyDTO, error) {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	if !ticket.CanReply() {
		return nil, fmt.Errorf("工单当前状态无法回复")
	}

	reply := &domain.TicketReply{
		TicketID:   ticketID,
		UserID:     userID,
		UserType:   userType,
		Content:    content,
		IsInternal: isInternal,
		CreatedAt:  time.Now(),
	}

	if err := s.ticketRepo.SaveReply(ctx, reply); err != nil {
		return nil, err
	}

	// 如果是客服回复且工单是待处理状态，更新为处理中
	if userType == "agent" && ticket.Status == "pending" {
		ticket.Status = "processing"
		ticket.UpdatedAt = time.Now()
		s.ticketRepo.Update(ctx, ticket)
	}

	return s.toReplyDTO(reply), nil
}

// ResolveTicket 解决工单
func (s *SupportTicketAppService) ResolveTicket(ctx context.Context, ticketID int64, solution string) error {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}

	ticket.Resolve(solution)
	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return err
	}

	// 发布工单解决事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishSupportTicketResolved(ctx, ticket.ID, ticket.TicketNo, ticket.UserID)
	}

	return nil
}

// CloseTicket 关闭工单
func (s *SupportTicketAppService) CloseTicket(ctx context.Context, ticketID int64, reason string) error {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}

	ticket.Close(reason)
	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return err
	}

	return nil
}

// ReopenTicket 重新打开工单
func (s *SupportTicketAppService) ReopenTicket(ctx context.Context, ticketID int64) error {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}

	ticket.Reopen()
	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return err
	}

	return nil
}

// SetTicketPriority 设置工单优先级
func (s *SupportTicketAppService) SetTicketPriority(ctx context.Context, ticketID int64, priority string) error {
	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}

	ticket.SetPriority(priority)
	return s.ticketRepo.Update(ctx, ticket)
}

// GetTicketReplies 获取工单回复列表
func (s *SupportTicketAppService) GetTicketReplies(ctx context.Context, ticketID int64) ([]*TicketReplyDTO, error) {
	replies, err := s.ticketRepo.GetRepliesByTicketID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	dtos := make([]*TicketReplyDTO, len(replies))
	for i, reply := range replies {
		dtos[i] = s.toReplyDTO(reply)
	}

	return dtos, nil
}

// SubmitSatisfaction 提交满意度评价
func (s *SupportTicketAppService) SubmitSatisfaction(ctx context.Context, ticketID int64, satisfaction int) error {
	if satisfaction < 1 || satisfaction > 5 {
		return fmt.Errorf("满意度评分必须在1-5之间")
	}

	ticket, err := s.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}

	ticket.Satisfaction = satisfaction
	ticket.UpdatedAt = time.Now()
	return s.ticketRepo.Update(ctx, ticket)
}

// GetTicketStats 获取工单统计
func (s *SupportTicketAppService) GetTicketStats(ctx context.Context) (*TicketStatsDTO, error) {
	pendingCount, _ := s.ticketRepo.CountByStatus(ctx, "pending")
	processingCount, _ := s.ticketRepo.CountByStatus(ctx, "processing")
	resolvedCount, _ := s.ticketRepo.CountByStatus(ctx, "resolved")
	closedCount, _ := s.ticketRepo.CountByStatus(ctx, "closed")

	return &TicketStatsDTO{
		PendingCount:    pendingCount,
		ProcessingCount: processingCount,
		ResolvedCount:   resolvedCount,
		ClosedCount:     closedCount,
		TotalCount:      pendingCount + processingCount + resolvedCount + closedCount,
	}, nil
}

// TicketStatsDTO 工单统计DTO
type TicketStatsDTO struct {
	PendingCount    int64 `json:"pending_count"`
	ProcessingCount int64 `json:"processing_count"`
	ResolvedCount   int64 `json:"resolved_count"`
	ClosedCount     int64 `json:"closed_count"`
	TotalCount      int64 `json:"total_count"`
}

// generateTicketNo 生成工单编号
func generateTicketNo() string {
	return fmt.Sprintf("TK%s%d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
}

// toTicketDTO 转换为DTO
func (s *SupportTicketAppService) toTicketDTO(ticket *domain.SupportTicket) *TicketDTO {
	if ticket == nil {
		return nil
	}

	return &TicketDTO{
		ID:           ticket.ID,
		TicketNo:     ticket.TicketNo,
		UserID:       ticket.UserID,
		UserType:     ticket.UserType,
		OrderID:      ticket.OrderID,
		OrderNo:      ticket.OrderNo,
		Type:         ticket.Type,
		Category:     ticket.Category,
		Title:        ticket.Title,
		Content:      ticket.Content,
		Status:       ticket.Status,
		Priority:     ticket.Priority,
		AssignedTo:   ticket.AssignedTo,
		Resolution:   ticket.Resolution,
		Solution:     ticket.Solution,
		Satisfaction: ticket.Satisfaction,
		CreatedAt:    ticket.CreatedAt,
		UpdatedAt:    ticket.UpdatedAt,
	}
}

// toReplyDTO 转换为DTO
func (s *SupportTicketAppService) toReplyDTO(reply *domain.TicketReply) *TicketReplyDTO {
	if reply == nil {
		return nil
	}

	return &TicketReplyDTO{
		ID:         reply.ID,
		TicketID:   reply.TicketID,
		UserID:     reply.UserID,
		UserType:   reply.UserType,
		Content:    reply.Content,
		IsInternal: reply.IsInternal,
		CreatedAt:  reply.CreatedAt,
	}
}
