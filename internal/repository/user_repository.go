package repository

import (
	"context"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

// UserRepository 是用户表的数据层（脚手架已给好，不用你写）。
// 写法和第 7 章的 ProductRepository 一模一样：结构体攥着 *gorm.DB，
// 方法就是对着一张表做增查。service 层不直接碰它，
// 而是依赖 service 包里定义的 UserRepository 接口（见 auth_service.go）。
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create 建一个用户。Username 有唯一索引，同名第二次建会返回唯一约束错误，
// service 层会先查一遍，把这个错误挡在前面（TODO 3）。
func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByUsername 按用户名查用户。查不到返回 gorm.ErrRecordNotFound，
// service 层用 errors.Is 判断它（和第 7 章 handler.Fail 里那招一样）。
func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID 按主键查用户。/me 以后要按 token 里的 user_id 查库时用它，
// 这一章的 /me 不查库（token 里已经带了身份），先留着备用。
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
