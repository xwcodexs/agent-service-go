package repository

import (
	"context"

	"agent-service-go/internal/model"
)

// FindActiveExpiredBefore 查保障中且 end_date 在 date 之前的保单。
// end_date 存的是 "2006-01-02" 字符串，字符串比大小就是日期比大小，
// 所以直接用 < 比较。脚手架已给好，不用改。
func (r *PolicyRepository) FindActiveExpiredBefore(ctx context.Context, date string) ([]model.Policy, error) {
	policies := []model.Policy{}
	err := r.db.WithContext(ctx).
		Where("status = ? AND end_date < ?", "保障中", date).
		Find(&policies).Error
	return policies, err
}
