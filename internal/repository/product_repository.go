package repository

import (
	"context"
	"time"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
	// Delay 模拟一次查询的耗时（只用来演示串行/并发的时间差）；
	// 正式查库时保持为 0。并发演示里把它设成 200ms。
	Delay time.Duration
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) FindByCategory(category string) ([]model.Product, error) {
	var products []model.Product
	q := r.db.Where("status = ?", "active")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	err := q.Order("id ASC").Find(&products).Error
	return products, err
}

// FindByCategoryContext 是 FindByCategory 的带 context 版本，并发查询用它。
// Delay 大于 0 时先模拟耗时（演示用），期间 context 取消会提前返回错误。
func (r *ProductRepository) FindByCategoryContext(ctx context.Context, category string) ([]model.Product, error) {
	if r.Delay > 0 {
		select {
		case <-time.After(r.Delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	var products []model.Product
	q := r.db.WithContext(ctx).Where("status = ?", "active")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	err := q.Order("id ASC").Find(&products).Error
	return products, err
}
