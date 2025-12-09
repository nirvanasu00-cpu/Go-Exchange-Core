package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/nirvanasu00-cpu/go-exchange-core/internal/matching"
	"github.com/nirvanasu00-cpu/go-exchange-core/internal/types"
	"github.com/nirvanasu00-cpu/go-exchange-core/pkg/snowflake"
	"github.com/shopspring/decimal"
)

func main() {
	// 初始化随机数生成器
	rand.Seed(time.Now().UnixNano())

	// 创建匹配引擎，使用缓冲通道处理高并发
	// 缓冲区大小设置为1000，可以处理突发的高频订单
	engine := matching.NewEngine(1000)

	// 启动引擎
	engine.Start()
	defer engine.Stop() // 确保程序退出时正确关闭引擎

	// 启动交易监听器
	go listenTrades(engine)

	// 模拟高并发订单输入
	simulateHighFrequencyOrders(engine)

	// 等待所有交易处理完成
	time.Sleep(2 * time.Second)
	log.Println("🎉 模拟测试完成")
}

// listenTrades 监听并输出交易结果
// 在单独的goroutine中运行，避免阻塞主线程
func listenTrades(engine *matching.Engine) {
	for trade := range engine.GetTradeChan() {
		log.Printf("✅ 成交: 买单[%d] 卖单[%d] 价格: %.2f 数量: %.4f",
			trade.BuyOrderID, trade.SellOrderID,
			trade.Price.InexactFloat64(), trade.Amount.InexactFloat64())
	}
}

// simulateHighFrequencyOrders 模拟高并发订单输入
// 创建100个goroutine同时提交订单，模拟真实交易场景
func simulateHighFrequencyOrders(engine *matching.Engine) {
	const numOrders = 100
	const numGoroutines = 10

	ordersPerGoroutine := numOrders / numGoroutines

	// 使用WaitGroup等待所有goroutine完成
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			defer wg.Done()

			for j := 0; j < ordersPerGoroutine; j++ {
				order := generateRandomOrder(goroutineID*ordersPerGoroutine + j)

				// 模拟网络延迟和随机时间间隔
				time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)

				// 提交订单到引擎
				engine.SubmitOrder(order)

				// 格式化价格显示，市价单显示"市价"，限价单显示具体价格
				priceStr := "市价"
				if order.Type == types.Limit {
					priceStr = fmt.Sprintf("%.2f", order.Price.InexactFloat64())
				}

				log.Printf("📤 提交订单: %s %s 价格: %s 数量: %.4f",
					order.Side, order.Type,
					priceStr, order.Amount.InexactFloat64())
			}
		}(i)
	}

	wg.Wait()
	log.Printf("📊 所有%d个订单已提交完成", numOrders)
}

// generateRandomOrder 生成随机订单
// 使用decimal确保精度安全，避免浮点数问题
func generateRandomOrder(index int) *types.Order {
	symbols := []string{"BTC/USD", "ETH/USD", "LTC/USD"}
	sides := []types.OrderSide{types.Buy, types.Sell}
	typesList := []types.OrderType{types.Limit, types.Market}

	symbol := symbols[rand.Intn(len(symbols))]
	side := sides[rand.Intn(len(sides))]
	orderType := typesList[rand.Intn(len(typesList))]

	// 生成随机价格和数量，使用decimal确保精度
	var price, amount decimal.Decimal

	if orderType == types.Limit {
		// 限价单：价格在100-1000之间
		price = decimal.NewFromFloat(100 + rand.Float64()*900)
	} else {
		// 市价单：价格为0
		price = decimal.Zero
	}

	// 数量在0.1-10之间
	amount = decimal.NewFromFloat(0.1 + rand.Float64()*9.9)

	return types.NewOrder(
		snowflake.Generate(),
		symbol,
		side,
		orderType,
		price,
		amount,
	)
}
