package application

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MetricType 指标类型
const (
	MetricTypeLatency    = "latency"
	MetricTypeErrorRate  = "error_rate"
	MetricTypeQPS        = "qps"
	MetricTypeCacheHit   = "cache_hit_rate"
	MetricTypeConnection = "connection_count"
)

// Metric 指标数据
type Metric struct {
	Name       string            `json:"name"`
	MetricType string            `json:"metric_type"`
	Value      float64           `json:"value"`
	Timestamp  time.Time         `json:"timestamp"`
	Tags       map[string]string `json:"tags"`
}

// Alert 告警
type Alert struct {
	ID        string     `json:"id"`
	RuleName  string     `json:"rule_name"`
	Severity  string     `json:"severity"` // critical, warning, info
	Message   string     `json:"message"`
	CreatedAt time.Time  `json:"created_at"`
	AckAt     *time.Time `json:"ack_at,omitempty"`
	IsAcknow  bool       `json:"is_acknow"`
}

// MetricsCollector 指标收集器
type MetricsCollector interface {
	RecordLatency(name string, duration time.Duration, tags map[string]string)
	RecordError(name string, code string, tags map[string]string)
	RecordGauge(name string, value float64, tags map[string]string)
	GetMetrics(name string) []*Metric
}

// MonitorService 监控服务
type MonitorService struct {
	collector MetricsCollector
	alerts    []*Alert
	alertMu   sync.RWMutex
	rules     []*AlertRule
}

// AlertRule 告警规则
type AlertRule struct {
	Name          string        // 规则名称
	Condition     string        // 告警条件（如: latency_p99 > 200）
	Duration      time.Duration // 告警持续时间
	Severity      string        // 告警级别
	Message       string        // 告警信息
	LastTriggered *time.Time    // 上次触发时间
	CoolDown      time.Duration // 告警冷却时间
}

// NewMonitorService 创建监控服务
func NewMonitorService(collector MetricsCollector) *MonitorService {
	return &MonitorService{
		collector: collector,
		alerts:    make([]*Alert, 0),
		rules:     make([]*AlertRule, 0),
	}
}

// AddAlertRule 添加告警规则
func (ms *MonitorService) AddAlertRule(rule *AlertRule) {
	ms.rules = append(ms.rules, rule)
}

// RecordAPILatency 记录 API 延迟
func (ms *MonitorService) RecordAPILatency(apiName string, duration time.Duration) {
	tags := map[string]string{"api": apiName}
	ms.collector.RecordLatency("api_latency", duration, tags)

	// 检查是否超过 P99 阈值（200ms）
	if duration > 200*time.Millisecond {
		ms.triggerAlert("APILatencyP99High", fmt.Sprintf("API %s P99 latency exceeds 200ms", apiName), "warning", tags)
	}
}

// RecordAPIError 记录 API 错误
func (ms *MonitorService) RecordAPIError(apiName string, errorCode string) {
	tags := map[string]string{"api": apiName, "error": errorCode}
	ms.collector.RecordError("api_error", errorCode, tags)
}

// RecordCacheHitRate 记录缓存命中率
func (ms *MonitorService) RecordCacheHitRate(rate float64) {
	tags := map[string]string{}
	ms.collector.RecordGauge("cache_hit_rate", rate, tags)

	// 检查是否低于 90%
	if rate < 0.9 {
		ms.triggerAlert("CacheHitRateLow", fmt.Sprintf("Cache hit rate is %.2f%%, below 90%%", rate*100), "warning", tags)
	}
}

// RecordConnectionCount 记录连接数
func (ms *MonitorService) RecordConnectionCount(count int) {
	tags := map[string]string{"type": "websocket"}
	ms.collector.RecordGauge("connection_count", float64(count), tags)
}

// GetMetrics 获取指标
func (ms *MonitorService) GetMetrics(metricName string) []*Metric {
	return ms.collector.GetMetrics(metricName)
}

// GetAlerts 获取告警列表
func (ms *MonitorService) GetAlerts(unackOnly bool) []*Alert {
	ms.alertMu.RLock()
	defer ms.alertMu.RUnlock()

	if !unackOnly {
		alerts := make([]*Alert, len(ms.alerts))
		copy(alerts, ms.alerts)
		return alerts
	}

	// 只返回未确认告警
	var unackAlerts []*Alert
	for _, alert := range ms.alerts {
		if !alert.IsAcknow {
			unackAlerts = append(unackAlerts, alert)
		}
	}
	return unackAlerts
}

// AcknowledgeAlert 确认告警
func (ms *MonitorService) AcknowledgeAlert(alertID string) error {
	ms.alertMu.Lock()
	defer ms.alertMu.Unlock()

	for _, alert := range ms.alerts {
		if alert.ID == alertID {
			now := time.Now()
			alert.AckAt = &now
			alert.IsAcknow = true
			return nil
		}
	}

	return fmt.Errorf("alert not found: %s", alertID)
}

// triggerAlert 触发告警
func (ms *MonitorService) triggerAlert(ruleName string, message string, severity string, tags map[string]string) {
	ms.alertMu.Lock()
	defer ms.alertMu.Unlock()

	// 检查是否已存在相同规则的未确认告警
	for _, alert := range ms.alerts {
		if alert.RuleName == ruleName && !alert.IsAcknow {
			// 已存在未确认告警，不再重复发送
			return
		}
	}

	alert := &Alert{
		ID:        fmt.Sprintf("%s_%d", ruleName, time.Now().Unix()),
		RuleName:  ruleName,
		Severity:  severity,
		Message:   message,
		CreatedAt: time.Now(),
		IsAcknow:  false,
	}

	ms.alerts = append(ms.alerts, alert)

	// 异步发送告警通知
	go ms.notifyAlert(alert)
}

// notifyAlert 发送告警通知（实现待补充）
func (ms *MonitorService) notifyAlert(alert *Alert) {
	// 可以集成钉钉、邮件、短信等通知服务
	// 这里仅作示例
	fmt.Printf("[ALERT] %s - %s (Severity: %s)\n", alert.RuleName, alert.Message, alert.Severity)
}

// Health 健康检查
type Health struct {
	Status      string            `json:"status"` // healthy, degraded, unavailable
	ServiceName string            `json:"service_name"`
	Timestamp   time.Time         `json:"timestamp"`
	Checks      map[string]string `json:"checks"`
}

// HealthService 健康检查服务
type HealthService struct {
	monitor *MonitorService
}

// NewHealthService 创建健康检查服务
func NewHealthService(monitor *MonitorService) *HealthService {
	return &HealthService{
		monitor: monitor,
	}
}

// Check 执行健康检查
func (hs *HealthService) Check(ctx context.Context) *Health {
	checks := make(map[string]string)
	status := "healthy"

	// 获取缓存命中率
	metrics := hs.monitor.GetMetrics("cache_hit_rate")
	if len(metrics) > 0 && metrics[0].Value < 0.8 {
		checks["cache"] = "degraded"
		status = "degraded"
	} else {
		checks["cache"] = "ok"
	}

	// 获取未确认告警数
	alerts := hs.monitor.GetAlerts(true)
	if len(alerts) > 5 {
		checks["alerts"] = "too_many_unack_alerts"
		status = "degraded"
	} else if len(alerts) > 0 {
		checks["alerts"] = "some_unack_alerts"
	} else {
		checks["alerts"] = "ok"
	}

	return &Health{
		Status:      status,
		ServiceName: "OrderService",
		Timestamp:   time.Now(),
		Checks:      checks,
	}
}
