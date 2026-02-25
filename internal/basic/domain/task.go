package domain

import (
	"context"
	"errors"
	"time"
)

// TaskType 任务类型
type TaskType string

const (
	// 乘客任务
	TaskTypePassengerPayment    TaskType = "passenger_payment"     // 支付任务
	TaskTypePassengerRating     TaskType = "passenger_rating"      // 评价任务
	TaskTypePassengerTip        TaskType = "passenger_tip"         // 打赏任务
	TaskTypePassengerBillConfirm TaskType = "passenger_bill_confirm" // 账单确认任务

	// 司机任务
	TaskTypeDriverAccept         TaskType = "driver_accept"          // 接单任务
	TaskTypeDriverPickup         TaskType = "driver_pickup"          // 接乘客任务
	TaskTypeDriverStartTrip      TaskType = "driver_start_trip"      // 开始行程任务
	TaskTypeDriverCompleteTrip   TaskType = "driver_complete_trip"   // 完成行程任务
	TaskTypeDriverBillConfirm    TaskType = "driver_bill_confirm"    // 司机确认账单任务

	// 通用任务
	TaskTypeOrderCancel          TaskType = "order_cancel"           // 取消订单任务
	TaskTypeComplaint            TaskType = "complaint"              // 投诉任务
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"     // 待处理
	TaskStatusProcessing TaskStatus = "processing"  // 处理中
	TaskStatusCompleted  TaskStatus = "completed"   // 已完成
	TaskStatusCancelled  TaskStatus = "cancelled"   // 已取消
	TaskStatusExpired    TaskStatus = "expired"     // 已过期
)

// TaskPriority 任务优先级
type TaskPriority string

const (
	TaskPriorityLow      TaskPriority = "low"
	TaskPriorityNormal   TaskPriority = "normal"
	TaskPriorityHigh     TaskPriority = "high"
	TaskPriorityUrgent   TaskPriority = "urgent"
)

// Task 任务工单
type Task struct {
	ID          int64        `json:"id" gorm:"primaryKey"`
	TaskNo      string       `json:"task_no" gorm:"uniqueIndex"` // 任务编号
	Type        TaskType     `json:"type" gorm:"index"`          // 任务类型
	Status      TaskStatus   `json:"status" gorm:"index"`        // 状态
	Priority    TaskPriority `json:"priority"`                    // 优先级

	// 关联信息
	OrderID     int64  `json:"order_id" gorm:"index"`      // 关联订单ID
	OrderNo     string `json:"order_no" gorm:"index"`
	UserID      int64  `json:"user_id" gorm:"index"`       // 任务所属用户ID
	UserType    string `json:"user_type"`                   // 用户类型: passenger, driver

	// 任务内容
	Title       string `json:"title"`                       // 任务标题
	Description string `json:"description"`                 // 任务描述
	ActionURL   string `json:"action_url"`                  // 操作链接
	ActionText  string `json:"action_text"`                 // 操作按钮文字

	// 时间控制
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Deadline    *time.Time `json:"deadline"`                  // 截止时间
	CompletedAt *time.Time `json:"completed_at"`              // 完成时间
	ExpiredAt   *time.Time `json:"expired_at"`                // 过期时间

	// 完成信息
	CompletedBy int64  `json:"completed_by"`                // 完成人ID
	Result      string `json:"result"`                      // 完成结果

	// 扩展数据
	ExtraData   string `json:"extra_data"`                  // JSON格式扩展数据
}

// TableName 表名
func (Task) TableName() string {
	return "tasks"
}

// TaskRepository 任务仓储接口
type TaskRepository interface {
	Save(ctx context.Context, task *Task) error
	Update(ctx context.Context, task *Task) error
	GetByID(ctx context.Context, id int64) (*Task, error)
	GetByTaskNo(ctx context.Context, taskNo string) (*Task, error)

	// 查询
	ListByUser(ctx context.Context, userID int64, userType string, status string, offset, limit int) ([]*Task, error)
	ListByOrder(ctx context.Context, orderID int64) ([]*Task, error)
	ListByType(ctx context.Context, taskType TaskType, status string, offset, limit int) ([]*Task, error)
	ListPending(ctx context.Context, offset, limit int) ([]*Task, error)
	ListExpired(ctx context.Context, offset, limit int) ([]*Task, error)

	// 统计
	CountByUser(ctx context.Context, userID int64, userType string, status string) (int64, error)
	CountPendingByUser(ctx context.Context, userID int64, userType string) (int64, error)

	// 批量操作
	CancelByOrder(ctx context.Context, orderID int64) error
	ExpireTasks(ctx context.Context, before time.Time) error
}

// 错误定义
var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrTaskAlreadyExists = errors.New("task already exists")
	ErrTaskAlreadyCompleted = errors.New("task already completed")
	ErrTaskExpired       = errors.New("task expired")
	ErrTaskNotPending    = errors.New("task not pending")
)

// CanComplete 检查是否可以完成
func (t *Task) CanComplete() bool {
	return t.Status == TaskStatusPending || t.Status == TaskStatusProcessing
}

// Complete 完成任务
func (t *Task) Complete(userID int64, result string) error {
	if !t.CanComplete() {
		if t.Status == TaskStatusCompleted {
			return ErrTaskAlreadyCompleted
		}
		if t.Status == TaskStatusExpired {
			return ErrTaskExpired
		}
		return ErrTaskNotPending
	}

	now := time.Now()
	t.Status = TaskStatusCompleted
	t.CompletedAt = &now
	t.CompletedBy = userID
	t.Result = result
	t.UpdatedAt = now
	return nil
}

