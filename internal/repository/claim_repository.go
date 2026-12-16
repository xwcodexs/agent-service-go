package repository

import (
	"context"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

// ClaimRepository 是理赔表的存取层，脚手架已给好，不用改。
type ClaimRepository struct {
	db *gorm.DB
}

func NewClaimRepository(db *gorm.DB) *ClaimRepository {
	return &ClaimRepository{db: db}
}

func (r *ClaimRepository) Create(ctx context.Context, c *model.Claim) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *ClaimRepository) ListByUser(ctx context.Context, userID int64) ([]model.Claim, error) {
	claims := []model.Claim{}
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&claims).Error
	return claims, err
}

func (r *ClaimRepository) FindByID(ctx context.Context, id int64) (*model.Claim, error) {
	var c model.Claim
	err := r.db.WithContext(ctx).First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClaimRepository) Update(ctx context.Context, c *model.Claim) error {
	return r.db.WithContext(ctx).Save(c).Error
}
