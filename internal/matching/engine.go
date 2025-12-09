package matching

import (
	"sort"

	"github.com/nirvanasu00-cpu/go-exchange-core/internal/types"
	"github.com/nirvanasu00-cpu/go-exchange-core/pkg/snowflake"
	"github.com/shopspring/decimal"
)

// Engine 是匹配引擎的核心结构
// 采用LMAX架构模式：通过通道接收订单，在单线程goroutine中处理，避免锁竞争
type Engine struct {
	orderBooks map[string]*types.OrderBook // 按交易对分组的订单簿
	orderChan  chan *types.Order           // 订单输入通道
	tradeChan  chan *types.Trade           // 交易输出通道
	done       chan bool                   // 停止信号
}

// NewEngine 创建一个新的匹配引擎
// 使用缓冲通道来处理高并发订单输入，避免阻塞
func NewEngine(orderBufferSize int) *Engine {
	return &Engine{
		orderBooks: make(map[string]*types.OrderBook),
		orderChan:  make(chan *types.Order, orderBufferSize),
		tradeChan:  make(chan *types.Trade, orderBufferSize),
		done:       make(chan bool),
	}
}

// Start 启动匹配引擎的主循环
// 在单线程goroutine中运行，确保订单处理的顺序性和一致性
func (e *Engine) Start() {
	go func() {
		for {
			select {
			case order := <-e.orderChan:
				e.processOrder(order)
			case <-e.done:
				close(e.orderChan)
				close(e.tradeChan)
				return
			}
		}
	}()
}

// Stop 停止匹配引擎
func (e *Engine) Stop() {
	e.done <- true
}

// SubmitOrder 提交订单到匹配引擎
// 这是线程安全的，因为订单通过通道传递到单线程处理器
func (e *Engine) SubmitOrder(order *types.Order) {
	e.orderChan <- order
}

// GetTradeChan 获取交易输出通道
func (e *Engine) GetTradeChan() <-chan *types.Trade {
	return e.tradeChan
}

// processOrder 处理单个订单的核心逻辑
// 实现价格-时间优先的匹配算法
func (e *Engine) processOrder(order *types.Order) {
	symbol := order.Symbol

	// 确保订单簿存在
	if _, exists := e.orderBooks[symbol]; !exists {
		e.orderBooks[symbol] = &types.OrderBook{
			Symbol: symbol,
			Bids:   make([]*types.Order, 0),
			Asks:   make([]*types.Order, 0),
		}
	}

	orderBook := e.orderBooks[symbol]

	// 处理市价单和限价单
	if order.Type == types.Market {
		e.processMarketOrder(order, orderBook)
	} else {
		e.processLimitOrder(order, orderBook)
	}
}

// processMarketOrder 处理市价单
// 市价单以当前最优价格立即成交
func (e *Engine) processMarketOrder(order *types.Order, orderBook *types.OrderBook) {
	remainingAmount := order.Amount

	for remainingAmount.GreaterThan(decimal.Zero) {
		var bestMatch *types.Order

		// 根据订单方向寻找最优匹配
		if order.Side == types.Buy {
			if len(orderBook.Asks) == 0 {
				break // 没有卖单可匹配
			}
			bestMatch = orderBook.Asks[0]
		} else {
			if len(orderBook.Bids) == 0 {
				break // 没有买单可匹配
			}
			bestMatch = orderBook.Bids[0]
		}

		// 计算可成交数量
		tradeAmount := decimal.Min(remainingAmount, bestMatch.Amount)
		tradePrice := bestMatch.Price

		// 生成交易记录
		trade := e.createTrade(order, bestMatch, tradePrice, tradeAmount)
		e.tradeChan <- trade

		// 更新剩余数量
		remainingAmount = remainingAmount.Sub(tradeAmount)
		bestMatch.Amount = bestMatch.Amount.Sub(tradeAmount)

		// 如果匹配订单完全成交，从订单簿中移除
		if bestMatch.Amount.Equal(decimal.Zero) {
			e.removeOrderFromBook(bestMatch, orderBook)
		}
	}
}

