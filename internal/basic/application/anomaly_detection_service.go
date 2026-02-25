package application

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// AnomalyType 异常类型
const (
	AnomalyTypeFrequentCancel    = "frequent_cancel"    // 频繁取消
	AnomalyTypeInstantCancel     = "instant_cancel"     // 立即取消
	AnomalyTypeGeographicAnomaly = "geographic_anomaly" // 地理异常
	AnomalyTypePaymentAnomaly    = "payment_anomaly"    // 支付异常
	AnomalyTypeUnusualPattern    = "unusual_pattern"    // 异常模式
)

// UserRiskScore 用户风险评分
type UserRiskScore struct {
	UserID        int64     `json:"user_id"`
	UserType      string    `json:"user_type"`  // passenger, driver
	RiskScore     float64   `json:"risk_score"` // 0-1, 1 为最高风险
	LastUpdatedAt time.Time `json:"last_updated_at"`
	IsBlacklisted bool      `json:"is_blacklisted"`
	Reason        string    `json:"reason,omitempty"` // 黑名单原因
}

// AnomalyRecord 异常行为记录
type AnomalyRecord struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	AnomalyType string    `json:"anomaly_type"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"` // low, medium, high
	CreatedAt   time.Time `json:"created_at"`
	IsResolved  bool      `json:"is_resolved"`
}

// RiskDetectionRepository 风险检测仓储
type RiskDetectionRepository interface {
	SaveAnomalyRecord(ctx context.Context, record *AnomalyRecord) error
	GetAnomalyRecords(ctx context.Context, userID int64, limit int) ([]*AnomalyRecord, error)
	SaveUserRiskScore(ctx context.Context, score *UserRiskScore) error
	GetUserRiskScore(ctx context.Context, userID int64) (*UserRiskScore, error)
	AddToBlacklist(ctx context.Context, userID int64, reason string, expiry time.Duration) error
	IsBlacklisted(ctx context.Context, userID int64) (bool, error)
}

// RiskDetectionCache 风险检测缓存（Redis）
type RiskDetectionCache interface {
	IncrementCancelCount(ctx context.Context, userID int64) (int, error)
	GetCancelCount(ctx context.Context, userID int64) (int, error)
	SetLastCancelTime(ctx context.Context, userID int64) error
	GetLastCancelTime(ctx context.Context, userID int64) (*time.Time, error)
	IncrementOrderCount(ctx context.Context, userID int64) (int, error)
	SetBlacklist(ctx context.Context, userID int64, expiry time.Duration) error
	IsBlacklisted(ctx context.Context, userID int64) (bool, error)
}

// AnomalyDetectionService 异常检测服务
type AnomalyDetectionService struct {
	repo  RiskDetectionRepository
	cache RiskDetectionCache

	blacklist   map[int64]*time.Time // 用户ID → 黑名单过期时间
	blacklistMu sync.RWMutex
}

// NewAnomalyDetectionService 创建异常检测服务
func NewAnomalyDetectionService(repo RiskDetectionRepository, cache RiskDetectionCache) *AnomalyDetectionService {
	return &AnomalyDetectionService{
		repo:      repo,
		cache:     cache,
		blacklist: make(map[int64]*time.Time),
	}
}

// CheckCancelAnomaly 检查取消异常
func (ads *AnomalyDetectionService) CheckCancelAnomaly(ctx context.Context, userID int64, orderCreatedTime time.Time) (bool, *AnomalyRecord) {
	anomaly := &AnomalyRecord{
		UserID:    userID,
		CreatedAt: time.Now(),
	}

	// 规则1：24小时内取消订单超过5次
	cancelCount, _ := ads.cache.GetCancelCount(ctx, userID)
	if cancelCount > 5 {
		anomaly.AnomalyType = AnomalyTypeFrequentCancel
		anomaly.Description = fmt.Sprintf("User cancelled %d orders in 24 hours", cancelCount)
		anomaly.Severity = "high"
		return true, anomaly
	}

	// 规则2：连续取消间隔小于5分钟
	lastCancelTime, _ := ads.cache.GetLastCancelTime(ctx, userID)
	if lastCancelTime != nil && time.Since(*lastCancelTime) < 5*time.Minute {
		anomaly.AnomalyType = AnomalyTypeFrequentCancel
		anomaly.Description = "User cancelled orders within 5 minutes interval"
		anomaly.Severity = "medium"
		return true, anomaly
	}

	// 规则3：创建订单后立即取消（< 10s）
	if time.Since(orderCreatedTime) < 10*time.Second {
		anomaly.AnomalyType = AnomalyTypeInstantCancel
		anomaly.Description = "User cancelled order within 10 seconds"
		anomaly.Severity = "low"
		return true, anomaly
	}

	return false, nil
}

// CheckGeographicAnomaly 检查地理异常
func (ads *AnomalyDetectionService) CheckGeographicAnomaly(ctx context.Context, userID int64, oldLng, oldLat, newLng, newLat float64, timeDelta time.Duration) (bool, *AnomalyRecord) {
	anomaly := &AnomalyRecord{
		UserID:      userID,
		AnomalyType: AnomalyTypeGeographicAnomaly,
		CreatedAt:   time.Now(),
	}

	// 简化的地理计算：计算两点之间的大致距离（km）
	distance := calculateDistance(oldLng, oldLat, newLng, newLat)

	// 如果5分钟内移动超过1000公里，认为异常
	if timeDelta < 5*time.Minute && distance > 1000 {
		anomaly.Description = fmt.Sprintf("User moved %.2f km in %d minutes", distance, int(timeDelta.Minutes()))
		anomaly.Severity = "high"
		return true, anomaly
	}

	return false, nil
}