// Cancel 取消任务
func (t *Task) Cancel() error {
	if t.Status == TaskStatusCompleted {
		return ErrTaskAlreadyCompleted
	}
	if t.Status == TaskStatusExpired {
		return ErrTaskExpired
	}

	t.Status = TaskStatusCancelled
	t.UpdatedAt = time.Now()
	return nil
}

// Expire 标记任务过期
func (t *Task) Expire() error {
	if t.Status == TaskStatusCompleted {
		return ErrTaskAlreadyCompleted
	}
	if t.Status == TaskStatusCancelled {
		return ErrTaskNotPending
	}

	now := time.Now()
	t.Status = TaskStatusExpired
	t.ExpiredAt = &now
	t.UpdatedAt = now
	return nil
}

// StartProcessing 开始处理任务
func (t *Task) StartProcessing() error {
	if t.Status != TaskStatusPending {
		return ErrTaskNotPending
	}

	t.Status = TaskStatusProcessing
	t.UpdatedAt = time.Now()
	return nil
}

// IsExpired 检查是否已过期
func (t *Task) IsExpired() bool {
	if t.Deadline == nil {
		return false
	}
	return time.Now().After(*t.Deadline)
}

// GetRemainingTime 获取剩余时间（秒）
func (t *Task) GetRemainingTime() int64 {
	if t.Deadline == nil {
		return -1 // 无截止时间
	}
	remaining := t.Deadline.Unix() - time.Now().Unix()
	if remaining < 0 {
		return 0
	}
	return remaining
}

// TaskTemplate 任务模板
type TaskTemplate struct {
	Type        TaskType `json:"type"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	ActionText  string   `json:"action_text"`
	Priority    TaskPriority `json:"priority"`
	DeadlineMinutes int  `json:"deadline_minutes"` // 默认截止时间（分钟）
}

// GetTaskTemplate 获取任务模板
func GetTaskTemplate(taskType TaskType) *TaskTemplate {
	templates := map[TaskType]*TaskTemplate{
		TaskTypePassengerPayment: {
			Type:        TaskTypePassengerPayment,
			Title:       "支付订单",
			Description: "您有一笔订单待支付",
			ActionText:  "立即支付",
			Priority:    TaskPriorityHigh,
			DeadlineMinutes: 30,
		},
		TaskTypePassengerRating: {
			Type:        TaskTypePassengerRating,
			Title:       "评价行程",
			Description: "行程已完成，请对司机进行评价",
			ActionText:  "去评价",
			Priority:    TaskPriorityNormal,
			DeadlineMinutes: 1440, // 24小时
		},
		TaskTypePassengerTip: {
			Type:        TaskTypePassengerTip,
			Title:       "打赏司机",
			Description: "行程已完成，给司机打赏以示感谢",
			ActionText:  "去打赏",
			Priority:    TaskPriorityLow,
			DeadlineMinutes: 1440,
		},
		TaskTypePassengerBillConfirm: {
			Type:        TaskTypePassengerBillConfirm,
			Title:       "确认账单",
			Description: "请确认行程账单",
			ActionText:  "确认账单",
			Priority:    TaskPriorityHigh,
			DeadlineMinutes: 1440,
		},
		TaskTypeDriverAccept: {
			Type:        TaskTypeDriverAccept,
			Title:       "新订单",
			Description: "您有一个新订单待接单",
			ActionText:  "立即接单",
			Priority:    TaskPriorityUrgent,
			DeadlineMinutes: 1, // 1分钟内必须响应
		},
		TaskTypeDriverPickup: {
			Type:        TaskTypeDriverPickup,
			Title:       "前往接乘客",
			Description: "请前往上车点接乘客",
			ActionText:  "我已到达",
			Priority:    TaskPriorityHigh,
			DeadlineMinutes: 30,
		},
		TaskTypeDriverStartTrip: {
			Type:        TaskTypeDriverStartTrip,
			Title:       "开始行程",
			Description: "乘客已上车，请开始行程",
			ActionText:  "开始行程",
			Priority:    TaskPriorityHigh,
			DeadlineMinutes: 10,
		},
		TaskTypeDriverCompleteTrip: {
			Type:        TaskTypeDriverCompleteTrip,
			Title:       "结束行程",
			Description: "已到达目的地，请结束行程",
			ActionText:  "结束行程",
			Priority:    TaskPriorityHigh,
			DeadlineMinutes: 10,
		},
		TaskTypeDriverBillConfirm: {
			Type:        TaskTypeDriverBillConfirm,
			Title:       "确认收入",
			Description: "请确认本次行程收入",
			ActionText:  "确认收入",
			Priority:    TaskPriorityNormal,
			DeadlineMinutes: 1440,
		},
		TaskTypeOrderCancel: {
			Type:        TaskTypeOrderCancel,
			Title:       "订单取消",
			Description: "订单已取消",
			ActionText:  "查看详情",
			Priority:    TaskPriorityNormal,
			DeadlineMinutes: 0,
		},
		TaskTypeComplaint: {
			Type:        TaskTypeComplaint,
			Title:       "处理投诉",
			Description: "您有一条投诉待处理",
			ActionText:  "查看投诉",
			Priority:    TaskPriorityHigh,
			DeadlineMinutes: 1440,
		},
	}

	if template, ok := templates[taskType]; ok {
		return template
	}
	return nil
}
