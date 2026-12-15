package repository

import (
	"context"

	"agent-service-go/internal/model"
)

// FindByID 按 id 查一个产品（脚手架已给好，不用你写）。
// 保单模块下单时用它：前端只传 product_id，
// 险种和产品名由服务端查库拿到，不信前端传来的 category 和价格。
// 单独放一个新文件，是为了不改你现有的 product_repository.go。
func (r *ProductRepository) FindByID(ctx context.Context, id int64) (*model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}
