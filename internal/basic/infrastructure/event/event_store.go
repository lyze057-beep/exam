package event

import (
	"context"
	"encoding/json"
	"fmt"

	"6/work/exam/internal/basic/domain"

	"gorm.io/gorm"
)

// EventRecord 事件记录（数据库表结构）
type EventRecord struct {
	ID            int64           `gorm:"primaryKey" json:"id"`
	EventID       string          `gorm:"index" json:"event_id"`
	EventType     string          `gorm:"index" json:"event_type"`
	AggregateID   string          `gorm:"index" json:"aggregate_id"`
	AggregateType string          `json:"aggregate_type"`
	Version       int             `json:"version"`
	Payload       json.RawMessage `gorm:"type:json" json:"payload"`
	OccurredAt    int64           `json:"occurred_at"`
}

// TableName 表名
func (EventRecord) TableName() string {
	return "event_store"
}

// MySQLEventStore MySQL事件存储
type MySQLEventStore struct {
	db *gorm.DB
}

// NewMySQLEventStore 创建MySQL事件存储
func NewMySQLEventStore(db *gorm.DB) domain.EventStore {
	// 自动迁移表结构
	_ = db.AutoMigrate(&EventRecord{})
	return &MySQLEventStore{db: db}
}

// SaveEvent 保存单个事件
func (s *MySQLEventStore) SaveEvent(ctx context.Context, event domain.Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	record := &EventRecord{
		EventID:       event.GetEventID(),
		EventType:     event.GetEventType(),
		AggregateID:   event.GetAggregateID(),
		AggregateType: event.GetAggregateType(),
		Version:       event.GetVersion(),
		Payload:       payload,
		OccurredAt:    event.GetTimestamp().Unix(),
	}

	return s.db.WithContext(ctx).Create(record).Error
}

// SaveEvents 批量保存事件
func (s *MySQLEventStore) SaveEvents(ctx context.Context, events []domain.Event) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, event := range events {
			if err := s.SaveEvent(ctx, event); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetEvents 获取聚合根的所有事件
func (s *MySQLEventStore) GetEvents(ctx context.Context, aggregateID string) ([]domain.Event, error) {
	var records []EventRecord
	err := s.db.WithContext(ctx).
		Where("aggregate_id = ?", aggregateID).
		Order("version ASC").
		Find(&records).Error
	if err != nil {
		return nil, err
	}

	events := make([]domain.Event, 0, len(records))
	for _, record := range records {
		event, err := s.deserializeEvent(&record)
		if err != nil {
			continue
		}
		events = append(events, event)
	}

	return events, nil
}

// GetEventsByType 根据类型获取事件
func (s *MySQLEventStore) GetEventsByType(ctx context.Context, eventType string, limit int) ([]domain.Event, error) {
	var records []EventRecord
	query := s.db.WithContext(ctx).
		Where("event_type = ?", eventType).
		Order("occurred_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&records).Error
	if err != nil {
		return nil, err
	}

	events := make([]domain.Event, 0, len(records))
	for _, record := range records {
		event, err := s.deserializeEvent(&record)
		if err != nil {
			continue
		}
		events = append(events, event)
	}

	return events, nil
}

// deserializeEvent 反序列化事件
func (s *MySQLEventStore) deserializeEvent(record *EventRecord) (domain.Event, error) {
	switch record.EventType {
	case "order_created":
		var event domain.OrderCreatedEvent
		if err := json.Unmarshal(record.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_assigned":
		var event domain.OrderAssignedEvent
		if err := json.Unmarshal(record.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_status_changed":
		var event domain.OrderStatusChangedEvent
		if err := json.Unmarshal(record.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_cancelled":
		var event domain.OrderCancelledEvent
		if err := json.Unmarshal(record.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_completed":
		var event domain.OrderCompletedEvent
		if err := json.Unmarshal(record.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	default:
		return nil, fmt.Errorf("unknown event type: %s", record.EventType)
	}
}

// GetNextVersion 获取下一个版本号
func (s *MySQLEventStore) GetNextVersion(ctx context.Context, aggregateID string) (int, error) {
	var maxVersion int
	err := s.db.WithContext(ctx).
		Model(&EventRecord{}).
		Where("aggregate_id = ?", aggregateID).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion).Error
	if err != nil {
		return 0, err
	}
	return maxVersion + 1, nil
}
