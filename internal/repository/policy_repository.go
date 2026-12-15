package repository

import (
	"context"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

// PolicyRepository 是保单表的数据层（脚手架已给好，不用你写）。
// 还是老套路：结构体攥着 *gorm.DB，方法就是对着一张表增查改，
// 业务规矩（幂等、状态机、只能看自己的）不在这里，在 service。
type PolicyRepository struct {
	db *gorm.DB
}

func NewPolicyRepository(db *gorm.DB) *PolicyRepository {
	return &PolicyRepository{db: db}
}

func (r *PolicyRepository) Create(ctx context.Context, p *model.Policy) error {
	return r.db.WithContext(ctx).Create(p).Error
}

// FindByIdempotencyKey 按「用户 + 幂等键」查单。查不到返回
// gorm.ErrRecordNotFound，service 拿 errors.Is 认它。
func (r *PolicyRepository) FindByIdempotencyKey(ctx context.Context, userID int64, key string) (*model.Policy, error) {
	var p model.Policy
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND idempotency_key = ?", userID, key).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ListByUser 只查这个用户自己的单——「只看自己的」第一道防线在查询条件里。
func (r *PolicyRepository) ListByUser(ctx context.Context, userID int64) ([]model.Policy, error) {
	policies := []model.Policy{}
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&policies).Error
	return policies, err
}

// FindByIDAndUser 按单号 + 用户一起查。别人的单号传进来也查不到，
// 对外就当「不存在」——别告诉对方这张单存在但不是你的。
func (r *PolicyRepository) FindByIDAndUser(ctx context.Context, id, userID int64) (*model.Policy, error) {
	var p model.Policy
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PolicyRepository) Update(ctx context.Context, p *model.Policy) error {
	return r.db.WithContext(ctx).Save(p).Error
}
