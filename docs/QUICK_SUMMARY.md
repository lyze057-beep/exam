# 订单服务四接口 - 三性六讲速成版

## 讲需求（Requirement）
四个接口完成订单全生命周期：CreateOrder 创建、CancelOrder 取消、GetOrder 查询、GetCurrentTrip 获取当前行程。支持幂等、权限验证、缓存加速。

## 讲难点（Challenge）
- 并发幂等性：同一请求多次提交要返回相同订单
- 状态机一致：只能在特定状态下操作（Pending/Accepted 才能取消）
- 缓存一致性：DB 与缓存的数据同步延迟
- 权限隔离：确保用户只能操作自己的订单

## 讲方法（Metod）
- 使用 CAS（Compare And Swap）在缓存中预留幂等 key，防止并发重复
- 事务隔离级别 Repeatable Read 保证状态读写一致
- 缓存优先查询（L1 进程 → L2 Redis → L3 DB），失败自动降级
- 权限检查 + 状态枚举校验

## 讲解决（Solution）
```
CreateOrder: 缓存 reserve → DB 写 → 异步缓存回写
            费用精确到分，避免浮点误差

CancelOrder: 读取订单 → 权限检查 → 状态机检查 → DB 更新 → 缓存清理

GetOrder: 缓存 miss → DB 查询 → 回写缓存（异步失败可接受）

GetCurrentTrip: 遍历乘客订单 → 筛选 active 状态 → 返回第一条
```

## 讲拓展（Extension）
- CreateOrder：真实地图 API 计算费用、优惠券减免、动态定价
- CancelOrder：自动退款、取消原因统计、黑名单管理
- GetOrder：订单评价、支付信息、行程历史、实时位置
- GetCurrentTrip：司机端查询、拼车支持、分享行程、AR 导航

## 讲双新（Innovation）
- 事件驱动：订单变化发布事件，供其他系统订阅（推荐、通知）
- 异构存储：热数据 Redis → 温数据 MySQL → 冷数据 ES/湖仓
- AI 赋能：根据历史预测下单时间、目的地，提前调度资源
- 区块链：订单写链存证，防篡改溯源

## 三性指标

### 正确性
✓ 幂等性：CAS 缓存保证重复请求同一 order_id
✓ 权限：密码校验 + 身份鉴权，非所有者拒绝
✓ 状态机：状态枚举强校验，非法状态转移拒绝

### 可靠性
✓ 缓存失败自动降级至 DB，不影响可用性
✓ 并发安全：内存 repo 用 sync.Mutex，DB 用事务隔离
✓ 边界处理：不存在订单返回 nil 非错误，数据丢失告警

### 性能
✓ CreateOrder：< 100ms（DB 写 + 缓存异步）
✓ CancelOrder：< 50ms（单记录更新）
✓ GetOrder：< 20ms（缓存命中）
✓ GetCurrentTrip：< 10ms（缓存预热）

目标 QPS：CreateOrder 1000 / CancelOrder 500 / GetOrder 5000 / GetCurrentTrip 10000

## 总结
通过幂等性保证、事务隔离、多级缓存、权限验证四项核心设计，
实现了高可用、高性能、强一致的订单服务。
h