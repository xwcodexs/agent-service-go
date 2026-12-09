package service

import (
	"agent-service-go/internal/auth"
	"context"
	"errors"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

// UserRepository 是 AuthService 对数据层的依赖：只依赖接口，不依赖具体实现。
// 和第 7 章的 ProductRepository 一个套路：
// 接口长在 service 包里，真正的实现（gorm 版）在 repository 包里，
// main.go 接线时把实现塞进来（见 main.go 的 auth 接线）。
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
}

// ErrUserExists 注册时用户名已被人占了。
var ErrUserExists = errors.New("user already exists")

// ErrInvalidCredentials 登录失败：用户名不存在，或者密码不对。
// 注意：两种情况用同一个错误，别告诉调用方到底是用户名错还是密码错——
// 告诉了，攻击者就能拿它一个一个试用户名（先确认用户名存在，再慢慢试密码）。
var ErrInvalidCredentials = errors.New("invalid username or password")

// AuthService 是登录模块的业务层：注册和登录的规矩都在这里。
type AuthService struct {
	users     UserRepository
	jwtSecret string
}

func NewAuthService(users UserRepository, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

// Register 注册：用户名 + 密码 + 昵称，建成一个用户。
//
// TODO 3a（核心）：把函数体补完。
// 需要补的 import：agent-service-go/internal/auth（调 HashPassword）、
// gorm.io/gorm（只用它认 ErrRecordNotFound）。
// 分步提示：
//  1. 先查用户名占了没有：
//     _, err := s.users.FindByUsername(ctx, username)
//     if err == nil {
//     return nil, ErrUserExists   // 查到了，说明已存在
//     }
//     if !errors.Is(err, gorm.ErrRecordNotFound) {
//     return nil, err   // 不是“没找到”，是数据库真出问题了，原样往上抛
//     }
//     —— err == nil 和“没找到”要分开：FindByUsername 查不到会返回
//     gorm.ErrRecordNotFound（第 7 章 Fail 里就是拿 errors.Is 认它的），
//     只有这个错误才代表“用户名还没人用，可以继续”。
//     需要补的 import：gorm.io/gorm（只用它认 ErrRecordNotFound）。
//  2. 哈希密码：
//     hash, err := auth.HashPassword(password)
//     if err != nil {
//     return nil, err
//     }
//     —— TODO 1 的成果在这里兑现：入库的是哈希，不是明文。
//  3. 建 User 入库：
//     user := &model.User{Username: username, Nickname: nickname, PasswordHash: hash}
//     if err := s.users.Create(ctx, user); err != nil {
//     return nil, err
//     }
//     return user, nil
//     —— nickname 为空就先空着，handler 里会拿 username 顶上去（前端也是这么干的）。
func (s *AuthService) Register(ctx context.Context, username, password, nickname string) (*model.User, error) {
	_, err := s.users.FindByUsername(ctx, username)
	if err == nil {
		return nil, ErrUserExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &model.User{Username: username, Nickname: nickname, PasswordHash: hash}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil

}

// Login 登录：验用户名和密码，对了就发一个 token 回去。
//
// TODO 3b（核心）：把函数体补完。
// 分步提示：
//  1. 查用户：
//     user, err := s.users.FindByUsername(ctx, username)
//     if err != nil {
//     return "", nil, ErrInvalidCredentials
//     }
//     —— 查不到（ErrRecordNotFound）和数据库真出问题，都先按登录失败处理，
//     别把数据库的原错误直接抛给前端：登录接口的错误信息越少越安全。
//     （严格的做法是区分“没找到”和“库挂了”，起步阶段先统一按失败处理，
//     口述题里再聊为什么生产上要分开记日志。）
//  2. 验密码：
//     if !auth.CheckPassword(password, user.PasswordHash) {
//     return "", nil, ErrInvalidCredentials
//     }
//     —— 用户名错和密码错返回同一个错误（见上面 ErrInvalidCredentials 的注释）。
//  3. 发 token：
//     token, err := auth.GenerateToken(s.jwtSecret, user.ID, user.Username)
//     if err != nil {
//     return "", nil, err
//     }
//     return token, user, nil
//     —— token 里签的是 user.ID 和 user.Username，
//     以后每次请求带这个 token，middleware 就能认出是谁（TODO 5）。
func (s *AuthService) Login(ctx context.Context, username, password string) (string, *model.User, error) {
	user, err := s.users.FindByUsername(ctx, username)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}
	if !auth.CheckPassword(password, user.PasswordHash) {
		return "", nil, ErrInvalidCredentials
	}
	token, err := auth.GenerateToken(s.jwtSecret, user.ID, user.Username)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil

}
