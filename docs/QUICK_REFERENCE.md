# 订单服务接口 - 三性六讲快速参考

## 📋 四个接口速查表

### CreateOrder - 创建订单
| 维度 | 内容 |
|------|------|
| **需求** | 创建新订单，计算费用，支持幂等 |
| **难点** | 并发幂等、缓存一致性、高并发 |
| **解决** | CAS 缓存 reserve + DB 写 + 异步缓存回写 |
| **拓展** | 真实地图API、优惠券、动态定价、分片 |
| **优化** | 异步缓存、连接池调优、预生成号码 |
| **双新** | 事件驱动、预缓存、异构存储、ML 预测 |
| **目标** | 100ms 内 / 1000 QPS / 正确性 100% |

### CancelOrder - 取消订单
| 维度 | 内容 |
|------|------|
| **需求** | 在 Pending/Accepted 状态可取消，需权限验证 |
| **难点** | 状态机一致性、竞态条件、权限隔离 |
| **解决** | 事务隔离 + 乐观锁 + 身份验证 + 状态枚举 |
| **拓展** | 退款流程、取消原因、黑名单、申诉、对账 |
| **优化** | 部分更新、软删除、缓存失效主动清理 |
| **双新** | 实时通知、智能补偿、反欺诈检测 |
| **目标** | 50ms 内 / 500 QPS / 权限 100% |

### GetOrder - 查询订单详情
| 维度 | 内容 |
|------|------|
| **需求** | 返回订单完整信息，支持多角色查询 |
| **难点** | 缓存一致性、权限隔离、缓存穿透 |
| **解决** | 多级缓存 + BloomFilter 穿透防护 + 角色鉴权 |
| **拓展** | 行程详情、历史查询、评价、支付信息 |
| **优化** | L1+L2+L3 缓存、异步预热、读写分离、SQL 索引 |
| **双新** | 实时地图、AR 导航、链上存证、零知识证明 |
| **目标** | 20ms 内 / 5000 QPS / 缓存命中率 95%+ |

### GetCurrentTrip - 获取当前行程
| 维度 | 内容 |
|------|------|
| **需求** | 返回乘客当前进行中的订单（若有） |
| **难点** | 定义"当前"、多订单去重、实时性 |
| **解决** | 状态枚举 + 缓存 key = trip:{passenger_id} + 订单完成时清缓存 |
| **拓展** | 司机查询、流转动画、位置集成、拼车、分享 |
| **优化** | 专用缓存结构、预加载、订阅推送、主动失效 |
| **双新** | 实时地图、AR 导航、区块链验证 |
| **目标** | 10ms 内 / 10000 QPS / 实时性 < 100ms |

---

## 🛠️ 三性指标对标

### 正确性 (Correctness)
**CreateOrder**：
```
✓ 幂等性：CAS 缓存保证同一 request_id 仅创建一个订单
✓ 参数验证：passenger_id, from, to 非空检查
✓ 费用精度：整数分而非浮点
```

**CancelOrder**：
```
✓ 权限验证：confirm(o.PassengerID == passengerID)
✓ 状态机：仅 Pending/Accepted 可取消
✓ 事务隔离：Repeatable Read 防脏读
```

**GetOrder**：
```
✓ 序列化一致：Protobuf 强类型
✓ 状态映射：Status.String() 准确
✓ 时间精度：统一 Unix 时间戳
```

**GetCurrentTrip**：
```
✓ 状态定义清晰：Pending/Accepted/Arriving/OnTrip 为进行中
✓ 多订单排序：返回最新的活跃订单
✓ 边界处理：无活跃订单返回 nil（非错误）
```

### 可靠性 (Reliability)
**全局策略**：
```
1. 缓存降级：缓存失败 → DB 查询（性能降低但功能保证）
2. 重试机制：网络错误 3 次重试，指数退避
3. 熔断保护：缓存连续失败触发熔断，直接用 DB
4. 监控告警：关键操作失败立即告警
```

**关键点**：
- 缓存与 DB 不一致时优先返回 DB 数据
- 业务异常返回特定 code（404/500）而非异常堆栈
- 幂等操作允许重试而无副作用

### 性能 (Performance)
| 接口 | P50 | P99 | 缓存命中 | 目标 QPS |
|------|-----|-----|---------|---------|
| CreateOrder | 50ms | 200ms | N/A | 1000 |
| CancelOrder | 40ms | 150ms | - | 500 |
| GetOrder | 20ms | 100ms | 95%+ | 5000 |
| GetCurrentTrip | 10ms | 50ms | 90%+ | 10000 |

**优化点**：
- 异步缓存写：不阻塞主流程
- 连接池化：避免频繁创建连接
- 索引优化：passenger_id, status 建立联合索引
- 读写分离：查询走从库降低主库压力

---

## 📊 测试清单

