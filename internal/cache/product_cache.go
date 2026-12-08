package cache

import (
	"context"
	"encoding/json"
	"time"

	"agent-service-go/internal/model"

	"github.com/redis/go-redis/v9"
)

// ProductCache 是产品分类查询的缓存层（讲义 10.2）。
// 键的形状固定为 products:category:<分类名>，例如 products:category:医疗险。
// 值是产品列表序列化成的 JSON 文本（和数据库里 highlights 列的存法一个思路：
// Redis 只存字符串，复杂结构先 Marshal 成文本再存，取出来再 Unmarshal 回来）。
type ProductCache struct {
	rdb *redis.Client
}

func NewProductCache(addr string) *ProductCache {
	return &ProductCache{rdb: redis.NewClient(&redis.Options{Addr: addr})}
}

func categoryKey(category string) string {
	return "products:category:" + category
}

// Ping 探活：确认 Redis 连得上。测试里用它把懒连接提前建立起来，
// 生产上也可以拿它做健康检查（/health 之类），这里先给好、不用你写。
func (c *ProductCache) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

// GetCategory 查缓存：命中返回 (产品列表, true)，未命中返回 (nil, false)。
// 生产改法（起步阶段先不做，知道即可）：改成 ([]model.Product, bool, error) 三返回值——
// redis.Nil 算未命中 (nil, false, nil)，其他错误（如 Redis 宕机）要记日志/降级并把 error 往上抛，
// 别和未命中混在一起。
//
// TODO 2 上半（核心）：把函数体补完。对照讲义 10.2。
// 需要补的
//  1. data, err := c.rdb.Get(ctx, categoryKey(category)).Bytes()
//     —— Get 返回的是一个 *StringCmd，.Bytes() 把它取成 []byte；
//     键不存在时 err 是 redis.Nil（起步阶段和真故障统一按未命中处理）。
//  2. err != nil 时 return nil, false
//     —— 没查到就是没查到，调用方（service）会接着去查库，你这里不用慌。
//  3. var products []model.Product
//     json.Unmarshal(data, &products) —— 把 JSON 文本解回产品列表。
//     注意 Unmarshal 也要传 &：和 GORM 的 Find(&products) 一个规矩，
//     “把结果填进你的变量”的函数都要传地址。
//  4. Unmarshal 出错 return nil, false；成功 return products, true
func (c *ProductCache) GetCategory(ctx context.Context, category string) ([]model.Product, bool) {
	data, err := c.rdb.Get(ctx, categoryKey(category)).Bytes()
	if err != nil {
		return nil, false
	}
	var products []model.Product
	jsonerror := json.Unmarshal(data, &products)
	if jsonerror != nil {
		return nil, false
	}
	return products, true
}

// SetCategory 回填缓存：把查库得到的产品列表存进 Redis，带 10 分钟过期时间，
// 防止脏数据长期驻留（产品信息改了，旧缓存最多再活 10 分钟）。
//
// TODO 2 下半（核心）：把函数体补完。对照讲义 10.2。
// 需要补的 import：encoding/json、time（第 3 步的过期时间用 10*time.Minute）。
// 分步提示：
//  1. data, err := json.Marshal(products)
//     —— Marshal 是“打包”：把 Go 的产品列表打成 JSON 文本字节。
//  2. err != nil 时直接 return（打包失败就别存了，缓存只是加速器，不是主路）。
//  3. c.rdb.Set(ctx, categoryKey(category), data, 10*time.Minute)
//     —— Set 的第四个参数是过期时间；写 0 表示永不过期，这里不要用 0。
//  4. Set 的返回值不用管（起步阶段缓存写失败也不报错，
//     下次请求大不了再查一次库——缓存挂了，服务不能跟着挂）。
func (c *ProductCache) SetCategory(ctx context.Context, category string, products []model.Product) {
	data, err := json.Marshal(&products)
	if err != nil {
		return
	}
	c.rdb.Set(ctx, categoryKey(category), data, 10*time.Minute).Err()

}
