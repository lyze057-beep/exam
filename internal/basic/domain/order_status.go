package domain

// OrderStatus represents lifecycle state of an order.
type OrderStatus int

const (
	OrderStatusPending   OrderStatus = iota // 待派单
	OrderStatusAccepted                     // 已接单
	OrderStatusArriving                     // 接驾中
	OrderStatusOnTrip                       // 行程中
	OrderStatusCompleted                    // 已完成
	OrderStatusCancelled                    // 已取消
)

func (s OrderStatus) String() string {
	switch s {
	case OrderStatusPending:
		return "PENDING"
	case OrderStatusAccepted:
		return "ACCEPTED"
	case OrderStatusArriving:
		return "ARRIVING"
	case OrderStatusOnTrip:
		return "ON_TRIP"
	case OrderStatusCompleted:
		return "COMPLETED"
	case OrderStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}
