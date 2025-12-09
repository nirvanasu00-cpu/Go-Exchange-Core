package types

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderSide 定义订单方向（买入/卖出）
type OrderSide string

const (
	Buy  OrderSide = "BUY"
	Sell OrderSide = "SELL"
)

// OrderType 定义订单类型（限价单/市价单）
type OrderType string

const (
	Limit  OrderType = "LIMIT"
	Market OrderType = "MARKET"
)

// Order 表示一个交易订单
// 使用decimal.Decimal确保金融计算的精度安全，避免浮点数精度问题
// 使用time.Time确保时间戳的精确性和可读性
type Order struct {
	ID        int64           `json:"id"`         // 订单唯一标识
	Symbol    string          `json:"symbol"`     // 交易对符号，如"BTC/USD"
	Side      OrderSide       `json:"side"`       // 订单方向：买入或卖出
	Type      OrderType       `json:"type"`       // 订单类型：限价单或市价单
	Price     decimal.Decimal `json:"price"`      // 价格（市价单时可能为0）
	Amount    decimal.Decimal `json:"amount"`     // 数量
	Timestamp time.Time       `json:"timestamp"`  // 订单创建时间戳
}

// Trade 表示一次成功的交易匹配
// 记录买卖双方的订单信息和成交详情
type Trade struct {
	ID        int64           `json:"id"`         // 交易唯一标识
	Symbol    string          `json:"symbol"`     // 交易对符号
	BuyOrderID int64          `json:"buy_order_id"`   // 买单ID
	SellOrderID int64         `json:"sell_order_id"`  // 卖单ID
	Price     decimal.Decimal `json:"price"`      // 成交价格
	Amount    decimal.Decimal `json:"amount"`     // 成交数量
	Timestamp time.Time       `json:"timestamp"`  // 成交时间戳
}

// OrderBook 表示订单簿，包含买单和卖单列表
// 使用切片而不是链表，因为：
// 1. 切片在Go中具有更好的缓存局部性
// 2. 订单簿需要频繁的插入和删除操作，切片在内存连续访问上更高效
// 3. 对于金融交易系统，内存访问模式对性能至关重要
type OrderBook struct {
	Symbol string   `json:"symbol"` // 交易对符号
	Bids   []*Order `json:"bids"`   // 买单列表，按价格从高到低排序
	Asks   []*Order `json:"asks"`   // 卖单列表，按价格从低到高排序
}

// NewOrder 创建一个新的订单
func NewOrder(id int64, symbol string, side OrderSide, orderType OrderType, price, amount decimal.Decimal) *Order {
	return &Order{
		ID:        id,
		Symbol:    symbol,
		Side:      side,
		Type:      orderType,
		Price:     price,
		Amount:    amount,
		Timestamp: time.Now(),
	}
}

// NewTrade 创建一个新的交易记录
func NewTrade(id int64, symbol string, buyOrderID, sellOrderID int64, price, amount decimal.Decimal) *Trade {
	return &Trade{
		ID:          id,
		Symbol:      symbol,
		BuyOrderID:  buyOrderID,
		SellOrderID: sellOrderID,
		Price:       price,
		Amount:      amount,
		Timestamp:   time.Now(),
	}
}