### 正确性测试
- [ ] CreateOrder：幂等性（并发 10+ 同 request_id）
- [ ] CreateOrder：参数校验（空值、负数）
- [ ] CancelOrder：权限检查（非所有者被拒）
- [ ] CancelOrder：状态机（非 Pending/Accepted 被拒）
- [ ] GetOrder：返回信息完整性
- [ ] GetCurrentTrip：状态过滤正确

### 可靠性测试
- [ ] 缓存 miss 情况（从 DB 恢复）
- [ ] 缓存 fail-over（缓存不可用降级 DB）
- [ ] 并发读写（10+ 并发无竞态）
- [ ] 不存在订单（返回 nil 非错误）
- [ ] 网络超时重试（3 次重试成功）

### 性能测试
- [ ] CreateOrder：100ms SLA（P99）
- [ ] CancelOrder：50ms SLA（P99）
- [ ] GetOrder：20ms SLA（P99，缓存命中）
- [ ] GetCurrentTrip：10ms SLA（P99）
- [ ] 缓存命中率 > 90%
- [ ] QPS 压力测试（目标 QPS * 1.5 倍）

---

## 🚀 实现优先级

### Phase 1 - MVP（2 周）
```
✓ 四个基础接口实现
✓ 幂等性保证（缓存 reserve）
✓ 权限验证（身份检查）
✓ 基础错误处理
✓ 单元测试 > 80% 覆盖率
```

### Phase 2 - 增强（2 周）
```
✓ 多级缓存（L1 进程 + L2 Redis + L3 DB）
✓ 事件驱动（订单状态变化发布事件）
✓ 监控告警（Prometheus + 告警规则）
✓ 链路追踪（Jaeger/SkyWalking）
✓ 集成测试 + 压力测试
```

### Phase 3 - 优化（2 周）
```
✓ 分片扩展（按 passenger_id 分片）
✓ 读写分离（主从复制）
✓ 智能缓存预热
✓ 反欺诈检测（ML 模型）
✓ 链上存证（区块链）
```

---

## 📝 关键代码片段

### 幂等性实现
```go
// 1. 尝试预留幂等 key
idempKey := "order:idempotency:" + requestID
ok, err := s.cache.ReserveIdempotency(ctx, idempKey, 2*time.Minute)
if err != nil {
    return nil, err
}

// 2. 若已被预留，查询已存订单
if !ok {
    if oid, err := s.cache.GetIdempotency(ctx, idempKey); err == nil && oid != 0 {
        if existing, err := s.repo.GetByID(ctx, oid); err == nil && existing != nil {
            return existing, nil
        }
    }
    return nil, errors.New("duplicate request")
}

// 3. 创建新订单并绑定幂等 key
o := &domain.Order{...}
s.repo.Create(ctx, o)
s.cache.SetIdempotency(ctx, idempKey, o.ID, 24*time.Hour)
return o, nil
```

### 缓存优先查询
```go
func (s *OrderAppService) GetOrder(ctx context.Context, orderID int64) (*domain.Order, error) {
    // L1：缓存查询
    if o, err := s.cache.GetOrder(ctx, orderID); err == nil && o != nil {
        return o, nil
    }
    
    // L2：DB 查询
    o, err := s.repo.GetByID(ctx, orderID)
    if err != nil || o == nil {
        return nil, err
    }
    
    // L3：异步回写缓存（失败不影响主流程）
    go s.cache.SetOrder(ctx, o)
    return o, nil
}
```

### 权限与状态验证
```go
func (s *OrderAppService) CancelOrder(ctx context.Context, orderID, passengerID int64) error {
    o, err := s.repo.GetByID(ctx, orderID)
    if err != nil || o == nil {
        return errors.New("order not found")
    }
    
    // 权限检查
    if o.PassengerID != passengerID {
        return errors.New("permission denied")
    }
    
    // 状态机检查
    if !(o.Status == domain.OrderStatusPending || o.Status == domain.OrderStatusAccepted) {
        return errors.New("cannot cancel in current status")
    }
    
    // 执行取消
    o.Status = domain.OrderStatusCancelled
    o.UpdatedAt = time.Now()
    return s.repo.Update(ctx, o)
}
```

---

## 🎯 监控与告警

### 关键指标（KPI）
```
1. 可用性：接口 99.9% 可用（月度）
2. 延迟：P99 响应时间 < 200ms
3. 吞吐：支持 10K+ QPS
4. 错误率：业务错误率 < 0.1%
5. 缓存命中率：> 95%（Get 接口）
```

### 告警规则
```
- CreateOrder P99 > 500ms → 告警
- 缓存命中率 < 80% → 告警
- DB 连接池饱和 > 90% → 告警
- 5 分钟内错误率 > 1% → 告警
- 重试次数 > 预期 5% → 告警
```

---

## 🔗 相关文档
- [详细设计文档](./DESIGN.md)
- [集成测试用例](../application/order_integration_test.go)
- [Proto 定义](../../api/rpc/order.proto)