// CheckPaymentAnomaly 检查支付异常
func (ads *AnomalyDetectionService) CheckPaymentAnomaly(ctx context.Context, userID int64, amount int64, paymentMethod string) (bool, *AnomalyRecord) {
	anomaly := &AnomalyRecord{
		UserID:      userID,
		AnomalyType: AnomalyTypePaymentAnomaly,
		CreatedAt:   time.Now(),
	}

	// 规则：单笔订单金额超过 5000 元
	if amount > 500000 { // 5000元 = 500000分
		anomaly.Description = fmt.Sprintf("Order amount %.2f Yuan exceeds normal range", float64(amount)/100.0)
		anomaly.Severity = "medium"
		return true, anomaly
	}

	// 规则：频繁更换支付方式
	orderCount, _ := ads.cache.IncrementOrderCount(ctx, userID)
	if orderCount > 1 {
		// 这里可以加入更复杂的支付方式切换检测逻辑
	}

	return false, nil
}

// ProcessAnomaly 处理异常
func (ads *AnomalyDetectionService) ProcessAnomaly(ctx context.Context, record *AnomalyRecord) error {
	// 保存异常记录
	if err := ads.repo.SaveAnomalyRecord(ctx, record); err != nil {
		return err
	}

	// 更新用户风险评分
	riskScore := ads.calculateRiskScore(ctx, record.UserID)
	score := &UserRiskScore{
		UserID:        record.UserID,
		UserType:      "passenger",
		RiskScore:     riskScore,
		LastUpdatedAt: time.Now(),
	}

	if err := ads.repo.SaveUserRiskScore(ctx, score); err != nil {
		return err
	}

	// 如果风险评分过高，加入黑名单
	if riskScore > 0.8 {
		_ = ads.repo.AddToBlacklist(ctx, record.UserID, record.Description, 24*time.Hour)
		_ = ads.cache.SetBlacklist(ctx, record.UserID, 24*time.Hour)

		// 更新本地黑名单
		ads.blacklistMu.Lock()
		expiry := time.Now().Add(24 * time.Hour)
		ads.blacklist[record.UserID] = &expiry
		ads.blacklistMu.Unlock()
	}

	// 异步发送告警
	go func() {
		// 可集成监控系统、钉钉等通知
		fmt.Printf("[ANOMALY] UserID: %d, Type: %s, Severity: %s\n", record.UserID, record.AnomalyType, record.Severity)
	}()

	return nil
}

// IsUserBlacklisted 检查用户是否在黑名单
func (ads *AnomalyDetectionService) IsUserBlacklisted(ctx context.Context, userID int64) (bool, error) {
	// 先检查本地黑名单缓存
	ads.blacklistMu.RLock()
	expiry, exists := ads.blacklist[userID]
	ads.blacklistMu.RUnlock()

	if exists && time.Now().Before(*expiry) {
		return true, nil
	}

	// 检查缓存
	inCache, err := ads.cache.IsBlacklisted(ctx, userID)
	if err == nil && inCache {
		return true, nil
	}

	// 检查数据库
	inDB, err := ads.repo.IsBlacklisted(ctx, userID)
	if err != nil {
		return false, err
	}

	return inDB, nil
}

// GetUserRiskScore 获取用户风险评分
func (ads *AnomalyDetectionService) GetUserRiskScore(ctx context.Context, userID int64) (*UserRiskScore, error) {
	return ads.repo.GetUserRiskScore(ctx, userID)
}

// calculateRiskScore 计算用户风险评分
func (ads *AnomalyDetectionService) calculateRiskScore(ctx context.Context, userID int64) float64 {
	// 基础风险分数
	score := 0.0

	// 获取异常记录
	records, err := ads.repo.GetAnomalyRecords(ctx, userID, 10)
	if err != nil || len(records) == 0 {
		return 0.0
	}

	// 统计最近异常
	highSeverityCount := 0
	for _, record := range records {
		if record.Severity == "high" {
			highSeverityCount++
		}
	}

	// 风险评分计算
	score = float64(highSeverityCount) * 0.2

	// 异常频率
	recentCount := 0
	for _, record := range records {
		if time.Since(record.CreatedAt) < 24*time.Hour {
			recentCount++
		}
	}

	if recentCount > 5 {
		score += 0.3
	}

	// 限制分数在 0-1 之间
	if score > 1.0 {
		score = 1.0
	}

	return score
}

// calculateDistance 计算两点之间的距离（简化计算，单位：km）
func calculateDistance(lng1, lat1, lng2, lat2 float64) float64 {
	// 使用简化的欧几里得距离公式
	// 实际应用中应使用 Haversine 公式
	dLng := lng2 - lng1
	dLat := lat2 - lat1
	return (dLng*dLng + dLat*dLat) * 111 // 1度约111km
}
