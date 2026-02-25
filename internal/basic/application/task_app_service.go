package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// TaskAppService 任务工单应用服务
type TaskAppService struct {
	taskRepo       domain.TaskRepository
	orderRepo      domain.OrderRepository
	eventPublisher EventPublisher
}

// NewTaskAppService 创建任务工单应用服务
func NewTaskAppService(
	taskRepo domain.TaskRepository,
	orderRepo domain.OrderRepository,
	eventPublisher EventPublisher,
) *TaskAppService {
	return &TaskAppService{
		taskRepo:       taskRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	Type        domain.TaskType `json:"type"`
	OrderID     int64           `json:"order_id"`
	UserID      int64           `json:"user_id"`
	UserType    string          `json:"user_type"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	ActionURL   string          `json:"action_url"`
	ActionText  string          `json:"action_text"`
	Priority    string          `json:"priority"`
	Deadline    *time.Time      `json:"deadline"`
	ExtraData   string          `json:"extra_data"`
}

// TaskDTO 任务DTO
type TaskDTO struct {
	ID           int64      `json:"id"`
	TaskNo       string     `json:"task_no"`
	Type         string     `json:"type"`
	TypeName     string     `json:"type_name"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	OrderID      int64      `json:"order_id"`
	OrderNo      string     `json:"order_no"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	ActionURL    string     `json:"action_url"`
	ActionText   string     `json:"action_text"`
	CreatedAt    time.Time  `json:"created_at"`
	Deadline     *time.Time `json:"deadline"`
	RemainingTime int64     `json:"remaining_time"` // 剩余时间（秒）
	CompletedAt  *time.Time `json:"completed_at"`
}

// CreateTask 创建任务
func (s *TaskAppService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*TaskDTO, error) {
	// 获取订单信息
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, fmt.Errorf("订单不存在")
	}

	// 使用模板或自定义
	template := domain.GetTaskTemplate(req.Type)
	title := req.Title
	description := req.Description
	actionText := req.ActionText
	priority := domain.TaskPriorityNormal

	if template != nil {
		if title == "" {
			title = template.Title
		}
		if description == "" {
			description = template.Description
		}
		if actionText == "" {
			actionText = template.ActionText
		}
		priority = template.Priority
	}

	if req.Priority != "" {
		priority = domain.TaskPriority(req.Priority)
	}

	// 计算截止时间
	var deadline *time.Time
	if req.Deadline != nil {
		deadline = req.Deadline
	} else if template != nil && template.DeadlineMinutes > 0 {
		d := time.Now().Add(time.Duration(template.DeadlineMinutes) * time.Minute)
		deadline = &d
	}

	// 生成任务编号
	taskNo := generateTaskNo()

	task := &domain.Task{
		TaskNo:      taskNo,
		Type:        req.Type,
		Status:      domain.TaskStatusPending,
		Priority:    priority,
		OrderID:     req.OrderID,
		OrderNo:     order.OrderNo,
		UserID:      req.UserID,
		UserType:    req.UserType,
		Title:       title,
		Description: description,
		ActionURL:   req.ActionURL,
		ActionText:  actionText,
		Deadline:    deadline,
		ExtraData:   req.ExtraData,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.taskRepo.Save(ctx, task); err != nil {
		return nil, err
	}

	// 发布任务创建事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishTaskCreated(ctx, task)
	}

	return s.toTaskDTO(task), nil
}

// CreateTaskFromTemplate 从模板创建任务
func (s *TaskAppService) CreateTaskFromTemplate(ctx context.Context, taskType domain.TaskType, orderID, userID int64, userType string) (*TaskDTO, error) {
	template := domain.GetTaskTemplate(taskType)
	if template == nil {
		return nil, fmt.Errorf("未知的任务类型: %s", taskType)
	}

	req := &CreateTaskRequest{
		Type:     taskType,
		OrderID:  orderID,
		UserID:   userID,
		UserType: userType,
	}

	return s.CreateTask(ctx, req)
}

// GetTask 获取任务详情
func (s *TaskAppService) GetTask(ctx context.Context, taskID int64) (*TaskDTO, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	return s.toTaskDTO(task), nil
}

// GetTaskByNo 通过编号获取任务
func (s *TaskAppService) GetTaskByNo(ctx context.Context, taskNo string) (*TaskDTO, error) {
	task, err := s.taskRepo.GetByTaskNo(ctx, taskNo)
	if err != nil {
		return nil, err
	}
	return s.toTaskDTO(task), nil
}

// CompleteTask 完成任务
func (s *TaskAppService) CompleteTask(ctx context.Context, taskID int64, userID int64, result string) (*TaskDTO, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, domain.ErrTaskNotFound
	}

	// 检查权限
	if task.UserID != userID {
		return nil, fmt.Errorf("无权完成该任务")
	}

	if err := task.Complete(userID, result); err != nil {
		return nil, err
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	// 发布任务完成事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishTaskCompleted(ctx, task)
	}

	return s.toTaskDTO(task), nil
}

// CancelTask 取消任务
func (s *TaskAppService) CancelTask(ctx context.Context, taskID int64) (*TaskDTO, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, domain.ErrTaskNotFound
	}

	if err := task.Cancel(); err != nil {
		return nil, err
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return s.toTaskDTO(task), nil
}

// GetUserTasks 获取用户的任务列表
func (s *TaskAppService) GetUserTasks(ctx context.Context, userID int64, userType string, status string, page, size int) ([]*TaskDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	tasks, err := s.taskRepo.ListByUser(ctx, userID, userType, status, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TaskDTO, len(tasks))
	for i, task := range tasks {
		dtos[i] = s.toTaskDTO(task)
	}

	count, _ := s.taskRepo.CountByUser(ctx, userID, userType, status)
	return dtos, count, nil
}

// GetOrderTasks 获取订单的任务列表
func (s *TaskAppService) GetOrderTasks(ctx context.Context, orderID int64) ([]*TaskDTO, error) {
	tasks, err := s.taskRepo.ListByOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	dtos := make([]*TaskDTO, len(tasks))
	for i, task := range tasks {
		dtos[i] = s.toTaskDTO(task)
	}
	return dtos, nil
}

// GetPendingTasks 获取待处理任务列表
func (s *TaskAppService) GetPendingTasks(ctx context.Context, page, size int) ([]*TaskDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	tasks, err := s.taskRepo.ListPending(ctx, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TaskDTO, len(tasks))
	for i, task := range tasks {
		dtos[i] = s.toTaskDTO(task)
	}

	return dtos, int64(len(dtos)), nil
}

// GetUserPendingCount 获取用户待处理任务数量
func (s *TaskAppService) GetUserPendingCount(ctx context.Context, userID int64, userType string) (int64, error) {
	return s.taskRepo.CountPendingByUser(ctx, userID, userType)
}

// ProcessExpiredTasks 处理过期任务
func (s *TaskAppService) ProcessExpiredTasks(ctx context.Context) error {
	// 获取所有已过期的任务
	expiredTasks, err := s.taskRepo.ListExpired(ctx, 0, 1000)
	if err != nil {
		return err
	}

	for _, task := range expiredTasks {
		if task.IsExpired() && task.CanComplete() {
			if err := task.Expire(); err == nil {
				s.taskRepo.Update(ctx, task)
				// 发布任务过期事件
				if s.eventPublisher != nil {
					_ = s.eventPublisher.PublishTaskExpired(ctx, task)
				}
			}
		}
	}

	return nil
}

// CancelOrderTasks 取消订单相关的所有任务
func (s *TaskAppService) CancelOrderTasks(ctx context.Context, orderID int64) error {
	return s.taskRepo.CancelByOrder(ctx, orderID)
}

// CreateOrderTasks 为订单创建相关任务
func (s *TaskAppService) CreateOrderTasks(ctx context.Context, orderID int64) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return fmt.Errorf("订单不存在")
	}

	// 根据订单状态创建相应任务
	switch order.Status {
	case domain.OrderStatusPending:
		// 创建司机接单任务
		// 注意：这里需要找到合适的司机
		// 实际实现中应该由调度系统触发
	case domain.OrderStatusAccepted:
		// 创建司机接乘客任务
		_, _ = s.CreateTaskFromTemplate(ctx, domain.TaskTypeDriverPickup, orderID, order.DriverID, "driver")
	case domain.OrderStatusArriving:
		// 创建开始行程任务
		_, _ = s.CreateTaskFromTemplate(ctx, domain.TaskTypeDriverStartTrip, orderID, order.DriverID, "driver")
	case domain.OrderStatusOnTrip:
		// 创建结束行程任务
		_, _ = s.CreateTaskFromTemplate(ctx, domain.TaskTypeDriverCompleteTrip, orderID, order.DriverID, "driver")
	case domain.OrderStatusCompleted:
		// 创建乘客支付任务（如果需要）
		_, _ = s.CreateTaskFromTemplate(ctx, domain.TaskTypePassengerBillConfirm, orderID, order.PassengerID, "passenger")
		// 创建司机确认收入任务
		_, _ = s.CreateTaskFromTemplate(ctx, domain.TaskTypeDriverBillConfirm, orderID, order.DriverID, "driver")
		// 创建乘客评价任务
		_, _ = s.CreateTaskFromTemplate(ctx, domain.TaskTypePassengerRating, orderID, order.PassengerID, "passenger")
	}

	return nil
}

// generateTaskNo 生成任务编号
func generateTaskNo() string {
	return fmt.Sprintf("TASK%s%d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
}

// getTaskTypeName 获取任务类型名称
func getTaskTypeName(taskType domain.TaskType) string {
	names := map[domain.TaskType]string{
		domain.TaskTypePassengerPayment:     "支付订单",
		domain.TaskTypePassengerRating:      "评价行程",
		domain.TaskTypePassengerTip:         "打赏司机",
		domain.TaskTypePassengerBillConfirm: "确认账单",
		domain.TaskTypeDriverAccept:         "接单",
		domain.TaskTypeDriverPickup:         "接乘客",
		domain.TaskTypeDriverStartTrip:      "开始行程",
		domain.TaskTypeDriverCompleteTrip:   "结束行程",
		domain.TaskTypeDriverBillConfirm:    "确认收入",
		domain.TaskTypeOrderCancel:          "订单取消",
		domain.TaskTypeComplaint:            "处理投诉",
	}

	if name, ok := names[taskType]; ok {
		return name
	}
	return string(taskType)
}

// toTaskDTO 转换为DTO
func (s *TaskAppService) toTaskDTO(task *domain.Task) *TaskDTO {
	if task == nil {
		return nil
	}

	return &TaskDTO{
		ID:            task.ID,
		TaskNo:        task.TaskNo,
		Type:          string(task.Type),
		TypeName:      getTaskTypeName(task.Type),
		Status:        string(task.Status),
		Priority:      string(task.Priority),
		OrderID:       task.OrderID,
		OrderNo:       task.OrderNo,
		Title:         task.Title,
		Description:   task.Description,
		ActionURL:     task.ActionURL,
		ActionText:    task.ActionText,
		CreatedAt:     task.CreatedAt,
		Deadline:      task.Deadline,
		RemainingTime: task.GetRemainingTime(),
		CompletedAt:   task.CompletedAt,
	}
}
