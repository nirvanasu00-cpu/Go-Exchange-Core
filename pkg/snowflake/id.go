package snowflake

import (
	"sync"
	"time"
)

// IDGenerator 基于时间戳的简单ID生成器
// 使用类似Snowflake的算法思想，但简化实现
// 在分布式系统中，真正的Snowflake需要机器ID和序列号，这里简化用于单机演示
type IDGenerator struct {
	mu       sync.Mutex
	lastTime int64 // 上次生成ID的时间戳
	sequence int64 // 序列号
}

// NewIDGenerator 创建一个新的ID生成器
func NewIDGenerator() *IDGenerator {
	return &IDGenerator{
		lastTime: time.Now().UnixMilli(),
		sequence: 0,
	}
}

// GenerateID 生成一个唯一的ID
// 使用时间戳（41位）和序列号（23位）的组合
// 时间戳部分确保ID按时间顺序递增，序列号处理同一毫秒内的多个请求
func (g *IDGenerator) GenerateID() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	currentTime := time.Now().UnixMilli()

	// 如果当前时间小于上次时间，说明时钟回拨，等待时钟恢复
	if currentTime < g.lastTime {
		// 在实际生产环境中，这里应该处理时钟回拨问题
		// 这里简化处理，直接使用上次时间+1
		currentTime = g.lastTime + 1
	}

	// 如果是同一毫秒，增加序列号
	if currentTime == g.lastTime {
		g.sequence = (g.sequence + 1) & 0x7FFFFF // 23位序列号，最大8388607
		// 如果序列号用完，等待下一毫秒
		if g.sequence == 0 {
			for currentTime <= g.lastTime {
				currentTime = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTime = currentTime

	// 组合时间戳和序列号
	// 使用相对时间戳（相对于某个基准时间），避免溢出
	// 基准时间设为2020年1月1日，这样时间戳部分不会太大
	baseTime := int64(1577836800000) // 2020-01-01 00:00:00 UTC
	relativeTime := currentTime - baseTime

	// 确保时间戳部分不超过41位（2^41-1）
	if relativeTime < 0 {
		relativeTime = 0
	}
	if relativeTime > (1<<41)-1 {
		relativeTime = (1 << 41) - 1
	}

	// 组合相对时间戳和序列号
	id := (relativeTime << 23) | g.sequence

	return id
}

// 全局ID生成器实例
var (
	globalGenerator *IDGenerator
	once            sync.Once
)

// GetGlobalGenerator 获取全局ID生成器实例（单例模式）
func GetGlobalGenerator() *IDGenerator {
	once.Do(func() {
		globalGenerator = NewIDGenerator()
	})
	return globalGenerator
}

// Generate 使用全局生成器生成ID
func Generate() int64 {
	return GetGlobalGenerator().GenerateID()
}
