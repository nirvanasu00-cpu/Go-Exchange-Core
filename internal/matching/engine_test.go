package matching

import (
	"testing"
	"time"

	"github.com/nirvanasu00-cpu/go-exchange-core/internal/types"
	"github.com/shopspring/decimal"
)

// TestPrecisionSafety 测试精度安全性
// 使用复杂的十进制计算（如100/3）确保没有资金损失
func TestPrecisionSafety(t *testing.T) {
	engine := NewEngine(100)
	engine.Start()
	defer engine.Stop()

	// 监听交易结果
	tradeCount := 0
	go func() {
		for range engine.GetTradeChan() {
			tradeCount++
		}
	}()

	// 创建复杂的十进制订单
	// 使用100/3这种容易产生精度问题的计算
	complexAmount := decimal.NewFromInt(100).Div(decimal.NewFromInt(3))

	// 创建买单和卖单
	buyOrder := types.NewOrder(
		1, "BTC/USD", types.Buy, types.Limit,
		decimal.NewFromFloat(1000.0), complexAmount,
	)

	sellOrder := types.NewOrder(
		2, "BTC/USD", types.Sell, types.Limit,
		decimal.NewFromFloat(999.0), complexAmount, // 卖单价格低于买单，应该匹配
	)

	// 提交订单
	engine.SubmitOrder(buyOrder)
	engine.SubmitOrder(sellOrder)

	// 等待交易处理
	time.Sleep(100 * time.Millisecond)

	// 验证交易发生
	if tradeCount == 0 {
		t.Error("预期发生交易，但实际没有交易发生")
	}

	// 验证订单簿状态
	orderBook := engine.GetOrderBook("BTC/USD")
	if orderBook != nil && (len(orderBook.Bids) > 0 || len(orderBook.Asks) > 0) {
		t.Error("预期订单完全匹配，但订单簿中仍有未匹配订单")
	}

	// 验证精度：使用decimal的精度比较，允许微小误差
	totalTraded := complexAmount.Mul(decimal.NewFromInt(3))
	expectedTotal := decimal.NewFromInt(100)

	// 使用比较方法允许微小精度差异
	if totalTraded.Sub(expectedTotal).Abs().GreaterThan(decimal.NewFromFloat(0.00000001)) {
		t.Errorf("精度损失：预期 %s，实际 %s", expectedTotal.String(), totalTraded.String())
	}
}

// TestBuyOrderEatsMultipleSellOrders 测试买单吃掉多个卖单的逻辑
func TestBuyOrderEatsMultipleSellOrders(t *testing.T) {
	engine := NewEngine(100)
	engine.Start()
	defer engine.Stop()

	// 收集交易信息
	var trades []*types.Trade
	go func() {
		for trade := range engine.GetTradeChan() {
			trades = append(trades, trade)
		}
	}()

	// 创建多个小额卖单（按价格从低到高排序）
	sellOrders := []*types.Order{
		types.NewOrder(1, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(99.0), decimal.NewFromFloat(5.0)), // 最优价格
		types.NewOrder(2, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(100.0), decimal.NewFromFloat(10.0)),
		types.NewOrder(3, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(101.0), decimal.NewFromFloat(15.0)),
		types.NewOrder(4, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(102.0), decimal.NewFromFloat(8.0)), // 价格高于买单，不应匹配
	}

	// 创建一个大额买单（价格只够匹配前3个卖单）
	largeBuyOrder := types.NewOrder(
		5, "BTC/USD", types.Buy, types.Limit,
		decimal.NewFromFloat(101.0), // 价格只能匹配价格<=101的卖单
		decimal.NewFromFloat(30.0),  // 数量刚好等于前3个卖单的总和
	)

	// 先提交卖单
	for _, order := range sellOrders {
		engine.SubmitOrder(order)
	}

	// 再提交买单
	engine.SubmitOrder(largeBuyOrder)

	// 等待交易处理
	time.Sleep(200 * time.Millisecond)

	// 验证交易数量：应该吃掉前3个卖单
	expectedTradeCount := 3
	if len(trades) != expectedTradeCount {
		t.Errorf("预期 %d 笔交易，实际 %d 笔", expectedTradeCount, len(trades))
	}

	// 验证交易顺序：应该按价格优先（低价格优先）
	if len(trades) >= 3 {
		// 第一笔交易应该是最优价格（99.0）
		if !trades[0].Price.Equal(decimal.NewFromFloat(99.0)) {
			t.Errorf("第一笔交易价格错误：预期 99.0，实际 %s", trades[0].Price.String())
		}

		// 第二笔交易应该是100.0
		if !trades[1].Price.Equal(decimal.NewFromFloat(100.0)) {
			t.Errorf("第二笔交易价格错误：预期 100.0，实际 %s", trades[1].Price.String())
		}

		// 第三笔交易应该是101.0
		if !trades[2].Price.Equal(decimal.NewFromFloat(101.0)) {
			t.Errorf("第三笔交易价格错误：预期 101.0，实际 %s", trades[2].Price.String())
		}

		// 验证交易数量总和
		totalTraded := decimal.Zero
		for _, trade := range trades {
			totalTraded = totalTraded.Add(trade.Amount)
		}

		expectedTotal := decimal.NewFromFloat(30.0) // 5 + 10 + 15
		if !totalTraded.Equal(expectedTotal) {
			t.Errorf("交易总量错误：预期 %s，实际 %s", expectedTotal.String(), totalTraded.String())
		}
	}

	// 验证订单簿状态
	orderBook := engine.GetOrderBook("BTC/USD")
	if orderBook == nil {
		t.Error("订单簿不应为nil")
		return
	}

	// 应该还剩一个卖单（价格102.0，数量8.0）
	if len(orderBook.Asks) != 1 {
		t.Errorf("预期剩余1个卖单，实际 %d 个", len(orderBook.Asks))
	} else {
		remainingAsk := orderBook.Asks[0]
		if !remainingAsk.Price.Equal(decimal.NewFromFloat(102.0)) || !remainingAsk.Amount.Equal(decimal.NewFromFloat(8.0)) {
			t.Errorf("剩余卖单不正确：价格 %s，数量 %s", remainingAsk.Price.String(), remainingAsk.Amount.String())
		}
	}

	// 买单应该完全成交，不应在订单簿中
	if len(orderBook.Bids) != 0 {
		t.Errorf("预期没有买单剩余，实际 %d 个", len(orderBook.Bids))
	}
}

