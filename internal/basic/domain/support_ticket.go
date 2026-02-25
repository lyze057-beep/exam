package domain

import (
	"context"
	"errors"
	"time"
)

// SupportTicket 客服工单
type SupportTicket struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	TicketNo    string     `json:"ticket_no" gorm:"uniqueIndex"` // 工单编号
	UserID      int64      `json:"user_id" gorm:"index"`         // 创建用户ID
	UserType    string     `json:"user_type"`                     // 用户类型: passenger, driver
	OrderID     int64      `json:"order_id" gorm:"index"`        // 关联订单ID
	OrderNo     string     `json:"order_no"`
	
	// 工单内容
	Type        string     `json:"type"`        // 工单类型: complaint, inquiry, refund_request, other
	Category    string     `json:"category"`    // 分类: order_issue, payment_issue, driver_issue, app_issue, etc.
	Title       string     `json:"title"`       // 标题
	Content     string     `json:"content"`     // 内容
	Attachments string     `json:"attachments"` // 附件URL，逗号分隔
	
	// 工单状态
	Status      string     `json:"status"`      // 状态: pending, processing, resolved, closed
	Priority    string     `json:"priority"`    // 优先级: low, normal, high, urgent
	
	// 处理信息
	AssignedTo  int64      `json:"assigned_to"`  // 分配给客服ID
	AssignedAt  *time.Time `json:"assigned_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	ClosedAt    *time.Time `json:"closed_at"`
	
	// 处理结果
	Resolution  string     `json:"resolution"`   // 处理结果
	Solution    string     `json:"solution"`     // 解决方案
	Satisfaction int       `json:"satisfaction"` // 满意度 1-5
	
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName 表名
func (SupportTicket) TableName() string {
	return "support_tickets"
}

// TicketReply 工单回复
type TicketReply struct {
	ID         int64      `json:"id" gorm:"primaryKey"`
	TicketID   int64      `json:"ticket_id" gorm:"index"`
	UserID     int64      `json:"user_id"`      // 回复用户ID
	UserType   string     `json:"user_type"`    // 用户类型: customer, agent, system
	Content    string     `json:"content"`      // 回复内容
	Attachments string    `json:"attachments"`  // 附件
	IsInternal bool       `json:"is_internal"`  // 是否内部备注
	CreatedAt  time.Time  `json:"created_at"`
}

// TableName 表名
func (TicketReply) TableName() string {
	return "ticket_replies"
}

// SupportTicketRepository 工单仓储接口
type SupportTicketRepository interface {
	Save(ctx context.Context, ticket *SupportTicket) error
	Update(ctx context.Context, ticket *SupportTicket) error
	GetByID(ctx context.Context, id int64) (*SupportTicket, error)
	GetByTicketNo(ctx context.Context, ticketNo string) (*SupportTicket, error)
	ListByUserID(ctx context.Context, userID int64, userType string, offset, limit int) ([]*SupportTicket, error)
	ListByStatus(ctx context.Context, status string, offset, limit int) ([]*SupportTicket, error)
	ListByAssignee(ctx context.Context, agentID int64, offset, limit int) ([]*SupportTicket, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
	
	// 回复
	SaveReply(ctx context.Context, reply *TicketReply) error
	GetRepliesByTicketID(ctx context.Context, ticketID int64) ([]*TicketReply, error)
}

// 错误定义
var (
	ErrTicketNotFound      = errors.New("support ticket not found")
	ErrTicketAlreadyExists = errors.New("support ticket already exists")
	ErrInvalidTicketStatus = errors.New("invalid ticket status")
	ErrReplyNotFound       = errors.New("ticket reply not found")
)

// CanReply 检查是否可以回复
func (t *SupportTicket) CanReply() bool {
	return t.Status == "pending" || t.Status == "processing"
}

// AssignTo 分配给客服
func (t *SupportTicket) AssignTo(agentID int64) {
	t.AssignedTo = agentID
	now := time.Now()
	t.AssignedAt = &now
	t.Status = "processing"
	t.UpdatedAt = now
}

// Resolve 标记为已解决
func (t *SupportTicket) Resolve(solution string) {
	t.Status = "resolved"
	t.Solution = solution
	t.Resolution = "resolved"
	now := time.Now()
	t.ResolvedAt = &now
	t.UpdatedAt = now
}

// Close 关闭工单
func (t *SupportTicket) Close(reason string) {
	t.Status = "closed"
	t.Resolution = reason
	now := time.Now()
	t.ClosedAt = &now
	t.UpdatedAt = now
}

// Reopen 重新打开工单
func (t *SupportTicket) Reopen() {
	t.Status = "processing"
	t.Resolution = ""
	t.UpdatedAt = time.Now()
}

// SetPriority 设置优先级
func (t *SupportTicket) SetPriority(priority string) {
	t.Priority = priority
	t.UpdatedAt = time.Now()
}
