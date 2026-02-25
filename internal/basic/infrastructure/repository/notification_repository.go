package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// MySQLNotificationRepository MySQL通知仓储
type MySQLNotificationRepository struct {
	db *gorm.DB
}

// NewMySQLNotificationRepository 创建MySQL通知仓储
func NewMySQLNotificationRepository(db *gorm.DB) application.NotificationRepository {
	return &MySQLNotificationRepository{db: db}
}

// Save 保存通知
func (r *MySQLNotificationRepository) Save(ctx context.Context, notification *domain.Notification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

// Update 更新通知
func (r *MySQLNotificationRepository) Update(ctx context.Context, notification *domain.Notification) error {
	return r.db.WithContext(ctx).Save(notification).Error
}

// GetByID 根据ID获取通知
func (r *MySQLNotificationRepository) GetByID(ctx context.Context, id int64) (*domain.Notification, error) {
	var notification domain.Notification
	err := r.db.WithContext(ctx).First(&notification, id).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

// GetPendingNotifications 获取待发送的通知
func (r *MySQLNotificationRepository) GetPendingNotifications(ctx context.Context, limit int) ([]*domain.Notification, error) {
	var notifications []*domain.Notification
	err := r.db.WithContext(ctx).
		Where("status = ?", domain.NotificationStatusPending).
		Limit(limit).
		Find(&notifications).Error
	return notifications, err
}

// GetUserNotifications 获取用户通知列表
func (r *MySQLNotificationRepository) GetUserNotifications(ctx context.Context, userID int64, status string, limit, offset int) ([]*domain.Notification, error) {
	var notifications []*domain.Notification
	query := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&notifications).Error
	return notifications, err
}

// MarkAsRead 标记通知为已读
func (r *MySQLNotificationRepository) MarkAsRead(ctx context.Context, notificationID int64) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&domain.Notification{}).
		Where("id = ?", notificationID).
		Updates(map[string]interface{}{
			"status":   domain.NotificationStatusRead,
			"read_at":  &now,
			"updated_at": now,
		}).Error
}

// GetUnreadCount 获取未读通知数量
func (r *MySQLNotificationRepository) GetUnreadCount(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Notification{}).
		Where("user_id = ? AND status IN ?", userID, []domain.NotificationStatus{
			domain.NotificationStatusDelivered,
			domain.NotificationStatusSent,
		}).
		Count(&count).Error
	return count, err
}

// MySQLNotificationTemplateRepository MySQL通知模板仓储
type MySQLNotificationTemplateRepository struct {
	db *gorm.DB
}

// NewMySQLNotificationTemplateRepository 创建MySQL通知模板仓储
func NewMySQLNotificationTemplateRepository(db *gorm.DB) application.NotificationTemplateRepository {
	return &MySQLNotificationTemplateRepository{db: db}
}

// GetByID 根据ID获取模板
func (r *MySQLNotificationTemplateRepository) GetByID(ctx context.Context, id string) (*domain.NotificationTemplate, error) {
	var template domain.NotificationTemplate
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// GetByChannel 根据渠道获取模板
func (r *MySQLNotificationTemplateRepository) GetByChannel(ctx context.Context, channel string) ([]*domain.NotificationTemplate, error) {
	var templates []*domain.NotificationTemplate
	err := r.db.WithContext(ctx).Where("channel = ?", channel).Find(&templates).Error
	return templates, err
}

// RedisNotificationPreferenceRepository Redis通知偏好仓储
type RedisNotificationPreferenceRepository struct {
	redisClient *redis.Client
}

// NewRedisNotificationPreferenceRepository 创建Redis通知偏好仓储
func NewRedisNotificationPreferenceRepository(redisClient *redis.Client) application.NotificationPreferenceRepository {
	return &RedisNotificationPreferenceRepository{redisClient: redisClient}
}

// preferenceKey 生成用户偏好的Redis key
func (r *RedisNotificationPreferenceRepository) preferenceKey(userID int64) string {
	return fmt.Sprintf("notification:preference:%d", userID)
}

// GetByUserID 根据用户ID获取偏好设置
func (r *RedisNotificationPreferenceRepository) GetByUserID(ctx context.Context, userID int64) (*domain.NotificationPreference, error) {
	key := r.preferenceKey(userID)
	data, err := r.redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		// 返回默认设置
		return &domain.NotificationPreference{
			UserID: userID,
			Channels: map[string]bool{
				"sms":   true,
				"push":  true,
				"email": true,
			},
			QuietHoursStart: 22,
			QuietHoursEnd:   8,
			DoNotDisturb:    false,
			UpdatedAt:       time.Now(),
		}, nil
	}
	if err != nil {
		return nil, err
	}

	var preference domain.NotificationPreference
	if err := json.Unmarshal([]byte(data), &preference); err != nil {
		return nil, err
	}

	return &preference, nil
}

// Save 保存偏好设置
func (r *RedisNotificationPreferenceRepository) Save(ctx context.Context, preference *domain.NotificationPreference) error {
	key := r.preferenceKey(preference.UserID)
	data, err := json.Marshal(preference)
	if err != nil {
		return err
	}
	return r.redisClient.Set(ctx, key, data, 0).Err()
}

// RedisOfflineMessageStore Redis离线消息存储
type RedisOfflineMessageStore struct {
	redisClient *redis.Client
}

// NewRedisOfflineMessageStore 创建Redis离线消息存储
func NewRedisOfflineMessageStore(redisClient *redis.Client) *RedisOfflineMessageStore {
	return &RedisOfflineMessageStore{redisClient: redisClient}
}

// offlineMessageKey 生成离线消息的Redis key
func (s *RedisOfflineMessageStore) offlineMessageKey(userID int64) string {
	return fmt.Sprintf("offline:messages:%d", userID)
}

// SaveOfflineMessage 保存离线消息
func (s *RedisOfflineMessageStore) SaveOfflineMessage(ctx context.Context, userID int64, msg interface{}) error {
	key := s.offlineMessageKey(userID)
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	// 使用List存储离线消息
	return s.redisClient.LPush(ctx, key, data).Err()
}

// GetOfflineMessages 获取离线消息
func (s *RedisOfflineMessageStore) GetOfflineMessages(ctx context.Context, userID int64, lastSeqID int64) ([]interface{}, error) {
	key := s.offlineMessageKey(userID)
	// 获取所有离线消息
	results, err := s.redisClient.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	var messages []interface{}
	for _, result := range results {
		var msg interface{}
		if err := json.Unmarshal([]byte(result), &msg); err == nil {
			messages = append(messages, msg)
		}
	}

	return messages, nil
}

// DeleteOfflineMessages 删除离线消息
func (s *RedisOfflineMessageStore) DeleteOfflineMessages(ctx context.Context, userID int64, seqIDs []int64) error {
	key := s.offlineMessageKey(userID)
	// 简化处理，删除所有离线消息
	return s.redisClient.Del(ctx, key).Err()
}