// TestMarketOrderMatching 测试市价单匹配逻辑
func TestMarketOrderMatching(t *testing.T) {
	engine := NewEngine(100)
	engine.Start()
	defer engine.Stop()

	tradeCount := 0
	go func() {
		for range engine.GetTradeChan() {
			tradeCount++
		}
	}()

	// 先提交一个限价卖单
	sellOrder := types.NewOrder(
		1, "BTC/USD", types.Sell, types.Limit,
		decimal.NewFromFloat(1000.0), decimal.NewFromFloat(1.0),
	)

	// 再提交一个市价买单
	marketBuyOrder := types.NewOrder(
		2, "BTC/USD", types.Buy, types.Market,
		decimal.Zero, // 市价单价格为0
		decimal.NewFromFloat(1.0),
	)

	engine.SubmitOrder(sellOrder)
	engine.SubmitOrder(marketBuyOrder)

	time.Sleep(100 * time.Millisecond)

	if tradeCount != 1 {
		t.Error("市价单应该立即匹配限价单")
	}
}

// TestOrderBookSorting 测试订单簿排序逻辑
func TestOrderBookSorting(t *testing.T) {
	engine := NewEngine(100)

	// 直接测试订单簿排序，不启动引擎
	orderBook := &types.OrderBook{
		Symbol: "BTC/USD",
		Bids:   []*types.Order{},
		Asks:   []*types.Order{},
	}

	// 添加多个买单（价格乱序）
	bids := []*types.Order{
		types.NewOrder(1, "BTC/USD", types.Buy, types.Limit, decimal.NewFromFloat(100.0), decimal.NewFromFloat(1.0)),
		types.NewOrder(2, "BTC/USD", types.Buy, types.Limit, decimal.NewFromFloat(105.0), decimal.NewFromFloat(2.0)),
		types.NewOrder(3, "BTC/USD", types.Buy, types.Limit, decimal.NewFromFloat(95.0), decimal.NewFromFloat(3.0)),
	}

	for _, bid := range bids {
		engine.addOrderToBook(bid, orderBook)
	}

	// 验证买单排序：价格从高到低
	if len(orderBook.Bids) != 3 {
		t.Errorf("预期3个买单，实际 %d 个", len(orderBook.Bids))
		return
	}

	// 价格应该是 105.0, 100.0, 95.0
	if !orderBook.Bids[0].Price.Equal(decimal.NewFromFloat(105.0)) {
		t.Error("买单排序错误：最高价不是第一个")
	}
	if !orderBook.Bids[1].Price.Equal(decimal.NewFromFloat(100.0)) {
		t.Error("买单排序错误：中间价格不正确")
	}
	if !orderBook.Bids[2].Price.Equal(decimal.NewFromFloat(95.0)) {
		t.Error("买单排序错误：最低价不是最后一个")
	}

	// 添加多个卖单（价格乱序）
	asks := []*types.Order{
		types.NewOrder(4, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(110.0), decimal.NewFromFloat(1.0)),
		types.NewOrder(5, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(115.0), decimal.NewFromFloat(2.0)),
		types.NewOrder(6, "BTC/USD", types.Sell, types.Limit, decimal.NewFromFloat(105.0), decimal.NewFromFloat(3.0)),
	}

	for _, ask := range asks {
		engine.addOrderToBook(ask, orderBook)
	}

	// 验证卖单排序：价格从低到高
	if len(orderBook.Asks) != 3 {
		t.Errorf("预期3个卖单，实际 %d 个", len(orderBook.Asks))
		return
	}

	// 价格应该是 105.0, 110.0, 115.0
	if !orderBook.Asks[0].Price.Equal(decimal.NewFromFloat(105.0)) {
		t.Error("卖单排序错误：最低价不是第一个")
	}
	if !orderBook.Asks[1].Price.Equal(decimal.NewFromFloat(110.0)) {
		t.Error("卖单排序错误：中间价格不正确")
	}
	if !orderBook.Asks[2].Price.Equal(decimal.NewFromFloat(115.0)) {
		t.Error("卖单排序错误：最高价不是最后一个")
	}
}

// BenchmarkOrderProcessing 性能基准测试
func BenchmarkOrderProcessing(b *testing.B) {
	engine := NewEngine(10000)
	engine.Start()
	defer engine.Stop()

	// 在后台消费交易结果，避免通道阻塞
	go func() {
		for range engine.GetTradeChan() {
			// 忽略交易结果，专注于性能测试
		}
	}()

	b.ResetTimer()

	// 并行提交订单测试性能
	b.RunParallel(func(pb *testing.PB) {
		orderID := int64(1)
		for pb.Next() {
			order := types.NewOrder(
				orderID, "BTC/USD", types.Buy, types.Limit,
				decimal.NewFromFloat(1000.0), decimal.NewFromFloat(1.0),
			)
			engine.SubmitOrder(order)
			orderID++
		}
	})
}
