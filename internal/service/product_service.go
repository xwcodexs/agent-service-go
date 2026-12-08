package service

import (
	"context"

	"agent-service-go/internal/cache"
	"agent-service-go/internal/model"
)

// ProductRepository 是 service 对数据层的依赖：只依赖接口，不依赖具体实现。
// 第 9 章脚手架已把 FindByCategoryContext 加进接口（repository 那边第 8 章就实现好了），
// 这样 service 才能在带 context 的方法里调它，你不用改接口。
type ProductRepository interface {
	FindByCategory(category string) ([]model.Product, error)
	FindByCategoryContext(ctx context.Context, category string) ([]model.Product, error)
}

type ProductService struct {
	repo  ProductRepository
	cache *cache.ProductCache // 第 10 章新增：可以是 nil——没配 Redis 时就是 nil，等于没缓存
}

func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// NewProductServiceWithCache 是带缓存的构造器（脚手架已给好）：
// main.go 里配了 Redis 地址就调这个，没配就调上面那个老的，cache 字段保持 nil。
func NewProductServiceWithCache(repo ProductRepository, c *cache.ProductCache) *ProductService {
	return &ProductService{repo: repo, cache: c}
}

// ListProducts 调 repo 拿数据：出错原样往上抛；查不到不是错，
// 但要保证返回的是空切片而不是 nil（nil 序列化成 JSON 是 null，不是 []）。
func (s *ProductService) ListProducts(category string) ([]model.Product, error) {
	var products []model.Product
	products, err := s.repo.FindByCategory(category)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []model.Product{}
	}
	return products, nil
}

// ListProductsWithContext 是 ListProducts 的带 context 版本（第 9 章新增）：
// 把 handler 派生出来的超时 ctx 原样往下传给 repository，
// 查询超过截止时间会被 ctx 掐断，错误一路原样抛回 handler。
func (s *ProductService) ListProductsWithContext(ctx context.Context, category string) ([]model.Product, error) {
	var products []model.Product
	products, err := s.repo.FindByCategoryContext(ctx, category)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []model.Product{}
	}
	return products, nil
}

// ListProductsCached 是带缓存的查询（第 10 章新增，handler 现在调的就是它）：
// 经典的 cache-aside（旁路缓存）模式——先查缓存，命中直接返回；
// 未命中才查库，查到后回填缓存再返回。产品分类查询是“读多写少、
// 容忍分钟级延迟”的完美缓存场景，和你的接口严丝合缝。
//
// TODO 3（核心）：把函数体补完。对照讲义 10.2。
// 分步提示：
//  1. 先查缓存（cache 可能是 nil，没配 Redis 时不能调它的方法，会 panic）：
//     if s.cache != nil {
//     if products, ok := s.cache.GetCategory(ctx, category); ok {
//     return products, nil   // 命中：库都不用碰，直接回
//     }
//     }
//  2. 未命中，查库——走带 context 的那个方法（第 9 章的超时链要原样保留）：
//     products, err := s.repo.FindByCategoryContext(ctx, category)
//     err != nil 时 return nil, err（查库失败不回填，别把错误结果存进缓存）
//  3. 查库成功，回填缓存（同样先判 s.cache != nil）：
//     s.cache.SetCategory(ctx, category, products)
//     —— 注意：回填失败也不报错，SetCategory 内部已经按这个规矩写了。
//  4. products == nil 时换成 []model.Product{}，return products, nil
//     —— 空结果也要回填吗？先不想（这是“缓存穿透”的引子，口述题里再聊）。
//     占位体现在直接查库：接口能正常返回数据，只是还没接缓存，
//     验收时第二次请求不会变快、go test 的计数测试会红——这就是“没填完”的样子。
func (s *ProductService) ListProductsCached(ctx context.Context, category string) ([]model.Product, error) {
	if s.cache != nil {
		if products, ok := s.cache.GetCategory(ctx, category); ok {
			return products, nil
		}
	}
	products, err := s.repo.FindByCategoryContext(ctx, category)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		s.cache.SetCategory(ctx, category, products)
	}
	if products == nil {
		products = []model.Product{}

	}
	return products, nil
}
