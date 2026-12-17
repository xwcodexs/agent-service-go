package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// LoginLimiter 登录限流：同一用户名一分钟内失败太多次就拦，防暴力破解。
// 原理：Redis 计数器 INCR 每失败一次加一，第一次失败时设 60 秒过期，
// 窗口过了计数自动清零。
type LoginLimiter struct {
	rdb *redis.Client
}

func NewLoginLimiter(addr string) *LoginLimiter {
	return &LoginLimiter{rdb: redis.NewClient(&redis.Options{Addr: addr})}
}

func loginFailKey(username string) string {
	return "login:fail:" + username
}

// TODO 2（核心）：RecordFailure 记一次失败，返回当前窗口内失败次数。方向：
//  1. INCR login:fail:<用户名>，拿到计数。
//  2. 计数 == 1 说明是窗口内第一次，给 key 设 60 秒过期。
//     为什么只在第一次设？每次都设会把窗口无限往后推，永远不清零。
//  3. 返回计数。
func (l *LoginLimiter) RecordFailure(ctx context.Context, username string) (int64, error) {
	key := loginFailKey(username)
	incr := l.rdb.Incr(ctx, key)
	if err := incr.Err(); err != nil {
		return 0, err
	}
	n := incr.Val()
	if n == 1 {
		l.rdb.Expire(ctx, key, time.Minute)
	}
	return n, nil
}

// IsBlocked 查是否已被限流：失败次数达到上限就拦。脚手架给好。
func (l *LoginLimiter) IsBlocked(ctx context.Context, username string, limit int64) (bool, error) {
	n, err := l.rdb.Get(ctx, loginFailKey(username)).Int64()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n >= limit, nil
}
