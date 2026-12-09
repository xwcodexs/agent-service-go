package service

import (
	"context"
	"errors"
	"testing"

	"agent-service-go/internal/auth"
	"agent-service-go/internal/model"
	"agent-service-go/internal/repository"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// TestAuthServiceRegisterAndLogin 是登录模块的验收测试（脚手架已给好，不用你写）：
// 注册 → 重复注册被拒 → 登录拿 token → token 能解析回本人 → 密码错了登不上。
// TODO 没填完之前这个测试会红——红是正常的，填完再跑就绿了（和第 10 章的缓存测试一样）。
// 数据库用内存里的 SQLite，不碰你本机的 insurance.db，跑完就消失。
func TestAuthServiceRegisterAndLogin(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败：%v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("建表失败：%v", err)
	}
	svc := NewAuthService(repository.NewUserRepository(db), "test-secret")
	ctx := context.Background()

	// 1. 注册成功：返回的用户里，密码哈希不能是明文，也不能为空。
	u, err := svc.Register(ctx, "xw", "123456", "徐旺")
	if err != nil {
		t.Fatalf("注册失败：%v", err)
	}
	if u.Username != "xw" || u.Nickname != "徐旺" {
		t.Fatalf("注册返回的用户不对：%+v", u)
	}
	if u.PasswordHash == "" || u.PasswordHash == "123456" {
		t.Fatalf("密码没有被哈希就入库了：%q", u.PasswordHash)
	}

	// 2. 同名再注册一次，必须被拒。
	if _, err := svc.Register(ctx, "xw", "654321", "徐旺"); !errors.Is(err, ErrUserExists) {
		t.Fatalf("重复注册应该返回 ErrUserExists，实际是：%v", err)
	}

	// 3. 登录成功：拿到 token，且 token 能解析回同一个人。
	token, loginUser, err := svc.Login(ctx, "xw", "123456")
	if err != nil {
		t.Fatalf("登录失败：%v", err)
	}
	if token == "" {
		t.Fatalf("登录没有返回 token")
	}
	if loginUser.ID != u.ID {
		t.Fatalf("登录返回的用户 ID 不对：%d，想要 %d", loginUser.ID, u.ID)
	}
	claims, err := auth.ParseToken("test-secret", token)
	if err != nil {
		t.Fatalf("token 解析失败：%v", err)
	}
	if claims.UserID != u.ID || claims.Username != "xw" {
		t.Fatalf("token 里的身份不对：%+v", claims)
	}

	// 4. 密码错了、用户不存在，都登不上，且是同一个错误。
	if _, _, err := svc.Login(ctx, "xw", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("密码错误应该返回 ErrInvalidCredentials，实际是：%v", err)
	}
	if _, _, err := svc.Login(ctx, "nobody", "123456"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("不存在的用户应该返回 ErrInvalidCredentials，实际是：%v", err)
	}
}
