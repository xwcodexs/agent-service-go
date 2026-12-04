package service

import (
	"context"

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
	repo ProductRepository
}

func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// ListProducts 调 repo 拿数据：出错原样往上抛；查不到不是错，
// 但要保证返回的是空切片而不是 nil（nil 序列化成 JSON 是 null，不是 []）。
//
// TODO 练习 2（核心）：把函数体补完。对照讲义 7.2。
// 提示：
//   - products, err := s.repo.FindByCategory(category)
//   - err != nil 时 return nil, err
//   - products == nil 时把它换成 []model.Product{}
//   - return products, nil
func (s *ProductService) ListProducts(category string) ([]model.Product, error) {
	// TODO: 在这里补完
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
// 注意 ctx 是第一个参数——context 三纪律之一，永远排第一。
//
// TODO 2（核心·下半）：把函数体补完。形状和上面的 ListProducts 一模一样，
// 只把查询方法换成带 Context 的那个、把 ctx 传进去。
// 提示：
//   - products, err := s.repo.FindByCategoryContext(ctx, category)
//   - err != nil 时 return nil, err（超时的话 err 就是 context deadline exceeded，原样往上抛，别包一层）
//   - products == nil 时把它换成 []model.Product{}（和 ListProducts 同一条规矩）
//   - return products, nil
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