// processLimitOrder 处理限价单
// 实现价格-时间优先的匹配逻辑
func (e *Engine) processLimitOrder(order *types.Order, orderBook *types.OrderBook) {
	remainingAmount := order.Amount

	// 尝试匹配现有订单
	for remainingAmount.GreaterThan(decimal.Zero) {
		var matchFound bool
		var bestMatch *types.Order
		var matchPrice decimal.Decimal

		// 根据订单方向寻找匹配
		if order.Side == types.Buy {
			// 买单：寻找价格 <= 买单价格的卖单
			if len(orderBook.Asks) > 0 && order.Price.GreaterThanOrEqual(orderBook.Asks[0].Price) {
				bestMatch = orderBook.Asks[0]
				matchPrice = bestMatch.Price
				matchFound = true
			}
		} else {
			// 卖单：寻找价格 >= 卖单价格的买单
			if len(orderBook.Bids) > 0 && order.Price.LessThanOrEqual(orderBook.Bids[0].Price) {
				bestMatch = orderBook.Bids[0]
				matchPrice = bestMatch.Price
				matchFound = true
			}
		}

		if !matchFound {
			break
		}

		// 计算可成交数量
		tradeAmount := decimal.Min(remainingAmount, bestMatch.Amount)

		// 生成交易记录
		trade := e.createTrade(order, bestMatch, matchPrice, tradeAmount)
		e.tradeChan <- trade

		// 更新剩余数量
		remainingAmount = remainingAmount.Sub(tradeAmount)
		bestMatch.Amount = bestMatch.Amount.Sub(tradeAmount)

		// 如果匹配订单完全成交，从订单簿中移除
		if bestMatch.Amount.Equal(decimal.Zero) {
			e.removeOrderFromBook(bestMatch, orderBook)
		}
	}

	// 如果还有剩余数量，添加到订单簿
	if remainingAmount.GreaterThan(decimal.Zero) {
		order.Amount = remainingAmount
		e.addOrderToBook(order, orderBook)
	}
}

// createTrade 创建交易记录
func (e *Engine) createTrade(order1, order2 *types.Order, price, amount decimal.Decimal) *types.Trade {
	var buyOrder, sellOrder *types.Order

	if order1.Side == types.Buy {
		buyOrder, sellOrder = order1, order2
	} else {
		buyOrder, sellOrder = order2, order1
	}

	return types.NewTrade(
		snowflake.Generate(),
		order1.Symbol,
		buyOrder.ID,
		sellOrder.ID,
		price,
		amount,
	)
}

// addOrderToBook 将订单添加到订单簿并排序
// 使用切片插入排序，因为订单簿通常较小且需要频繁排序
func (e *Engine) addOrderToBook(order *types.Order, orderBook *types.OrderBook) {
	var orders *[]*types.Order

	if order.Side == types.Buy {
		orders = &orderBook.Bids
		// 买单按价格从高到低排序
		*orders = append(*orders, order)
		sort.Slice(*orders, func(i, j int) bool {
			return (*orders)[i].Price.GreaterThan((*orders)[j].Price)
		})
	} else {
		orders = &orderBook.Asks
		// 卖单按价格从低到高排序
		*orders = append(*orders, order)
		sort.Slice(*orders, func(i, j int) bool {
			return (*orders)[i].Price.LessThan((*orders)[j].Price)
		})
	}
}

// removeOrderFromBook 从订单簿中移除订单
func (e *Engine) removeOrderFromBook(order *types.Order, orderBook *types.OrderBook) {
	var orders *[]*types.Order

	if order.Side == types.Buy {
		orders = &orderBook.Bids
	} else {
		orders = &orderBook.Asks
	}

	for i, o := range *orders {
		if o.ID == order.ID {
			// 使用切片技巧高效删除元素
			*orders = append((*orders)[:i], (*orders)[i+1:]...)
			break
		}
	}
}

// GetOrderBook 获取指定交易对的订单簿快照
func (e *Engine) GetOrderBook(symbol string) *types.OrderBook {
	if orderBook, exists := e.orderBooks[symbol]; exists {
		// 返回深拷贝以避免并发修改
		return e.copyOrderBook(orderBook)
	}
	return nil
}

// copyOrderBook 深拷贝订单簿
func (e *Engine) copyOrderBook(original *types.OrderBook) *types.OrderBook {
	copied := &types.OrderBook{
		Symbol: original.Symbol,
		Bids:   make([]*types.Order, len(original.Bids)),
		Asks:   make([]*types.Order, len(original.Asks)),
	}

	for i, bid := range original.Bids {
		copied.Bids[i] = &types.Order{
			ID:        bid.ID,
			Symbol:    bid.Symbol,
			Side:      bid.Side,
			Type:      bid.Type,
			Price:     bid.Price,
			Amount:    bid.Amount,
			Timestamp: bid.Timestamp,
		}
	}

	for i, ask := range original.Asks {
		copied.Asks[i] = &types.Order{
			ID:        ask.ID,
			Symbol:    ask.Symbol,
			Side:      ask.Side,
			Type:      ask.Type,
			Price:     ask.Price,
			Amount:    ask.Amount,
			Timestamp: ask.Timestamp,
		}
	}

	return copied
}
